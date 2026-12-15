package notification

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/mastilovic/coffeeshop-go/internal/model"
	"gorm.io/gorm"
)

// Service persists inbox notifications and best-effort OS push.
// Delivery is inbox plus optional push only — never SMS or email.
type Service struct {
	db   *gorm.DB
	push PushSender
}

func NewService(db *gorm.DB, push PushSender) *Service {
	if push == nil {
		push = NewPushSender("", "")
	}
	return &Service{db: db, push: push}
}

type CreateInput struct {
	UserID   string
	Type     string
	Title    string
	Body     string
	DeepLink string
}

func (s *Service) Create(ctx context.Context, in CreateInput) (model.UserNotification, error) {
	n, err := s.Insert(ctx, s.db, in)
	if err != nil {
		return model.UserNotification{}, err
	}
	s.Deliver(ctx, in.UserID, n)
	return n, nil
}

// Insert writes the inbox row on the given db handle (which may be a transaction).
func (s *Service) Insert(ctx context.Context, db *gorm.DB, in CreateInput) (model.UserNotification, error) {
	if db == nil {
		db = s.db
	}
	n := model.UserNotification{
		ID:        uuid.New().String(),
		UserID:    in.UserID,
		Type:      in.Type,
		Title:     in.Title,
		Body:      in.Body,
		DeepLink:  in.DeepLink,
		CreatedAt: time.Now().UTC(),
	}
	if err := db.WithContext(ctx).Create(&n).Error; err != nil {
		return model.UserNotification{}, err
	}
	return n, nil
}

// Deliver attempts OS push. Errors are logged and do not affect the inbox row.
func (s *Service) Deliver(ctx context.Context, userID string, n model.UserNotification) {
	var tokens []string
	if err := s.db.WithContext(ctx).
		Model(&model.UserPushDevice{}).
		Where("user_id = ?", userID).
		Pluck("token", &tokens).Error; err != nil {
		slog.Warn("push device lookup failed", "error", err, "userId", userID)
		return
	}
	if len(tokens) == 0 {
		return
	}
	if err := s.push.Send(ctx, tokens, n.Title, n.Body, n.DeepLink); err != nil {
		slog.Warn("push delivery failed", "error", err, "userId", userID, "notificationId", n.ID)
	}
}

func (s *Service) List(ctx context.Context, userID string) ([]model.UserNotification, int64, error) {
	var rows []model.UserNotification
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	if rows == nil {
		rows = []model.UserNotification{}
	}
	unread, err := s.UnreadCount(ctx, userID)
	return rows, unread, err
}

func (s *Service) UnreadCount(ctx context.Context, userID string) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).
		Model(&model.UserNotification{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Count(&n).Error
	return n, err
}

func (s *Service) MarkRead(ctx context.Context, userID, notificationID string) error {
	now := time.Now().UTC()
	res := s.db.WithContext(ctx).
		Model(&model.UserNotification{}).
		Where("id = ? AND user_id = ?", notificationID, userID).
		Update("read_at", now)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	now := time.Now().UTC()
	return s.db.WithContext(ctx).
		Model(&model.UserNotification{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Update("read_at", now).Error
}

func (s *Service) RegisterDevice(ctx context.Context, userID, deviceID, token, platform string) error {
	var existing model.UserPushDevice
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND device_id = ?", userID, deviceID).
		First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		device := model.UserPushDevice{
			ID:        uuid.New().String(),
			UserID:    userID,
			DeviceID:  deviceID,
			Token:     token,
			Platform:  platform,
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}
		return s.db.WithContext(ctx).Create(&device).Error
	}
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&existing).Updates(map[string]interface{}{
		"token":      token,
		"platform":   platform,
		"updated_at": time.Now().UTC(),
	}).Error
}

func (s *Service) UnregisterDevice(ctx context.Context, userID, deviceID string) error {
	res := s.db.WithContext(ctx).
		Where("user_id = ? AND device_id = ?", userID, deviceID).
		Delete(&model.UserPushDevice{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
