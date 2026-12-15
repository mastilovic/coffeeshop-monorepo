package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/mastilovic/coffeeshop-go/internal/apperror"
	"github.com/mastilovic/coffeeshop-go/internal/auth"
	"github.com/mastilovic/coffeeshop-go/internal/model"
	"github.com/mastilovic/coffeeshop-go/internal/notification"
	"gorm.io/gorm"
)

type NotificationHandler struct {
	currentUser *auth.CurrentUserService
	service     *notification.Service
}

func NewNotificationHandler(currentUser *auth.CurrentUserService, service *notification.Service) *NotificationHandler {
	return &NotificationHandler{currentUser: currentUser, service: service}
}

type notificationItem struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	DeepLink  string `json:"deepLink"`
	Read      bool   `json:"read"`
	CreatedAt string `json:"createdAt"`
}

func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	user, err := h.currentUser.RequireCurrentUser(r.Context())
	if err != nil {
		apperror.WriteError(w, err)
		return
	}
	rows, unread, err := h.service.List(r.Context(), user.ID)
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to load notifications"))
		return
	}
	items := make([]notificationItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toNotificationItem(row))
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"notifications": items,
		"unreadCount":   unread,
	})
}

func (h *NotificationHandler) UnreadCount(w http.ResponseWriter, r *http.Request) {
	user, err := h.currentUser.RequireCurrentUser(r.Context())
	if err != nil {
		apperror.WriteError(w, err)
		return
	}
	unread, err := h.service.UnreadCount(r.Context(), user.ID)
	if err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to load unread count"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"unreadCount": unread})
}

func (h *NotificationHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	user, err := h.currentUser.RequireCurrentUser(r.Context())
	if err != nil {
		apperror.WriteError(w, err)
		return
	}
	id := chi.URLParam(r, "id")
	if err := h.service.MarkRead(r.Context(), user.ID, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apperror.WriteError(w, apperror.NotFound("Notification not found"))
			return
		}
		apperror.WriteError(w, apperror.Internal("Failed to mark notification read"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *NotificationHandler) MarkAllRead(w http.ResponseWriter, r *http.Request) {
	user, err := h.currentUser.RequireCurrentUser(r.Context())
	if err != nil {
		apperror.WriteError(w, err)
		return
	}
	if err := h.service.MarkAllRead(r.Context(), user.ID); err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to mark notifications read"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type deviceRequest struct {
	DeviceID string `json:"deviceId"`
	Token    string `json:"token"`
	Platform string `json:"platform"`
}

func (h *NotificationHandler) RegisterDevice(w http.ResponseWriter, r *http.Request) {
	user, err := h.currentUser.RequireCurrentUser(r.Context())
	if err != nil {
		apperror.WriteError(w, err)
		return
	}
	var req deviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.WriteError(w, apperror.BadRequest("Invalid request body"))
		return
	}
	if req.DeviceID == "" || req.Token == "" || (req.Platform != "ios" && req.Platform != "android") {
		apperror.WriteError(w, apperror.Validation("deviceId, token, and platform (ios or android) are required"))
		return
	}
	if err := h.service.RegisterDevice(r.Context(), user.ID, req.DeviceID, req.Token, req.Platform); err != nil {
		apperror.WriteError(w, apperror.Internal("Failed to register device"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *NotificationHandler) UnregisterDevice(w http.ResponseWriter, r *http.Request) {
	user, err := h.currentUser.RequireCurrentUser(r.Context())
	if err != nil {
		apperror.WriteError(w, err)
		return
	}
	deviceID := chi.URLParam(r, "deviceId")
	if err := h.service.UnregisterDevice(r.Context(), user.ID, deviceID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apperror.WriteError(w, apperror.NotFound("Device not found"))
			return
		}
		apperror.WriteError(w, apperror.Internal("Failed to unregister device"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toNotificationItem(row model.UserNotification) notificationItem {
	return notificationItem{
		ID:        row.ID,
		Type:      row.Type,
		Title:     row.Title,
		Body:      row.Body,
		DeepLink:  row.DeepLink,
		Read:      row.ReadAt != nil,
		CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339),
	}
}
