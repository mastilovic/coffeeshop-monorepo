package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mastilovic/coffeeshop-go/internal/apperror"
	"github.com/mastilovic/coffeeshop-go/internal/model"
	"github.com/mastilovic/coffeeshop-go/internal/wallet"
	"gorm.io/gorm"
)

func (h *StampHandler) DownloadApplePass(w http.ResponseWriter, r *http.Request) {
	if !h.walletCfg.IssuanceEnabled() {
		apperror.WriteError(w, apperror.Conflict("Wallet issuance is disabled"))
		return
	}
	shopID := chi.URLParam(r, "shopId")
	serial := strings.TrimSuffix(chi.URLParam(r, "serial"), ".pkpass")
	card, shopName, authToken, err := h.loadPassContext(r, shopID, serial)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}
	bundle, contentType, err := wallet.BuildPassBundle(h.walletCfg, wallet.StampPassInput{
		ShopName:       shopName,
		Serial:         card.Serial,
		StampsCount:    card.StampsCount,
		StampsRequired: card.StampsRequired,
		AuthToken:      authToken,
		WebServiceURL:  publicWalletWebServiceBase(r),
	})
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to build wallet pass"))
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	w.Write(bundle)
}

func (h *StampHandler) GoogleSave(w http.ResponseWriter, r *http.Request) {
	if !h.walletCfg.GoogleEnabled() {
		apperror.WriteError(w, apperror.Conflict("Google Wallet issuance is disabled"))
		return
	}
	shopID := chi.URLParam(r, "shopId")
	serial := chi.URLParam(r, "serial")
	card, shopName, _, err := h.loadPassContext(r, shopID, serial)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}
	obj := wallet.BuildGooglePassObject(wallet.StampPassInput{
		ShopName:       shopName,
		Serial:         card.Serial,
		StampsCount:    card.StampsCount,
		StampsRequired: card.StampsRequired,
		GoogleIssuerID: h.walletCfg.GoogleIssuerID,
	})
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"saveUrl": "https://pay.google.com/gp/v/save/#test",
		"object":  obj,
	})
}

