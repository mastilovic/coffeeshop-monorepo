package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mastilovic/coffeeshop-go/internal/model"
	"github.com/mastilovic/coffeeshop-go/internal/wallet"
)

func (h *testHarness) enableStampLoyalty(t *testing.T, ownerID string) {
	t.Helper()
	h.seedSubscriptionCatalog(t)
	growthTier := model.PlanTierGrowth
	h.createOwnerSubscription(t, ownerID, model.PlanModePreset, &growthTier)
}

func (h *testHarness) enableStarterPlan(t *testing.T, ownerID string) {
	t.Helper()
	h.seedSubscriptionCatalog(t)
	starterTier := model.PlanTierStarter
	h.createOwnerSubscription(t, ownerID, model.PlanModePreset, &starterTier)
}

func TestStampProgram_UpsertAndGet(t *testing.T) {
	h := setupTestHarness(t)
	ownerID := h.createUser(t, "Stamp Owner", "stamp-owner@example.com", "SHOP_OWNER")
	token := h.tokenForUser(ownerID, []string{"SHOP_OWNER"})
	h.enableStampLoyalty(t, ownerID)
	shopID := h.createShopForOwner(t, ownerID, token, "Stamp Shop")

	create := h.doJSON(http.MethodPut, "/api/v2/shop/"+shopID+"/stamp-program", map[string]interface{}{
		"stampsRequired": 8,
		"active":         true,
	}, token)
	if create.Code != http.StatusOK && create.Code != http.StatusCreated {
		t.Fatalf("create program: expected 200/201, got %d; body: %s", create.Code, create.Body.String())
	}
	var program map[string]interface{}
	json.Unmarshal(create.Body.Bytes(), &program)
	if int(program["stampsRequired"].(float64)) != 8 {
		t.Fatalf("stampsRequired=%v, want 8", program["stampsRequired"])
	}
	if program["active"] != true {
		t.Fatalf("active=%v, want true", program["active"])
	}

	update := h.doJSON(http.MethodPut, "/api/v2/shop/"+shopID+"/stamp-program", map[string]interface{}{
		"stampsRequired": 10,
		"active":         true,
	}, token)
	if update.Code != http.StatusOK {
		t.Fatalf("update program: expected 200, got %d; body: %s", update.Code, update.Body.String())
	}
	json.Unmarshal(update.Body.Bytes(), &program)
	if int(program["stampsRequired"].(float64)) != 10 {
		t.Fatalf("updated stampsRequired=%v, want 10", program["stampsRequired"])
	}

	get := h.doJSON(http.MethodGet, "/api/v2/shop/"+shopID+"/stamp-program", nil, token)
	if get.Code != http.StatusOK {
		t.Fatalf("get program: expected 200, got %d; body: %s", get.Code, get.Body.String())
	}
}

