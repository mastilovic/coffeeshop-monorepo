package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mastilovic/coffeeshop-go/internal/apperror"
	"github.com/mastilovic/coffeeshop-go/internal/auth"
	"github.com/mastilovic/coffeeshop-go/internal/model"
	"github.com/mastilovic/coffeeshop-go/internal/subscription"
	"github.com/mastilovic/coffeeshop-go/internal/wallet"
	"gorm.io/gorm"
)

type StampHandler struct {
	db             *gorm.DB
	currentUserSvc *auth.CurrentUserService
	authorizer     *auth.ShopAuthorizer
	entitlements   *subscription.EntitlementService
	walletCfg      wallet.Config
	passUpdater    PassUpdater
}

// PassUpdater pushes wallet pass updates after ledger changes. Optional in tests.
type PassUpdater interface {
	EnqueueUpdate(cardID string)
}

func NewStampHandler(
	db *gorm.DB,
	currentUserSvc *auth.CurrentUserService,
	authorizer *auth.ShopAuthorizer,
	entitlements *subscription.EntitlementService,
	walletCfg wallet.Config,
	passUpdater PassUpdater,
) *StampHandler {
	return &StampHandler{
		db:             db,
		currentUserSvc: currentUserSvc,
		authorizer:     authorizer,
		entitlements:   entitlements,
		walletCfg:      walletCfg,
		passUpdater:    passUpdater,
	}
}

type stampProgramRequest struct {
	StampsRequired int  `json:"stampsRequired"`
	Active         bool `json:"active"`
}

func (h *StampHandler) GetProgram(w http.ResponseWriter, r *http.Request) {
	shopID := chi.URLParam(r, "shopId")
	var program model.StampProgram
	err := h.db.WithContext(r.Context()).Where("shop_id = ?", shopID).First(&program).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		apperror.WriteError(w, apperror.NotFound("Stamp program not found"))
		return
	}
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to load stamp program"))
		return
	}
	writeJSON(w, http.StatusOK, program)
}

func (h *StampHandler) UpsertProgram(w http.ResponseWriter, r *http.Request) {
	user, err := h.currentUserSvc.RequireCurrentUser(r.Context())
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	shopID := chi.URLParam(r, "shopId")
	if err := h.authorizer.RequireShopOwnerOrEmployeeOrAdmin(r.Context(), shopID); err != nil {
		apperror.WriteError(w, err)
		return
	}

	userID, err := uuid.Parse(user.ID)
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Invalid user id"))
		return
	}
	shopUUID, err := uuid.Parse(shopID)
	if err != nil {
		apperror.WriteError(w, apperror.BadRequest("Invalid shop id"))
		return
	}
	isAdmin := h.authorizer.IsAdmin(r.Context())
	if !subscription.RequireFeature(w, r, h.entitlements, userID, shopUUID, isAdmin, subscription.FeatureStampLoyalty) {
		return
	}

	var req stampProgramRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.WriteError(w, apperror.BadRequest("Invalid request body"))
		return
	}
	if req.StampsRequired < 2 {
		apperror.WriteError(w, apperror.BadRequest("stampsRequired must be at least 2"))
		return
	}

	var existing model.StampProgram
	err = h.db.WithContext(r.Context()).Where("shop_id = ?", shopID).First(&existing).Error
	created := false
	if errors.Is(err, gorm.ErrRecordNotFound) {
		existing = model.StampProgram{
			ID:             uuid.New().String(),
			ShopID:         shopID,
			StampsRequired: req.StampsRequired,
			Active:         req.Active,
		}
		if err := h.db.WithContext(r.Context()).Create(&existing).Error; err != nil {
			apperror.WriteError(w, apperror.Internal("Failed to create stamp program"))
			return
		}
		created = true
	} else if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to load stamp program"))
		return
	} else {
		existing.StampsRequired = req.StampsRequired
		existing.Active = req.Active
		existing.UpdatedAt = time.Now().UTC()
		if err := h.db.WithContext(r.Context()).Save(&existing).Error; err != nil {
			apperror.WriteError(w, apperror.Internal("Failed to update stamp program"))
			return
		}
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, existing)
}