func (h *StampHandler) AppleRegisterDevice(w http.ResponseWriter, r *http.Request) {
	serial := chi.URLParam(r, "serialNumber")
	deviceLibraryID := chi.URLParam(r, "deviceLibraryIdentifier")
	if err := h.authorizeApplePass(r, serial); err != nil {
		apperror.WriteError(w, err)
		return
	}
	var body struct {
		PushToken string `json:"pushToken"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.PushToken == "" {
		apperror.WriteError(w, apperror.BadRequest("pushToken is required"))
		return
	}
	var existing model.StampPassDevice
	err := h.db.WithContext(r.Context()).
		Where("device_library_id = ? AND serial = ?", deviceLibraryID, serial).
		First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		device := model.StampPassDevice{
			ID:              uuid.New().String(),
			DeviceLibraryID: deviceLibraryID,
			PushToken:       body.PushToken,
			Serial:          serial,
		}
		if err := h.db.WithContext(r.Context()).Create(&device).Error; err != nil {
			apperror.WriteError(w, apperror.Internal("Failed to register device"))
			return
		}
		w.WriteHeader(http.StatusCreated)
		return
	}
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to register device"))
		return
	}
	existing.PushToken = body.PushToken
	if err := h.db.WithContext(r.Context()).Save(&existing).Error; err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to register device"))
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *StampHandler) AppleUnregisterDevice(w http.ResponseWriter, r *http.Request) {
	serial := chi.URLParam(r, "serialNumber")
	deviceLibraryID := chi.URLParam(r, "deviceLibraryIdentifier")
	if err := h.authorizeApplePass(r, serial); err != nil {
		apperror.WriteError(w, err)
		return
	}
	h.db.WithContext(r.Context()).
		Where("device_library_id = ? AND serial = ?", deviceLibraryID, serial).
		Delete(&model.StampPassDevice{})
	w.WriteHeader(http.StatusOK)
}

func (h *StampHandler) AppleGetUpdatedSerials(w http.ResponseWriter, r *http.Request) {
	deviceLibraryID := chi.URLParam(r, "deviceLibraryIdentifier")
	var devices []model.StampPassDevice
	if err := h.db.WithContext(r.Context()).Where("device_library_id = ?", deviceLibraryID).Find(&devices).Error; err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to list passes"))
		return
	}
	serials := make([]string, 0, len(devices))
	for _, d := range devices {
		serials = append(serials, d.Serial)
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"serialNumbers": serials,
		"lastUpdated":   time.Now().UTC().Format(time.RFC3339),
	})
}

func (h *StampHandler) AppleGetLatestPass(w http.ResponseWriter, r *http.Request) {
	serial := chi.URLParam(r, "serialNumber")
	if err := h.authorizeApplePass(r, serial); err != nil {
		apperror.WriteError(w, err)
		return
	}
	var card model.StampCard
	if err := h.db.WithContext(r.Context()).Where("serial = ?", serial).Order("updated_at DESC").First(&card).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apperror.WriteError(w, apperror.NotFound("Stamp card not found"))
			return
		}
		apperror.WriteError(w, apperror.Internal("Failed to load stamp card"))
		return
	}
	var shop model.Shop
	_ = h.db.WithContext(r.Context()).First(&shop, "id = ?", card.ShopID)
	var holder model.StampHolder
	_ = h.db.WithContext(r.Context()).First(&holder, "id = ?", card.StampHolderID)
	bundle, contentType, err := wallet.BuildPassBundle(h.walletCfg, wallet.StampPassInput{
		ShopName:       shop.Name,
		Serial:         card.Serial,
		StampsCount:    card.StampsCount,
		StampsRequired: card.StampsRequired,
		AuthToken:      holder.AuthenticationToken,
		WebServiceURL:  publicWalletWebServiceBase(r),
	})
	if err != nil {
		apperror.WriteError(w, apperror.Conflict("Wallet issuance is disabled"))
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	w.Write(bundle)
}

func (h *StampHandler) authorizeApplePass(r *http.Request, serial string) error {
	auth := r.Header.Get("Authorization")
	const prefix = "ApplePass "
	if !strings.HasPrefix(auth, prefix) {
		return apperror.Unauthorized("ApplePass authentication required")
	}
	token := strings.TrimPrefix(auth, prefix)
	var card model.StampCard
	if err := h.db.WithContext(r.Context()).Where("serial = ?", serial).First(&card).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperror.NotFound("Stamp card not found")
		}
		return apperror.Internal("Failed to load stamp card")
	}
	var holder model.StampHolder
	if err := h.db.WithContext(r.Context()).First(&holder, "id = ?", card.StampHolderID).Error; err != nil {
		return apperror.Unauthorized("Invalid pass credentials")
	}
	if holder.AuthenticationToken != token {
		return apperror.Unauthorized("Invalid pass credentials")
	}
	return nil
}

func (h *StampHandler) loadPassContext(r *http.Request, shopID, serial string) (*model.StampCard, string, string, error) {
	var card model.StampCard
	err := h.db.WithContext(r.Context()).
		Where("shop_id = ? AND serial = ?", shopID, serial).
		Order("updated_at DESC").
		First(&card).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, "", "", apperror.NotFound("Stamp card not found")
	}
	if err != nil {
		return nil, "", "", apperror.Internal("Failed to load stamp card")
	}
	var shop model.Shop
	if err := h.db.WithContext(r.Context()).First(&shop, "id = ?", shopID).Error; err != nil {
		return nil, "", "", apperror.Internal("Failed to load shop")
	}
	var holder model.StampHolder
	if err := h.db.WithContext(r.Context()).First(&holder, "id = ?", card.StampHolderID).Error; err != nil {
		return nil, "", "", apperror.Internal("Failed to load stamp holder")
	}
	return &card, shop.Name, holder.AuthenticationToken, nil
}

func publicWalletWebServiceBase(r *http.Request) string {
	scheme := "https"
	if r.TLS == nil {
		scheme = "http"
	}
	return scheme + "://" + r.Host + "/api/v2/wallet/apple"
}