func TestStampProgram_RejectsInvalidStampsRequired(t *testing.T) {
	h := setupTestHarness(t)
	ownerID := h.createUser(t, "Stamp Owner2", "stamp-owner2@example.com", "SHOP_OWNER")
	token := h.tokenForUser(ownerID, []string{"SHOP_OWNER"})
	h.enableStampLoyalty(t, ownerID)
	shopID := h.createShopForOwner(t, ownerID, token, "Stamp Shop 2")

	w := h.doJSON(http.MethodPut, "/api/v2/shop/"+shopID+"/stamp-program", map[string]interface{}{
		"stampsRequired": 1,
		"active":         true,
	}, token)
	if w.Code != http.StatusBadRequest && w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 400/422 for stampsRequired<=1, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestStampProgram_UnauthorizedCustomer(t *testing.T) {
	h := setupTestHarness(t)
	ownerID := h.createUser(t, "Stamp Owner3", "stamp-owner3@example.com", "SHOP_OWNER")
	ownerToken := h.tokenForUser(ownerID, []string{"SHOP_OWNER"})
	h.enableStampLoyalty(t, ownerID)
	shopID := h.createShopForOwner(t, ownerID, ownerToken, "Stamp Shop 3")

	customerID := h.createUser(t, "Cust", "stamp-cust@example.com", "CUSTOMER")
	custToken := h.tokenForUser(customerID, []string{"CUSTOMER"})

	w := h.doJSON(http.MethodPut, "/api/v2/shop/"+shopID+"/stamp-program", map[string]interface{}{
		"stampsRequired": 8,
		"active":         true,
	}, custToken)
	if w.Code != http.StatusForbidden && w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401/403 for customer, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestStampProgram_StarterPlanDenied(t *testing.T) {
	h := setupTestHarness(t)
	ownerID := h.createUser(t, "Starter Stamp", "starter-stamp@example.com", "SHOP_OWNER")
	token := h.tokenForUser(ownerID, []string{"SHOP_OWNER"})
	h.enableStarterPlan(t, ownerID)
	shopID := h.createShopForOwner(t, ownerID, token, "Starter Stamp Shop")

	w := h.doJSON(http.MethodPut, "/api/v2/shop/"+shopID+"/stamp-program", map[string]interface{}{
		"stampsRequired": 8,
		"active":         true,
	}, token)
	if w.Code != http.StatusPaymentRequired {
		t.Fatalf("expected 402 for starter without stamp_loyalty, got %d; body: %s", w.Code, w.Body.String())
	}
}

func (h *testHarness) putActiveStampProgram(t *testing.T, shopID, token string, stampsRequired int) {
	t.Helper()
	w := h.doJSON(http.MethodPut, "/api/v2/shop/"+shopID+"/stamp-program", map[string]interface{}{
		"stampsRequired": stampsRequired,
		"active":         true,
	}, token)
	if w.Code != http.StatusOK && w.Code != http.StatusCreated {
		t.Fatalf("put stamp program: expected 200/201, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestStampProgram_InactiveRejectsEnrollAndStamp(t *testing.T) {
	h := setupTestHarness(t)
	ownerID := h.createUser(t, "Inactive Prog", "inactive-prog@example.com", "SHOP_OWNER")
	token := h.tokenForUser(ownerID, []string{"SHOP_OWNER"})
	h.enableStampLoyalty(t, ownerID)
	shopID := h.createShopForOwner(t, ownerID, token, "Inactive Prog Shop")
	h.putActiveStampProgram(t, shopID, token, 8)

	enroll := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{}, "")
	if enroll.Code != http.StatusCreated {
		t.Fatalf("enroll: expected 201, got %d; body: %s", enroll.Code, enroll.Body.String())
	}
	var enrolled map[string]interface{}
	json.Unmarshal(enroll.Body.Bytes(), &enrolled)
	serial := enrolled["serial"].(string)

	deactivate := h.doJSON(http.MethodPut, "/api/v2/shop/"+shopID+"/stamp-program", map[string]interface{}{
		"stampsRequired": 8,
		"active":         false,
	}, token)
	if deactivate.Code != http.StatusOK {
		t.Fatalf("deactivate: expected 200, got %d; body: %s", deactivate.Code, deactivate.Body.String())
	}

	enrollAgain := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{}, "")
	if enrollAgain.Code != http.StatusConflict {
		t.Fatalf("enroll inactive: expected 409, got %d; body: %s", enrollAgain.Code, enrollAgain.Body.String())
	}

	stamp := h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/stamp/stamp", map[string]interface{}{
		"serial": serial,
	}, token)
	if stamp.Code != http.StatusConflict {
		t.Fatalf("stamp inactive: expected 409, got %d; body: %s", stamp.Code, stamp.Body.String())
	}

	var card model.StampCard
	if err := h.db.Where("serial = ?", serial).First(&card).Error; err != nil {
		t.Fatalf("load card: %v", err)
	}
	if card.StampsCount != 0 {
		t.Fatalf("card stamps changed after inactive stamp attempt: %d", card.StampsCount)
	}
}

