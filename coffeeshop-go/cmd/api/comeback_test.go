package main

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mastilovic/coffeeshop-go/internal/auth"
	"github.com/mastilovic/coffeeshop-go/internal/model"
	"github.com/mastilovic/coffeeshop-go/internal/notification"
	"github.com/mastilovic/coffeeshop-go/internal/retention"
)

type stubIdentity struct {
	calls int
}

func (s *stubIdentity) CreateUserWithRealmRole(email, password, name, role string) (string, error) {
	s.calls++
	return "kc-" + email, nil
}

func (s *stubIdentity) DeleteUserBestEffort(string) {}

func TestRegister_OptionalBirthday(t *testing.T) {
	h := setupTestHarness(t)
	stub := &stubIdentity{}
	h.router = setupRouterWithIdentity(h.db, stub, h.cfg)

	valid := h.doJSON(http.MethodPost, "/api/v2/auth/register", map[string]interface{}{
		"name": "Ada", "username": "ada_bday", "email": "ada-bday@example.com",
		"password": "secret1", "role": "customer",
		"birthday": map[string]interface{}{"month": 3, "day": 14, "year": 1990},
	}, "")
	if valid.Code != http.StatusCreated {
		t.Fatalf("register with birthday: got %d %s", valid.Code, valid.Body.String())
	}
	var month, day, year int
	var changed *time.Time
	if err := h.db.Raw(`SELECT birthday_month, birthday_day, birthday_year, birthday_changed_at FROM users WHERE email = ?`, "ada-bday@example.com").
		Row().Scan(&month, &day, &year, &changed); err != nil {
		t.Fatalf("load birthday: %v", err)
	}
	if month != 3 || day != 14 || year != 1990 || changed == nil {
		t.Fatalf("stored birthday month=%d day=%d year=%d changed=%v", month, day, year, changed)
	}

	omitted := h.doJSON(http.MethodPost, "/api/v2/auth/register", map[string]interface{}{
		"name": "Bea", "username": "bea_nobday", "email": "bea-nobday@example.com",
		"password": "secret1", "role": "customer",
	}, "")
	if omitted.Code != http.StatusCreated {
		t.Fatalf("register without birthday: got %d %s", omitted.Code, omitted.Body.String())
	}
	var omitMonth, omitDay *int
	if err := h.db.Raw(`SELECT birthday_month, birthday_day FROM users WHERE email = ?`, "bea-nobday@example.com").
		Row().Scan(&omitMonth, &omitDay); err != nil {
		t.Fatalf("load omitted birthday: %v", err)
	}
	if omitMonth != nil || omitDay != nil {
		t.Fatalf("expected unset birthday, got month=%v day=%v", omitMonth, omitDay)
	}

	before := stub.calls
	invalid := h.doJSON(http.MethodPost, "/api/v2/auth/register", map[string]interface{}{
		"name": "Cy", "username": "cy_badbday", "email": "cy-badbday@example.com",
		"password": "secret1", "role": "customer",
		"birthday": map[string]interface{}{"month": 2, "day": 31},
	}, "")
	if invalid.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid birthday: got %d %s", invalid.Code, invalid.Body.String())
	}
	if stub.calls != before {
		t.Fatal("invalid birthday must not create an identity account")
	}
	var count int64
	h.db.Table("users").Where("email = ?", "cy-badbday@example.com").Count(&count)
	if count != 0 {
		t.Fatal("invalid birthday created a user")
	}
}