type enrollResponse struct {
	CardID            string `json:"cardId"`
	Serial            string `json:"serial"`
	StampsCount       int    `json:"stampsCount"`
	StampsRequired    int    `json:"stampsRequired"`
	HolderID          string `json:"holderId"`
	AuthToken         string `json:"authenticationToken"`
	IssuanceEnabled   bool   `json:"issuanceEnabled"`
	ApplePassURL      string `json:"applePassUrl,omitempty"`
	GoogleSaveURL     string `json:"googleSaveUrl,omitempty"`
	EnrollUnavailable bool   `json:"enrollUnavailable,omitempty"`
	Message           string `json:"message,omitempty"`
}

func (h *StampHandler) Enroll(w http.ResponseWriter, r *http.Request) {
	shopID := chi.URLParam(r, "shopId")

	program, err := h.requireActiveProgram(r, shopID)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	holderID := uuid.New().String()
	authToken, err := randomHex(32)
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to create stamp holder"))
		return
	}
	holder := model.StampHolder{
		ID:                  holderID,
		AuthenticationToken: authToken,
		UserID:              h.optionalUserID(r),
	}

	serial, err := randomHex(24)
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to create stamp card"))
		return
	}
	card := model.StampCard{
		ID:             uuid.New().String(),
		ShopID:         shopID,
		StampHolderID:  holderID,
		Serial:         serial,
		StampsCount:    0,
		StampsRequired: program.StampsRequired,
		Status:         model.StampCardStatusOpen,
	}

	err = h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&holder).Error; err != nil {
			return err
		}
		return tx.Create(&card).Error
	})
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to enroll stamp card"))
		return
	}

	resp := enrollResponse{
		CardID:          card.ID,
		Serial:          card.Serial,
		StampsCount:     card.StampsCount,
		StampsRequired:  card.StampsRequired,
		HolderID:        holder.ID,
		AuthToken:       holder.AuthenticationToken,
		IssuanceEnabled: h.walletCfg.IssuanceEnabled(),
	}
	if h.walletCfg.IssuanceEnabled() {
		resp.ApplePassURL = "/api/v2/public/shops/" + shopID + "/stamp/pass/" + card.Serial + ".pkpass"
		resp.GoogleSaveURL = "/api/v2/public/shops/" + shopID + "/stamp/google-save/" + card.Serial
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (h *StampHandler) ReEnrollOrGet(w http.ResponseWriter, r *http.Request) {
	// Public enroll always creates a new holder unless holderId+authToken provided.
	shopID := chi.URLParam(r, "shopId")
	var body struct {
		HolderID  string `json:"holderId"`
		AuthToken string `json:"authenticationToken"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	program, err := h.requireActiveProgram(r, shopID)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	if body.HolderID != "" && body.AuthToken != "" {
		var holder model.StampHolder
		err := h.db.WithContext(r.Context()).
			Where("id = ? AND authentication_token = ?", body.HolderID, body.AuthToken).
			First(&holder).Error
		if err == nil {
			var openCard model.StampCard
			err = h.db.WithContext(r.Context()).
				Where("stamp_holder_id = ? AND shop_id = ? AND status = ?", holder.ID, shopID, model.StampCardStatusOpen).
				First(&openCard).Error
			if err == nil {
				writeJSON(w, http.StatusOK, enrollResponse{
					CardID:          openCard.ID,
					Serial:          openCard.Serial,
					StampsCount:     openCard.StampsCount,
					StampsRequired:  openCard.StampsRequired,
					HolderID:        holder.ID,
					AuthToken:       holder.AuthenticationToken,
					IssuanceEnabled: h.walletCfg.IssuanceEnabled(),
				})
				return
			}
			// No open card — create one for existing holder.
			serial, serr := randomHex(24)
			if serr != nil {
				apperror.WriteError(w, apperror.Internal("Failed to create stamp card"))
				return
			}
			card := model.StampCard{
				ID:             uuid.New().String(),
				ShopID:         shopID,
				StampHolderID:  holder.ID,
				Serial:         serial,
				StampsCount:    0,
				StampsRequired: program.StampsRequired,
				Status:         model.StampCardStatusOpen,
			}
			if err := h.db.WithContext(r.Context()).Create(&card).Error; err != nil {
				apperror.WriteError(w, apperror.Internal("Failed to enroll stamp card"))
				return
			}
			writeJSON(w, http.StatusCreated, enrollResponse{
				CardID:          card.ID,
				Serial:          card.Serial,
				StampsCount:     0,
				StampsRequired:  card.StampsRequired,
				HolderID:        holder.ID,
				AuthToken:       holder.AuthenticationToken,
				IssuanceEnabled: h.walletCfg.IssuanceEnabled(),
			})
			return
		}
	}

	// Fall through to fresh enroll (reuse body already consumed — call Enroll logic inline).
	h.enrollFresh(w, r, shopID, program)
}

func (h *StampHandler) enrollFresh(w http.ResponseWriter, r *http.Request, shopID string, program *model.StampProgram) {
	holderID := uuid.New().String()
	authToken, err := randomHex(32)
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to create stamp holder"))
		return
	}
	holder := model.StampHolder{ID: holderID, AuthenticationToken: authToken, UserID: h.optionalUserID(r)}
	serial, err := randomHex(24)
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to create stamp card"))
		return
	}
	card := model.StampCard{
		ID:             uuid.New().String(),
		ShopID:         shopID,
		StampHolderID:  holderID,
		Serial:         serial,
		StampsCount:    0,
		StampsRequired: program.StampsRequired,
		Status:         model.StampCardStatusOpen,
	}
	err = h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&holder).Error; err != nil {
			return err
		}
		return tx.Create(&card).Error
	})
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to enroll stamp card"))
		return
	}
	resp := enrollResponse{
		CardID:          card.ID,
		Serial:          card.Serial,
		StampsCount:     0,
		StampsRequired:  card.StampsRequired,
		HolderID:        holder.ID,
		AuthToken:       holder.AuthenticationToken,
		IssuanceEnabled: h.walletCfg.IssuanceEnabled(),
	}
	if h.walletCfg.IssuanceEnabled() {
		resp.ApplePassURL = "/api/v2/public/shops/" + shopID + "/stamp/pass/" + card.Serial + ".pkpass"
		resp.GoogleSaveURL = "/api/v2/public/shops/" + shopID + "/stamp/google-save/" + card.Serial
	}
	writeJSON(w, http.StatusCreated, resp)
}

type serialRequest struct {
	Serial string `json:"serial"`
}

func (h *StampHandler) Resolve(w http.ResponseWriter, r *http.Request) {
	if !h.requireStaff(w, r) {
		return
	}
	shopID := chi.URLParam(r, "shopId")
	var req serialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Serial == "" {
		apperror.WriteError(w, apperror.BadRequest("serial is required"))
		return
	}
	card, err := h.findOpenCardBySerial(r, shopID, req.Serial)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, card)
}

func (h *StampHandler) Stamp(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireStaffUser(w, r)
	if !ok {
		return
	}
	shopID := chi.URLParam(r, "shopId")
	if _, err := h.requireActiveProgram(r, shopID); err != nil {
		apperror.WriteError(w, err)
		return
	}
	var req serialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Serial == "" {
		apperror.WriteError(w, apperror.BadRequest("serial is required"))
		return
	}
	card, err := h.findOpenCardBySerial(r, shopID, req.Serial)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}
	if card.StampsCount >= card.StampsRequired {
		apperror.WriteError(w, apperror.Conflict("Card is complete and must be redeemed first"))
		return
	}

	card.StampsCount++
	card.UpdatedAt = time.Now().UTC()
	actorID := user.ID
	event := model.StampEvent{
		ID:          uuid.New().String(),
		StampCardID: card.ID,
		ShopID:      shopID,
		EventType:   model.StampEventTypeStamp,
		ActorUserID: &actorID,
	}
	err = h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(card).Error; err != nil {
			return err
		}
		return tx.Create(&event).Error
	})
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to stamp card"))
		return
	}
	if h.passUpdater != nil {
		h.passUpdater.EnqueueUpdate(card.ID)
	}
	writeJSON(w, http.StatusOK, card)
}

func (h *StampHandler) Redeem(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireStaffUser(w, r)
	if !ok {
		return
	}
	shopID := chi.URLParam(r, "shopId")
	program, err := h.requireActiveProgram(r, shopID)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}
	var req serialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Serial == "" {
		apperror.WriteError(w, apperror.BadRequest("serial is required"))
		return
	}
	card, err := h.findOpenCardBySerial(r, shopID, req.Serial)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}
	if card.StampsCount < card.StampsRequired {
		apperror.WriteError(w, apperror.Conflict("Card is incomplete and cannot be redeemed"))
		return
	}

	card.Status = model.StampCardStatusRedeemed
	card.UpdatedAt = time.Now().UTC()
	actorID := user.ID
	event := model.StampEvent{
		ID:          uuid.New().String(),
		StampCardID: card.ID,
		ShopID:      shopID,
		EventType:   model.StampEventTypeRedeem,
		ActorUserID: &actorID,
	}
	serial, serr := randomHex(24)
	if serr != nil {
		apperror.WriteError(w, apperror.Internal("Failed to open next card"))
		return
	}
	next := model.StampCard{
		ID:             uuid.New().String(),
		ShopID:         shopID,
		StampHolderID:  card.StampHolderID,
		Serial:         serial,
		StampsCount:    0,
		StampsRequired: program.StampsRequired,
		Status:         model.StampCardStatusOpen,
	}
	err = h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(card).Error; err != nil {
			return err
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}
		return tx.Create(&next).Error
	})
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to redeem card"))
		return
	}
	if h.passUpdater != nil {
		h.passUpdater.EnqueueUpdate(next.ID)
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"redeemedCard": card,
		"newCard":      next,
	})
}

func (h *StampHandler) ListActivity(w http.ResponseWriter, r *http.Request) {
	if !h.requireStaff(w, r) {
		return
	}
	shopID := chi.URLParam(r, "shopId")
	var events []model.StampEvent
	if err := h.db.WithContext(r.Context()).
		Where("shop_id = ?", shopID).
		Order("created_at DESC").
		Limit(100).
		Find(&events).Error; err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to list stamp activity"))
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (h *StampHandler) ListCards(w http.ResponseWriter, r *http.Request) {
	if !h.requireStaff(w, r) {
		return
	}
	shopID := chi.URLParam(r, "shopId")
	var cards []model.StampCard
	if err := h.db.WithContext(r.Context()).
		Where("shop_id = ? AND status = ?", shopID, model.StampCardStatusOpen).
		Order("updated_at DESC").
		Limit(100).
		Find(&cards).Error; err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to list stamp cards"))
		return
	}
	writeJSON(w, http.StatusOK, cards)
}

func (h *StampHandler) PublicProgramStatus(w http.ResponseWriter, r *http.Request) {
	shopID := chi.URLParam(r, "shopId")
	var program model.StampProgram
	err := h.db.WithContext(r.Context()).Where("shop_id = ?", shopID).First(&program).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"available": false,
			"message":   "Stamp program unavailable",
		})
		return
	}
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to load stamp program"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"available":       program.Active,
		"stampsRequired":  program.StampsRequired,
		"active":          program.Active,
		"enrollUrl":       "/enroll/stamp/" + shopID,
		"issuanceEnabled": h.walletCfg.IssuanceEnabled(),
	})
}

func (h *StampHandler) requireActiveProgram(r *http.Request, shopID string) (*model.StampProgram, error) {
	var program model.StampProgram
	err := h.db.WithContext(r.Context()).Where("shop_id = ?", shopID).First(&program).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.NotFound("Stamp program not found")
	}
	if err != nil {
		return nil, apperror.Internal("Failed to load stamp program")
	}
	if !program.Active {
		return nil, apperror.Conflict("Stamp program is inactive")
	}
	return &program, nil
}

func (h *StampHandler) findOpenCardBySerial(r *http.Request, shopID, serial string) (*model.StampCard, error) {
	var card model.StampCard
	err := h.db.WithContext(r.Context()).
		Where("shop_id = ? AND serial = ? AND status = ?", shopID, serial, model.StampCardStatusOpen).
		First(&card).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.NotFound("Stamp card not found")
	}
	if err != nil {
		return nil, apperror.Internal("Failed to load stamp card")
	}
	return &card, nil
}

func (h *StampHandler) requireStaff(w http.ResponseWriter, r *http.Request) bool {
	_, ok := h.requireStaffUser(w, r)
	return ok
}

func (h *StampHandler) requireStaffUser(w http.ResponseWriter, r *http.Request) (*auth.User, bool) {
	user, err := h.currentUserSvc.RequireCurrentUser(r.Context())
	if err != nil {
		apperror.WriteError(w, err)
		return nil, false
	}
	shopID := chi.URLParam(r, "shopId")
	if err := h.authorizer.RequireShopOwnerOrEmployeeOrAdmin(r.Context(), shopID); err != nil {
		apperror.WriteError(w, err)
		return nil, false
	}
	userID, err := uuid.Parse(user.ID)
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Invalid user id"))
		return nil, false
	}
	shopUUID, err := uuid.Parse(shopID)
	if err != nil {
		apperror.WriteError(w, apperror.BadRequest("Invalid shop id"))
		return nil, false
	}
	isAdmin := h.authorizer.IsAdmin(r.Context())
	if !subscription.RequireFeature(w, r, h.entitlements, userID, shopUUID, isAdmin, subscription.FeatureStampLoyalty) {
		return nil, false
	}
	return user, true
}

func (h *StampHandler) optionalUserID(r *http.Request) *string {
	user := h.currentUserSvc.GetCurrentUser(r.Context())
	if user == nil {
		return nil
	}
	id := user.ID
	return &id
}

func (h *StampHandler) LinkHolder(w http.ResponseWriter, r *http.Request) {
	user, err := h.currentUserSvc.RequireCurrentUser(r.Context())
	if err != nil {
		apperror.WriteError(w, err)
		return
	}
	var req struct {
		HolderID  string `json:"holderId"`
		AuthToken string `json:"authenticationToken"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.HolderID == "" || req.AuthToken == "" {
		apperror.WriteError(w, apperror.BadRequest("holderId and authenticationToken are required"))
		return
	}
	var holder model.StampHolder
	err = h.db.WithContext(r.Context()).
		Where("id = ? AND authentication_token = ?", req.HolderID, req.AuthToken).
		First(&holder).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		apperror.WriteError(w, apperror.NotFound("Stamp card not found"))
		return
	}
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to load stamp card"))
		return
	}
	if holder.UserID != nil && *holder.UserID != user.ID {
		apperror.WriteError(w, apperror.Conflict("Stamp card is linked to another account"))
		return
	}
	if holder.UserID == nil {
		if err := h.db.WithContext(r.Context()).Model(&holder).Update("user_id", user.ID).Error; err != nil {
			apperror.WriteError(w, apperror.Internal("Failed to link stamp card"))
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"holderId": holder.ID,
		"userId":   user.ID,
		"linked":   true,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func randomHex(nBytes int) (string, error) {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