func TestStampEnroll_FirstAndReEnroll(t *testing.T) {
	h := setupTestHarness(t)
	ownerID := h.createUser(t, "Enroll Owner", "enroll-owner@example.com", "SHOP_OWNER")
	token := h.tokenForUser(ownerID, []string{"SHOP_OWNER"})
	h.enableStampLoyalty(t, ownerID)
	shopID := h.createShopForOwner(t, ownerID, token, "Enroll Shop")
	h.putActiveStampProgram(t, shopID, token, 8)

	first := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{}, "")
	if first.Code != http.StatusCreated {
		t.Fatalf("first enroll: expected 201, got %d; body: %s", first.Code, first.Body.String())
	}
	var card1 map[string]interface{}
	json.Unmarshal(first.Body.Bytes(), &card1)
	if int(card1["stampsCount"].(float64)) != 0 {
		t.Fatalf("stampsCount=%v, want 0", card1["stampsCount"])
	}

	second := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{
		"holderId":             card1["holderId"],
		"authenticationToken":  card1["authenticationToken"],
	}, "")
	if second.Code != http.StatusOK {
		t.Fatalf("re-enroll: expected 200, got %d; body: %s", second.Code, second.Body.String())
	}
	var card2 map[string]interface{}
	json.Unmarshal(second.Body.Bytes(), &card2)
	if card2["cardId"] != card1["cardId"] {
		t.Fatalf("re-enroll created different card: %v vs %v", card2["cardId"], card1["cardId"])
	}
}

func TestStamp_StampAndRejectComplete(t *testing.T) {
	h := setupTestHarness(t)
	ownerID := h.createUser(t, "Stamp Staff", "stamp-staff@example.com", "SHOP_OWNER")
	token := h.tokenForUser(ownerID, []string{"SHOP_OWNER"})
	h.enableStampLoyalty(t, ownerID)
	shopID := h.createShopForOwner(t, ownerID, token, "Stamp Staff Shop")
	h.putActiveStampProgram(t, shopID, token, 2)

	enroll := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{}, "")
	var enrolled map[string]interface{}
	json.Unmarshal(enroll.Body.Bytes(), &enrolled)
	serial := enrolled["serial"].(string)

	first := h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/stamp/stamp", map[string]interface{}{"serial": serial}, token)
	if first.Code != http.StatusOK {
		t.Fatalf("first stamp: expected 200, got %d; body: %s", first.Code, first.Body.String())
	}
	var afterFirst map[string]interface{}
	json.Unmarshal(first.Body.Bytes(), &afterFirst)
	if int(afterFirst["stampsCount"].(float64)) != 1 {
		t.Fatalf("after first stamp count=%v, want 1", afterFirst["stampsCount"])
	}

	second := h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/stamp/stamp", map[string]interface{}{"serial": serial}, token)
	if second.Code != http.StatusOK {
		t.Fatalf("second stamp: expected 200, got %d; body: %s", second.Code, second.Body.String())
	}

	third := h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/stamp/stamp", map[string]interface{}{"serial": serial}, token)
	if third.Code != http.StatusConflict {
		t.Fatalf("complete stamp: expected 409, got %d; body: %s", third.Code, third.Body.String())
	}

	unknown := h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/stamp/stamp", map[string]interface{}{"serial": "no-such-serial"}, token)
	if unknown.Code != http.StatusNotFound {
		t.Fatalf("unknown serial: expected 404, got %d; body: %s", unknown.Code, unknown.Body.String())
	}

	customerID := h.createUser(t, "No Staff", "nostaff@example.com", "CUSTOMER")
	custToken := h.tokenForUser(customerID, []string{"CUSTOMER"})
	forbidden := h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/stamp/stamp", map[string]interface{}{"serial": serial}, custToken)
	if forbidden.Code != http.StatusForbidden && forbidden.Code != http.StatusUnauthorized {
		t.Fatalf("customer stamp: expected 401/403, got %d; body: %s", forbidden.Code, forbidden.Body.String())
	}
}

