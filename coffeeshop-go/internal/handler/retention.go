package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mastilovic/coffeeshop-go/internal/apperror"
	"github.com/mastilovic/coffeeshop-go/internal/auth"
	"github.com/mastilovic/coffeeshop-go/internal/retention"
	"github.com/mastilovic/coffeeshop-go/internal/subscription"
)

type RetentionHandler struct {
	currentUser  *auth.CurrentUserService
	authorizer   *auth.ShopAuthorizer
	entitlements *subscription.EntitlementService
	service      *retention.Service
}

func NewRetentionHandler(
	currentUser *auth.CurrentUserService,
	authorizer *auth.ShopAuthorizer,
	entitlements *subscription.EntitlementService,
	service *retention.Service,
) *RetentionHandler {
	return &RetentionHandler{
		currentUser:  currentUser,
		authorizer:   authorizer,
		entitlements: entitlements,
		service:      service,
	}
}

func (h *RetentionHandler) RunBirthdayJob(w http.ResponseWriter, r *http.Request) {
	if _, err := h.currentUser.RequireCurrentUser(r.Context()); err != nil {
		apperror.WriteError(w, err)
		return
	}
	if err := h.authorizer.RequireAdmin(r.Context()); err != nil {
		apperror.WriteError(w, err)
		return
	}
	if err := h.service.RunBirthdayJob(r.Context()); err != nil {
		apperror.WriteError(w, apperror.Internal("Birthday job failed"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type campaignRequest struct {
	Message   string  `json:"message"`
	PerkTitle string  `json:"perkTitle"`
	ExpiresAt *string `json:"expiresAt"`
}

func (h *RetentionHandler) SendCampaign(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireStampStaff(w, r)
	if !ok {
		return
	}
	var req campaignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.WriteError(w, apperror.BadRequest("Invalid request body"))
		return
	}
	if req.Message == "" {
		apperror.WriteError(w, apperror.Validation("message is required"))
		return
	}
	var expires *time.Time
	if req.ExpiresAt != nil && *req.ExpiresAt != "" {
		parsed, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			apperror.WriteError(w, apperror.Validation("expiresAt must be RFC3339"))
			return
		}
		expires = &parsed
	}
	if req.PerkTitle != "" && (expires == nil || !expires.After(time.Now())) {
		apperror.WriteError(w, apperror.Validation("a perk requires an expiresAt in the future"))
		return
	}
	result, err := h.service.SendCampaign(r.Context(), retention.CampaignInput{
		ShopID:    chi.URLParam(r, "shopId"),
		ActorID:   user.ID,
		Message:   req.Message,
		PerkTitle: req.PerkTitle,
		ExpiresAt: expires,
	})
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to send campaign"))
		return
	}
	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"campaignId":    result.CampaignID,
		"notifiedUsers": result.NotifiedUsers,
		"offersCreated": result.OffersCreated,
	})
}

func (h *RetentionHandler) Redeem(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireStampStaff(w, r)
	if !ok {
		return
	}
	offer, err := h.service.Redeem(
		r.Context(),
		chi.URLParam(r, "shopId"),
		chi.URLParam(r, "offerId"),
		user.ID,
		time.Now().UTC(),
	)
	if err != nil {
		if retention.IsNotFound(err) {
			apperror.WriteError(w, apperror.NotFound("Offer not found"))
			return
		}
		if retention.IsWrongShop(err) {
			apperror.WriteError(w, apperror.Forbidden("Offer belongs to another shop"))
			return
		}
		if retention.IsExpired(err) {
			apperror.WriteError(w, apperror.Conflict("Offer is expired"))
			return
		}
		apperror.WriteError(w, apperror.Internal("Failed to redeem offer"))
		return
	}
	writeJSON(w, http.StatusOK, offer)
}

func (h *RetentionHandler) ListMine(w http.ResponseWriter, r *http.Request) {
	user, err := h.currentUser.RequireCurrentUser(r.Context())
	if err != nil {
		apperror.WriteError(w, err)
		return
	}
	offers, err := h.service.ListForUser(r.Context(), user.ID)
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to load offers"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"offers": offers})
}

func (h *RetentionHandler) requireStampStaff(w http.ResponseWriter, r *http.Request) (*auth.User, bool) {
	user, err := h.currentUser.RequireCurrentUser(r.Context())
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
	if !subscription.RequireFeature(w, r, h.entitlements, userID, shopUUID, h.authorizer.IsAdmin(r.Context()), subscription.FeatureStampLoyalty) {
		return nil, false
	}
	return user, true
}