func TestProfile_BirthdayCooldown(t *testing.T) {
	h := setupTestHarness(t)
	userID := h.createUser(t, "Pat", "pat-bday@example.com", "CUSTOMER")
	token := h.tokenForUser(userID, []string{"CUSTOMER"})

	unset := h.doJSON(http.MethodGet, "/api/v2/profile", nil, token)
	var profile map[string]interface{}
	json.Unmarshal(unset.Body.Bytes(), &profile)
	if profile["birthday"] != nil {
		t.Fatalf("expected null birthday, got %v", profile["birthday"])
	}
	if profile["birthdayEditable"] != true {
		t.Fatalf("unset birthday should be editable, got %v", profile["birthdayEditable"])
	}

	set := h.doJSON(http.MethodPatch, "/api/v2/profile", map[string]interface{}{
		"birthday": map[string]interface{}{"month": 5, "day": 1},
	}, token)
	if set.Code != http.StatusOK {
		t.Fatalf("first set: got %d %s", set.Code, set.Body.String())
	}
	json.Unmarshal(set.Body.Bytes(), &profile)
	bday := profile["birthday"].(map[string]interface{})
	if int(bday["month"].(float64)) != 5 || int(bday["day"].(float64)) != 1 {
		t.Fatalf("birthday = %v", bday)
	}
	if profile["birthdayEditable"] != false {
		t.Fatal("birthday should not be editable immediately after set")
	}
	var changed time.Time
	h.db.Raw(`SELECT birthday_changed_at FROM users WHERE id = ?`, userID).Row().Scan(&changed)
	if changed.IsZero() {
		t.Fatal("expected birthday_changed_at to be recorded")
	}

	rejected := h.doJSON(http.MethodPatch, "/api/v2/profile", map[string]interface{}{
		"birthday": map[string]interface{}{"month": 6, "day": 2},
	}, token)
	if rejected.Code != http.StatusConflict {
		t.Fatalf("cooldown change: got %d %s", rejected.Code, rejected.Body.String())
	}
	var month, day int
	h.db.Raw(`SELECT birthday_month, birthday_day FROM users WHERE id = ?`, userID).Row().Scan(&month, &day)
	if month != 5 || day != 1 {
		t.Fatalf("birthday changed during cooldown: %d/%d", month, day)
	}

	renamed := h.doJSON(http.MethodPatch, "/api/v2/profile", map[string]interface{}{"name": "Patricia"}, token)
	if renamed.Code != http.StatusOK {
		t.Fatalf("name update during cooldown: got %d %s", renamed.Code, renamed.Body.String())
	}
	json.Unmarshal(renamed.Body.Bytes(), &profile)
	if profile["name"] != "Patricia" {
		t.Fatalf("name = %v", profile["name"])
	}
	bday = profile["birthday"].(map[string]interface{})
	if int(bday["month"].(float64)) != 5 {
		t.Fatal("name update changed birthday")
	}

	past := time.Now().AddDate(0, 0, -366)
	if err := h.db.Model(&auth.User{}).Where("id = ?", userID).Update("birthday_changed_at", past).Error; err != nil {
		t.Fatal(err)
	}
	allowed := h.doJSON(http.MethodPatch, "/api/v2/profile", map[string]interface{}{
		"birthday": map[string]interface{}{"month": 7, "day": 4, "year": 1992},
	}, token)
	if allowed.Code != http.StatusOK {
		t.Fatalf("change after cooldown: got %d %s", allowed.Code, allowed.Body.String())
	}
	h.db.Raw(`SELECT birthday_month, birthday_day, birthday_year FROM users WHERE id = ?`, userID).Row().Scan(&month, &day, new(int))
	var year int
	h.db.Raw(`SELECT birthday_year FROM users WHERE id = ?`, userID).Row().Scan(&year)
	if month != 7 || day != 4 || year != 1992 {
		t.Fatalf("updated birthday %d/%d/%d", month, day, year)
	}
}