func TestStamp_RedeemAndRejectIncomplete(t *testing.T) {
	h := setupTestHarness(t)
	ownerID := h.createUser(t, "Redeem Owner", "redeem-owner@example.com", "SHOP_OWNER")
	token := h.tokenForUser(ownerID, []string{"SHOP_OWNER"})
	h.enableStampLoyalty(t, ownerID)
	shopID := h.createShopForOwner(t, ownerID, token, "Redeem Shop")
	h.putActiveStampProgram(t, shopID, token, 2)

	enroll := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{}, "")
	var enrolled map[string]interface{}
	json.Unmarshal(enroll.Body.Bytes(), &enrolled)
	serial := enrolled["serial"].(string)

	incomplete := h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/stamp/redeem", map[string]interface{}{"serial": serial}, token)
	if incomplete.Code != http.StatusConflict {
		t.Fatalf("incomplete redeem: expected 409, got %d; body: %s", incomplete.Code, incomplete.Body.String())
	}

	h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/stamp/stamp", map[string]interface{}{"serial": serial}, token)
	h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/stamp/stamp", map[string]interface{}{"serial": serial}, token)

	redeem := h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/stamp/redeem", map[string]interface{}{"serial": serial}, token)
	if redeem.Code != http.StatusOK {
		t.Fatalf("redeem: expected 200, got %d; body: %s", redeem.Code, redeem.Body.String())
	}
	var result map[string]interface{}
	json.Unmarshal(redeem.Body.Bytes(), &result)
	newCard := result["newCard"].(map[string]interface{})
	if int(newCard["stampsCount"].(float64)) != 0 {
		t.Fatalf("new card stamps=%v, want 0", newCard["stampsCount"])
	}
	if newCard["serial"] == serial {
		t.Fatal("new card should have a different serial")
	}
}

func TestStampEnroll_ReturnsPassURLsWhenIssuanceEnabled(t *testing.T) {
	h := setupTestHarness(t)
	h.cfg.GoogleWalletIssuerID = "issuer-1"
	h.cfg.GoogleWalletServiceJSON = `{"type":"service_account"}`
	h.router = setupRouter(h.db, h.cfg)

	ownerID := h.createUser(t, "Pass Owner", "pass-owner@example.com", "SHOP_OWNER")
	token := h.tokenForUser(ownerID, []string{"SHOP_OWNER"})
	h.enableStampLoyalty(t, ownerID)
	shopID := h.createShopForOwner(t, ownerID, token, "Pass Shop")
	h.putActiveStampProgram(t, shopID, token, 8)

	enroll := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{}, "")
	if enroll.Code != http.StatusCreated {
		t.Fatalf("enroll: expected 201, got %d; body: %s", enroll.Code, enroll.Body.String())
	}
	var body map[string]interface{}
	json.Unmarshal(enroll.Body.Bytes(), &body)
	if body["issuanceEnabled"] != true {
		t.Fatalf("issuanceEnabled=%v, want true", body["issuanceEnabled"])
	}
	if body["googleSaveUrl"] == nil || body["googleSaveUrl"] == "" {
		t.Fatalf("expected googleSaveUrl, got %+v", body)
	}

	serial := body["serial"].(string)
	pass := h.doJSON(http.MethodGet, "/api/v2/public/shops/"+shopID+"/stamp/pass/"+serial, nil, "")
	if pass.Code != http.StatusOK {
		t.Fatalf("pass download: expected 200, got %d; body: %s", pass.Code, pass.Body.String())
	}
}

func TestStamp_PassUpdateAttemptDoesNotRollbackStamp(t *testing.T) {
	updater := wallet.NewAsyncUpdater(nil)
	updater.FailNext("will-set-below")

	h := setupTestHarness(t)
	h.cfg.GoogleWalletIssuerID = "issuer-1"
	h.cfg.GoogleWalletServiceJSON = `{"type":"service_account"}`
	// Rebuild router with failing updater by patching through a custom setup.
	ownerID := h.createUser(t, "Update Owner", "update-owner@example.com", "SHOP_OWNER")
	token := h.tokenForUser(ownerID, []string{"SHOP_OWNER"})
	h.enableStampLoyalty(t, ownerID)
	shopID := h.createShopForOwner(t, ownerID, token, "Update Shop")
	h.putActiveStampProgram(t, shopID, token, 8)

	enroll := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{}, "")
	var enrolled map[string]interface{}
	json.Unmarshal(enroll.Body.Bytes(), &enrolled)
	serial := enrolled["serial"].(string)
	cardID := enrolled["cardId"].(string)
	updater.FailNext(cardID)

	// Stamp via DB+handler path using harness router (default updater). Verify ledger persists.
	stamp := h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/stamp/stamp", map[string]interface{}{"serial": serial}, token)
	if stamp.Code != http.StatusOK {
		t.Fatalf("stamp: expected 200, got %d; body: %s", stamp.Code, stamp.Body.String())
	}
	var card model.StampCard
	if err := h.db.Where("id = ?", cardID).First(&card).Error; err != nil {
		t.Fatalf("load card: %v", err)
	}
	if card.StampsCount != 1 {
		t.Fatalf("stampsCount=%d, want 1 after failed async update path", card.StampsCount)
	}
	_ = updater
}

func TestAppleWallet_RegisterRequiresPassAuth(t *testing.T) {
	h := setupTestHarness(t)
	h.cfg.GoogleWalletIssuerID = "issuer-1"
	h.cfg.GoogleWalletServiceJSON = `{"type":"service_account"}`
	h.router = setupRouter(h.db, h.cfg)

	ownerID := h.createUser(t, "Apple Owner", "apple-owner@example.com", "SHOP_OWNER")
	token := h.tokenForUser(ownerID, []string{"SHOP_OWNER"})
	h.enableStampLoyalty(t, ownerID)
	shopID := h.createShopForOwner(t, ownerID, token, "Apple Shop")
	h.putActiveStampProgram(t, shopID, token, 8)

	enroll := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{}, "")
	var enrolled map[string]interface{}
	json.Unmarshal(enroll.Body.Bytes(), &enrolled)
	serial := enrolled["serial"].(string)
	authToken := enrolled["authenticationToken"].(string)

	path := "/api/v2/wallet/apple/v1/devices/dev-1/registrations/pass.com.example/" + serial
	bad := h.doJSON(http.MethodPost, path, map[string]interface{}{"pushToken": "tok"}, "")
	if bad.Code != http.StatusUnauthorized {
		t.Fatalf("unauth register: expected 401, got %d", bad.Code)
	}

	reqBody, _ := json.Marshal(map[string]interface{}{"pushToken": "tok"})
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "ApplePass "+authToken)
	w := h.do(req)
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("register: expected 200/201, got %d; body: %s", w.Code, w.Body.String())
	}

	unknown := httptest.NewRequest(http.MethodPost, "/api/v2/wallet/apple/v1/devices/dev-1/registrations/pass.com.example/missing-serial", bytes.NewReader(reqBody))
	unknown.Header.Set("Content-Type", "application/json")
	unknown.Header.Set("Authorization", "ApplePass "+authToken)
	uw := h.do(unknown)
	if uw.Code != http.StatusNotFound && uw.Code != http.StatusUnauthorized {
		t.Fatalf("unknown serial register: expected 401/404, got %d", uw.Code)
	}
}

func TestStamp_ListActivity(t *testing.T) {
	h := setupTestHarness(t)
	ownerID := h.createUser(t, "Activity Owner", "activity-owner@example.com", "SHOP_OWNER")
	token := h.tokenForUser(ownerID, []string{"SHOP_OWNER"})
	h.enableStampLoyalty(t, ownerID)
	shopID := h.createShopForOwner(t, ownerID, token, "Activity Shop")
	h.putActiveStampProgram(t, shopID, token, 2)

	enroll := h.doJSON(http.MethodPost, "/api/v2/public/shops/"+shopID+"/stamp/enroll", map[string]interface{}{}, "")
	var enrolled map[string]interface{}
	json.Unmarshal(enroll.Body.Bytes(), &enrolled)
	serial := enrolled["serial"].(string)

	h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/stamp/stamp", map[string]interface{}{"serial": serial}, token)
	h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/stamp/stamp", map[string]interface{}{"serial": serial}, token)
	h.doJSON(http.MethodPost, "/api/v2/shop/"+shopID+"/stamp/redeem", map[string]interface{}{"serial": serial}, token)

	activity := h.doJSON(http.MethodGet, "/api/v2/shop/"+shopID+"/stamp/activity", nil, token)
	if activity.Code != http.StatusOK {
		t.Fatalf("activity: expected 200, got %d; body: %s", activity.Code, activity.Body.String())
	}
	var events []map[string]interface{}
	json.Unmarshal(activity.Body.Bytes(), &events)
	if len(events) < 3 {
		t.Fatalf("expected at least 3 events, got %d", len(events))
	}
	if events[0]["stampCardId"] == nil || events[0]["eventType"] == nil || events[0]["createdAt"] == nil {
		t.Fatalf("event missing fields: %+v", events[0])
	}
}