func TestNotifications_ListAndMarkRead(t *testing.T) {
	h := setupTestHarness(t)
	userID := h.createUser(t, "Inbox", "inbox@example.com", "CUSTOMER")
	otherID := h.createUser(t, "Other", "other-inbox@example.com", "CUSTOMER")
	token := h.tokenForUser(userID, []string{"CUSTOMER"})
	otherToken := h.tokenForUser(otherID, []string{"CUSTOMER"})
	svc := notification.NewService(h.db, &notification.RecordingSender{})

	empty := h.doJSON(http.MethodGet, "/api/v2/notifications", nil, token)
	var list map[string]interface{}
	json.Unmarshal(empty.Body.Bytes(), &list)
	if int(list["unreadCount"].(float64)) != 0 || len(list["notifications"].([]interface{})) != 0 {
		t.Fatalf("empty inbox = %v", list)
	}

	older, err := svc.Create(t.Context(), notification.CreateInput{UserID: userID, Type: "CAMPAIGN", Title: "Older", Body: "Older", DeepLink: "/a"})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	newer, err := svc.Create(t.Context(), notification.CreateInput{UserID: userID, Type: "CAMPAIGN", Title: "Newer", Body: "Newer", DeepLink: "/b"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(t.Context(), notification.CreateInput{UserID: userID, Type: "CAMPAIGN", Title: "Read", Body: "Read", DeepLink: "/c"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.MarkRead(t.Context(), userID, older.ID); err != nil {
		t.Fatal(err)
	}
	// three total, one read so far; add two more unread by creating then mark one...
	// Current: older read, newer unread, Read still unread. Mark the third after we capture its id.
	var third model.UserNotification
	h.db.Where("user_id = ? AND title = ?", userID, "Read").First(&third)
	if err := svc.MarkRead(t.Context(), userID, third.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(t.Context(), notification.CreateInput{UserID: userID, Type: "CAMPAIGN", Title: "U1", Body: "U1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(t.Context(), notification.CreateInput{UserID: userID, Type: "CAMPAIGN", Title: "U2", Body: "U2"}); err != nil {
		t.Fatal(err)
	}

	count := h.doJSON(http.MethodGet, "/api/v2/notifications/unread-count", nil, token)
	json.Unmarshal(count.Body.Bytes(), &list)
	if int(list["unreadCount"].(float64)) != 3 { // newer + U1 + U2; older and Read are read
		t.Fatalf("unread = %v", list["unreadCount"])
	}

	listed := h.doJSON(http.MethodGet, "/api/v2/notifications", nil, token)
	json.Unmarshal(listed.Body.Bytes(), &list)
	items := list["notifications"].([]interface{})
	if items[0].(map[string]interface{})["title"] != "U2" {
		t.Fatalf("expected newest first, got %v", items[0])
	}

	forbidden := h.doJSON(http.MethodPost, "/api/v2/notifications/"+newer.ID+"/read", nil, otherToken)
	if forbidden.Code != http.StatusNotFound {
		t.Fatalf("other user mark read: got %d %s", forbidden.Code, forbidden.Body.String())
	}

	marked := h.doJSON(http.MethodPost, "/api/v2/notifications/"+newer.ID+"/read", nil, token)
	if marked.Code != http.StatusNoContent {
		t.Fatalf("mark one: got %d", marked.Code)
	}
	again := h.doJSON(http.MethodPost, "/api/v2/notifications/"+newer.ID+"/read", nil, token)
	if again.Code != http.StatusNoContent {
		t.Fatalf("idempotent mark: got %d", again.Code)
	}

	all := h.doJSON(http.MethodPost, "/api/v2/notifications/read-all", nil, token)
	if all.Code != http.StatusNoContent {
		t.Fatalf("mark all: got %d", all.Code)
	}
	count = h.doJSON(http.MethodGet, "/api/v2/notifications/unread-count", nil, token)
	json.Unmarshal(count.Body.Bytes(), &list)
	if int(list["unreadCount"].(float64)) != 0 {
		t.Fatalf("unread after mark all = %v", list["unreadCount"])
	}
}

func TestPushDevices_RegisterRefreshUnregister(t *testing.T) {
	h := setupTestHarness(t)
	userID := h.createUser(t, "Phone", "phone@example.com", "CUSTOMER")
	token := h.tokenForUser(userID, []string{"CUSTOMER"})

	reg := h.doJSON(http.MethodPost, "/api/v2/notifications/devices", map[string]interface{}{
		"deviceId": "device-1", "token": "tok-1", "platform": "ios",
	}, token)
	if reg.Code != http.StatusNoContent {
		t.Fatalf("register: got %d %s", reg.Code, reg.Body.String())
	}
	refresh := h.doJSON(http.MethodPost, "/api/v2/notifications/devices", map[string]interface{}{
		"deviceId": "device-1", "token": "tok-2", "platform": "ios",
	}, token)
	if refresh.Code != http.StatusNoContent {
		t.Fatalf("refresh: got %d %s", refresh.Code, refresh.Body.String())
	}
	var count int64
	var tokens []string
	h.db.Model(&model.UserPushDevice{}).Where("user_id = ? AND device_id = ?", userID, "device-1").Count(&count)
	h.db.Model(&model.UserPushDevice{}).Where("user_id = ? AND device_id = ?", userID, "device-1").Pluck("token", &tokens)
	if count != 1 || len(tokens) != 1 || tokens[0] != "tok-2" {
		t.Fatalf("device count=%d tokens=%v", count, tokens)
	}

	del := h.doJSON(http.MethodDelete, "/api/v2/notifications/devices/device-1", nil, token)
	if del.Code != http.StatusNoContent {
		t.Fatalf("unregister: got %d %s", del.Code, del.Body.String())
	}
	h.db.Model(&model.UserPushDevice{}).Where("user_id = ? AND device_id = ?", userID, "device-1").Count(&count)
	if count != 0 {
		t.Fatal("device still registered")
	}
}

func TestStampLinkAndAuthenticatedEnroll(t *testing.T) {
	h := setupTestHarness(t)
	ownerID := h.createUser(t, "Owner", "link-owner@example.com", "SHOP_OWNER")
	ownerToken := h.tokenForUser(ownerID, []string{"SHOP_OWNER"})
	h.enableStampLoyalty(t, ownerID)
	shopID := h.createShopForOwner(t, ownerID, ownerToken, "Link Shop")
	h.putActiveStampProgram(t, shopID, ownerToken, 5)

	anon := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{}, "")
	if anon.Code != http.StatusCreated {
		t.Fatalf("anon enroll: %d %s", anon.Code, anon.Body.String())
	}
	var enrolled map[string]interface{}
	json.Unmarshal(anon.Body.Bytes(), &enrolled)
	holderID := enrolled["holderId"].(string)
	var userID *string
	h.db.Raw(`SELECT user_id FROM stamp_holder WHERE id = ?`, holderID).Row().Scan(&userID)
	if userID != nil {
		t.Fatalf("anonymous enroll linked user %v", *userID)
	}

	customerID := h.createUser(t, "Link", "link-customer@example.com", "CUSTOMER")
	customerToken := h.tokenForUser(customerID, []string{"CUSTOMER"})
	linked := h.doJSON(http.MethodPost, "/api/v2/stamp/link", map[string]interface{}{
		"holderId": holderID, "authenticationToken": enrolled["authenticationToken"],
	}, customerToken)
	if linked.Code != http.StatusOK {
		t.Fatalf("link: %d %s", linked.Code, linked.Body.String())
	}
	h.db.Raw(`SELECT user_id FROM stamp_holder WHERE id = ?`, holderID).Row().Scan(&userID)
	if userID == nil || *userID != customerID {
		t.Fatalf("linked user = %v", userID)
	}

	otherID := h.createUser(t, "Other", "link-other@example.com", "CUSTOMER")
	otherToken := h.tokenForUser(otherID, []string{"CUSTOMER"})
	rejected := h.doJSON(http.MethodPost, "/api/v2/stamp/link", map[string]interface{}{
		"holderId": holderID, "authenticationToken": enrolled["authenticationToken"],
	}, otherToken)
	if rejected.Code != http.StatusConflict {
		t.Fatalf("relink: %d %s", rejected.Code, rejected.Body.String())
	}

	authEnroll := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{}, customerToken)
	if authEnroll.Code != http.StatusCreated {
		t.Fatalf("auth enroll: %d %s", authEnroll.Code, authEnroll.Body.String())
	}
	json.Unmarshal(authEnroll.Body.Bytes(), &enrolled)
	h.db.Raw(`SELECT user_id FROM stamp_holder WHERE id = ?`, enrolled["holderId"]).Row().Scan(&userID)
	if userID == nil || *userID != customerID {
		t.Fatalf("authenticated enroll user = %v", userID)
	}
}

func TestBirthdayJobAndCampaignAndRedeem(t *testing.T) {
	h := setupTestHarness(t)
	ownerID := h.createUser(t, "Owner", "bday-owner@example.com", "SHOP_OWNER")
	ownerToken := h.tokenForUser(ownerID, []string{"SHOP_OWNER"})
	h.enableStampLoyalty(t, ownerID)
	shopID := h.createShopForOwner(t, ownerID, ownerToken, "Birthday Shop")
	h.putActiveStampProgram(t, shopID, ownerToken, 5)

	loc, _ := time.LoadLocation(retention.DefaultTimezone)
	today := time.Now().In(loc)
	regularID := h.createUser(t, "Regular", "regular-bday@example.com", "CUSTOMER")
	regularToken := h.tokenForUser(regularID, []string{"CUSTOMER"})
	h.db.Model(&auth.User{}).Where("id = ?", regularID).Updates(map[string]interface{}{
		"birthday_month": int(today.Month()),
		"birthday_day":   today.Day(),
	})

	enroll := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{}, "")
	var card map[string]interface{}
	json.Unmarshal(enroll.Body.Bytes(), &card)
	h.doJSON(http.MethodPost, "/api/v2/stamp/link", map[string]interface{}{
		"holderId": card["holderId"], "authenticationToken": card["authenticationToken"],
	}, regularToken)

	unsetID := h.createUser(t, "Unset", "unset-bday@example.com", "CUSTOMER")
	unsetToken := h.tokenForUser(unsetID, []string{"CUSTOMER"})
	enroll2 := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{}, "")
	json.Unmarshal(enroll2.Body.Bytes(), &card)
	h.doJSON(http.MethodPost, "/api/v2/stamp/link", map[string]interface{}{
		"holderId": card["holderId"], "authenticationToken": card["authenticationToken"],
	}, unsetToken)

	unlinked := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{}, "")
	if unlinked.Code != http.StatusCreated {
		t.Fatal(unlinked.Body.String())
	}

	adminID := h.createUser(t, "Admin", "bday-admin@example.com", "ADMIN")
	adminToken := h.tokenForUser(adminID, []string{"admin"})
	run := h.doJSON(http.MethodPost, "/api/v2/retention/birthday-run", nil, adminToken)
	if run.Code != http.StatusNoContent {
		t.Fatalf("birthday job: %d %s", run.Code, run.Body.String())
	}
	runAgain := h.doJSON(http.MethodPost, "/api/v2/retention/birthday-run", nil, adminToken)
	if runAgain.Code != http.StatusNoContent {
		t.Fatalf("birthday job rerun: %d %s", runAgain.Code, runAgain.Body.String())
	}

	var offers int64
	h.db.Model(&model.RetentionOffer{}).Where("user_id = ? AND shop_id = ? AND offer_type = ?", regularID, shopID, "BIRTHDAY").Count(&offers)
	if offers != 1 {
		t.Fatalf("birthday offers = %d", offers)
	}
	h.db.Model(&model.RetentionOffer{}).Where("user_id = ?", unsetID).Count(&offers)
	if offers != 0 {
		t.Fatal("unset birthday received an offer")
	}
	var notes int64
	h.db.Model(&model.UserNotification{}).Where("user_id = ? AND notification_type = ?", regularID, "BIRTHDAY").Count(&notes)
	if notes != 1 {
		t.Fatalf("birthday notifications = %d", notes)
	}
	var body string
	h.db.Raw(`SELECT body FROM user_notification WHERE user_id = ? AND notification_type = ?`, regularID, "BIRTHDAY").Row().Scan(&body)
	if body != retention.BirthdayOfferCopy {
		t.Fatalf("copy = %q", body)
	}

	customerID := h.createUser(t, "Cust", "camp-cust@example.com", "CUSTOMER")
	outsiderID := h.createUser(t, "Out", "camp-out@example.com", "CUSTOMER")
	outsiderToken := h.tokenForUser(outsiderID, []string{"CUSTOMER"})
	enroll3 := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{}, "")
	json.Unmarshal(enroll3.Body.Bytes(), &card)
	h.doJSON(http.MethodPost, "/api/v2/stamp/link", map[string]interface{}{
		"holderId": card["holderId"], "authenticationToken": card["authenticationToken"],
	}, h.tokenForUser(customerID, []string{"CUSTOMER"}))

	denied := h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/retention/campaigns", map[string]interface{}{
		"message": "Pasta night. Tonight only.",
	}, outsiderToken)
	if denied.Code != http.StatusForbidden {
		t.Fatalf("unauthorized campaign: %d %s", denied.Code, denied.Body.String())
	}

	starterOwner := h.createUser(t, "Starter", "starter-camp@example.com", "SHOP_OWNER")
	starterToken := h.tokenForUser(starterOwner, []string{"SHOP_OWNER"})
	starterTier := model.PlanTierStarter
	h.createOwnerSubscription(t, starterOwner, model.PlanModePreset, &starterTier)
	starterShop := h.createShopForOwner(t, starterOwner, starterToken, "Starter Shop")
	blocked := h.doJSON(http.MethodPost, "/api/v2/shop/"+starterShop+"/retention/campaigns", map[string]interface{}{
		"message": "Nope",
	}, starterToken)
	if blocked.Code != http.StatusPaymentRequired {
		t.Fatalf("unentitled campaign: %d %s", blocked.Code, blocked.Body.String())
	}

	expires := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)
	sent := h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/retention/campaigns", map[string]interface{}{
		"message": "Pasta night. Tonight only.", "perkTitle": "Garlic bread", "expiresAt": expires,
	}, ownerToken)
	if sent.Code != http.StatusCreated {
		t.Fatalf("campaign: %d %s", sent.Code, sent.Body.String())
	}
	var result map[string]interface{}
	json.Unmarshal(sent.Body.Bytes(), &result)
	// regular + unset + customer are linked; anonymous enroll is not
	if int(result["notifiedUsers"].(float64)) != 3 {
		t.Fatalf("notified = %v", result["notifiedUsers"])
	}

	var offer model.RetentionOffer
	if err := h.db.Where("user_id = ? AND offer_type = ?", regularID, "BIRTHDAY").First(&offer).Error; err != nil {
		t.Fatal(err)
	}
	redeemed := h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/retention/offers/"+offer.ID+"/redeem", nil, ownerToken)
	if redeemed.Code != http.StatusOK {
		t.Fatalf("redeem: %d %s", redeemed.Code, redeemed.Body.String())
	}
	again := h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/retention/offers/"+offer.ID+"/redeem", nil, ownerToken)
	if again.Code != http.StatusOK {
		t.Fatalf("second redeem: %d %s", again.Code, again.Body.String())
	}

	var campaignOffer model.RetentionOffer
	if err := h.db.Where("user_id = ? AND offer_type = ?", customerID, "CAMPAIGN").First(&campaignOffer).Error; err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour)
	h.db.Model(&campaignOffer).Update("expires_at", past)
	expired := h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/retention/offers/"+campaignOffer.ID+"/redeem", nil, ownerToken)
	if expired.Code != http.StatusConflict {
		t.Fatalf("expired redeem: %d %s", expired.Code, expired.Body.String())
	}

	otherOwner := h.createUser(t, "Other Owner", "other-shop-owner@example.com", "SHOP_OWNER")
	otherOwnerToken := h.tokenForUser(otherOwner, []string{"SHOP_OWNER"})
	growth := model.PlanTierGrowth
	h.createOwnerSubscription(t, otherOwner, model.PlanModePreset, &growth)
	otherShop := h.createShopForOwner(t, otherOwner, otherOwnerToken, "Other Shop")
	cross := h.doJSON(http.MethodPost, "/api/v2/shop/"+otherShop+"/retention/offers/"+offer.ID+"/redeem", nil, otherOwnerToken)
	if cross.Code != http.StatusForbidden && cross.Code != http.StatusNotFound {
		t.Fatalf("cross shop: %d %s", cross.Code, cross.Body.String())
	}

	mine := h.doJSON(http.MethodGet, "/api/v2/retention/offers", nil, regularToken)
	var mineBody map[string]interface{}
	json.Unmarshal(mine.Body.Bytes(), &mineBody)
	found := false
	for _, item := range mineBody["offers"].([]interface{}) {
		row := item.(map[string]interface{})
		if row["id"] == offer.ID && row["shopId"] == shopID {
			found = true
		}
	}
	if !found {
		t.Fatalf("own offers missing birthday offer: %s", mine.Body.String())
	}
}

func TestQuietPeriodAnalytics(t *testing.T) {
	h := setupTestHarness(t)
	ownerID := h.createUser(t, "Quiet Owner", "quiet-owner@example.com", "SHOP_OWNER")
	ownerToken := h.tokenForUser(ownerID, []string{"SHOP_OWNER"})
	h.seedSubscriptionCatalog(t)
	pro := model.PlanTierPro
	h.createOwnerSubscription(t, ownerID, model.PlanModePreset, &pro)
	shopA := h.createShopForOwner(t, ownerID, ownerToken, "Quiet A")
	shopB := h.createShopForOwner(t, ownerID, ownerToken, "Quiet B")
	h.putActiveStampProgram(t, shopA, ownerToken, 5)

	enroll := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopA+"/stamp/enroll", map[string]interface{}{}, "")
	var card map[string]interface{}
	json.Unmarshal(enroll.Body.Bytes(), &card)
	var stampCard model.StampCard
	h.db.Where("serial = ?", card["serial"]).First(&stampCard)

	loc, _ := time.LoadLocation("Europe/Belgrade")
	now := time.Now().In(loc)
	tuesday := now
	for tuesday.Weekday() != time.Tuesday {
		tuesday = tuesday.AddDate(0, 0, -1)
	}
	tuesdayMorning := time.Date(tuesday.Year(), tuesday.Month(), tuesday.Day(), 8, 0, 0, 0, loc)
	if tuesdayMorning.After(now) {
		tuesdayMorning = tuesdayMorning.AddDate(0, 0, -7)
	}
	insert := func(at time.Time, n int) {
		for i := 0; i < n; i++ {
			h.db.Create(&model.StampEvent{
				ID: uuid.New().String(), StampCardID: stampCard.ID, ShopID: shopA,
				EventType: model.StampEventTypeStamp, CreatedAt: at,
			})
		}
	}
	insert(tuesdayMorning, 1)
	for _, offset := range []int{1, 2, 3, 4, 5, 6} {
		day := tuesdayMorning.AddDate(0, 0, -offset)
		if day.Before(now.AddDate(0, 0, -27)) {
			day = tuesdayMorning.AddDate(0, 0, offset)
		}
		insert(time.Date(day.Year(), day.Month(), day.Day(), 8, 0, 0, 0, loc), 4)
	}

	starterID := h.createUser(t, "No Analytics", "no-analytics@example.com", "SHOP_OWNER")
	starterToken := h.tokenForUser(starterID, []string{"SHOP_OWNER"})
	starterTier := model.PlanTierStarter
	h.createOwnerSubscription(t, starterID, model.PlanModePreset, &starterTier)
	h.createShopForOwner(t, starterID, starterToken, "Starter Analytics")
	blocked := h.doJSON(http.MethodGet, "/api/v2/dashboard/analytics", nil, starterToken)
	if blocked.Code != http.StatusPaymentRequired {
		t.Fatalf("unentitled analytics: %d", blocked.Code)
	}

	ok := h.doJSON(http.MethodGet, "/api/v2/dashboard/analytics?shopId="+shopA, nil, ownerToken)
	if ok.Code != http.StatusOK {
		t.Fatalf("analytics: %d %s", ok.Code, ok.Body.String())
	}
	var body map[string]interface{}
	json.Unmarshal(ok.Body.Bytes(), &body)
	shops := body["shops"].([]interface{})
	if len(shops) != 1 || shops[0].(map[string]interface{})["shopId"] != shopA {
		t.Fatalf("shop scope = %v", shops)
	}
	quiet := shops[0].(map[string]interface{})["quietPeriods"].(map[string]interface{})
	if quiet["insufficientData"] == true {
		t.Fatalf("expected sufficient quiet data: %v", quiet)
	}
	quietest := quiet["quietest"].([]interface{})
	found := false
	for _, slot := range quietest {
		row := slot.(map[string]interface{})
		if row["weekday"] == "Tuesday" && row["daypart"] == "morning" {
			found = true
		}
	}
	if !found {
		t.Fatalf("Tuesday morning not quietest: %v", quietest)
	}

	emptyShop := h.doJSON(http.MethodGet, "/api/v2/dashboard/analytics?shopId="+shopB, nil, ownerToken)
	json.Unmarshal(emptyShop.Body.Bytes(), &body)
	quiet = body["shops"].([]interface{})[0].(map[string]interface{})["quietPeriods"].(map[string]interface{})
	if quiet["insufficientData"] != true {
		t.Fatalf("empty shop should be insufficient: %v", quiet)
	}
	_ = shopB
}
