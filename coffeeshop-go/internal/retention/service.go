package retention

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/mastilovic/coffeeshop-go/internal/model"
	"github.com/mastilovic/coffeeshop-go/internal/notification"
	"gorm.io/gorm"
)

const (
	BirthdayOfferCopy = "Happy birthday — first drink on us"
	DefaultTimezone   = "Europe/Belgrade"
	QuietWindowDays   = 28
	QuietMinEvents    = 20
)

type Service struct {
	db            *gorm.DB
	notifications *notification.Service
	now           func() time.Time
}

func NewService(db *gorm.DB, notifications *notification.Service) *Service {
	return &Service{
		db:            db,
		notifications: notifications,
		now:           time.Now,
	}
}

type linkedRegular struct {
	UserID string
	ShopID string
}

// RunBirthdayJob creates at most one open birthday offer and notification
// per linked regular per shop per calendar year. Today is evaluated in Europe/Belgrade.
func (s *Service) RunBirthdayJob(ctx context.Context) error {
	loc, err := time.LoadLocation(DefaultTimezone)
	if err != nil {
		loc = time.UTC
	}
	now := s.now().In(loc)
	var users []struct {
		ID string `gorm:"column:id"`
	}
	if err := s.db.WithContext(ctx).
		Table("users").
		Select("id").
		Where("birthday_month = ? AND birthday_day = ?", int(now.Month()), now.Day()).
		Find(&users).Error; err != nil {
		return err
	}

	year := now.Year()
	expires := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, loc).UTC()

	for _, user := range users {
		regulars, err := s.linkedShops(ctx, user.ID)
		if err != nil {
			return err
		}
		for _, regular := range regulars {
			if err := s.createBirthdayOffer(ctx, regular, year, expires); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) linkedShops(ctx context.Context, userID string) ([]linkedRegular, error) {
	var rows []linkedRegular
	err := s.db.WithContext(ctx).Raw(`
		SELECT DISTINCT sh.user_id AS user_id, sc.shop_id AS shop_id
		FROM stamp_holder AS sh
		JOIN stamp_card AS sc ON sc.stamp_holder_id = sh.id
		JOIN stamp_program AS sp ON sp.shop_id = sc.shop_id AND sp.active = ?
		WHERE sh.user_id = ?`, true, userID).Scan(&rows).Error
	return rows, err
}

func (s *Service) createBirthdayOffer(ctx context.Context, regular linkedRegular, year int, expires time.Time) error {
	var existing int64
	if err := s.db.WithContext(ctx).
		Model(&model.RetentionOffer{}).
		Where("user_id = ? AND shop_id = ? AND offer_type = ? AND birthday_year = ?",
			regular.UserID, regular.ShopID, model.RetentionOfferBirthday, year).
		Count(&existing).Error; err != nil {
		return err
	}
	if existing > 0 {
		return nil
	}

	offer := model.RetentionOffer{
		ID:           uuid.New().String(),
		ShopID:       regular.ShopID,
		UserID:       regular.UserID,
		OfferType:    model.RetentionOfferBirthday,
		Status:       model.RetentionOfferOpen,
		Title:        BirthdayOfferCopy,
		Body:         BirthdayOfferCopy,
		ExpiresAt:    &expires,
		BirthdayYear: &year,
		CreatedAt:    s.now().UTC(),
	}
	var note model.UserNotification
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&offer).Error; err != nil {
			if isUniqueViolation(err) {
				return nil
			}
			return err
		}
		created, err := s.notifications.Insert(ctx, tx, notification.CreateInput{
			UserID:   regular.UserID,
			Type:     "BIRTHDAY",
			Title:    BirthdayOfferCopy,
			Body:     BirthdayOfferCopy,
			DeepLink: "/retention/offers/" + offer.ID,
		})
		if err != nil {
			return err
		}
		note = created
		return nil
	})
	if err != nil {
		return err
	}
	if note.ID != "" {
		s.notifications.Deliver(ctx, regular.UserID, note)
	}
	return nil
}

type CampaignInput struct {
	ShopID    string
	ActorID   string
	Message   string
	PerkTitle string
	ExpiresAt *time.Time
}

type CampaignResult struct {
	CampaignID    string
	NotifiedUsers int
	OffersCreated int
}

func (s *Service) SendCampaign(ctx context.Context, in CampaignInput) (CampaignResult, error) {
	campaign := model.RetentionCampaign{
		ID:        uuid.New().String(),
		ShopID:    in.ShopID,
		Message:   in.Message,
		PerkTitle: in.PerkTitle,
		ExpiresAt: in.ExpiresAt,
		CreatedBy: &in.ActorID,
		CreatedAt: s.now().UTC(),
	}
	userIDs, err := s.linkedUserIDs(ctx, in.ShopID)
	if err != nil {
		return CampaignResult{}, err
	}

	notes := make([]model.UserNotification, 0, len(userIDs))
	offersCreated := 0
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&campaign).Error; err != nil {
			return err
		}
		for _, userID := range userIDs {
			deepLink := "/notifications"
			if in.PerkTitle != "" {
				offer := model.RetentionOffer{
					ID:         uuid.New().String(),
					ShopID:     in.ShopID,
					UserID:     userID,
					OfferType:  model.RetentionOfferCampaign,
					Status:     model.RetentionOfferOpen,
					CampaignID: &campaign.ID,
					Title:      in.PerkTitle,
					Body:       in.Message,
					ExpiresAt:  in.ExpiresAt,
					CreatedAt:  s.now().UTC(),
				}
				if err := tx.Create(&offer).Error; err != nil {
					return err
				}
				offersCreated++
				deepLink = "/retention/offers/" + offer.ID
			}
			note, err := s.notifications.Insert(ctx, tx, notification.CreateInput{
				UserID:   userID,
				Type:     "CAMPAIGN",
				Title:    in.Message,
				Body:     in.Message,
				DeepLink: deepLink,
			})
			if err != nil {
				return err
			}
			notes = append(notes, note)
		}
		return nil
	})
	if err != nil {
		return CampaignResult{}, err
	}
	for _, note := range notes {
		s.notifications.Deliver(ctx, note.UserID, note)
	}
	return CampaignResult{
		CampaignID:    campaign.ID,
		NotifiedUsers: len(userIDs),
		OffersCreated: offersCreated,
	}, nil
}

func (s *Service) linkedUserIDs(ctx context.Context, shopID string) ([]string, error) {
	var rows []struct {
		UserID string `gorm:"column:user_id"`
	}
	err := s.db.WithContext(ctx).Raw(`
		SELECT DISTINCT sh.user_id AS user_id
		FROM stamp_holder AS sh
		JOIN stamp_card AS sc ON sc.stamp_holder_id = sh.id
		WHERE sc.shop_id = ? AND sh.user_id IS NOT NULL`, shopID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.UserID != "" {
			ids = append(ids, row.UserID)
		}
	}
	return ids, nil
}

func (s *Service) Redeem(ctx context.Context, shopID, offerID, actorID string, now time.Time) (*model.RetentionOffer, error) {
	var offer model.RetentionOffer
	err := s.db.WithContext(ctx).Where("id = ?", offerID).First(&offer).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errNotFound
	}
	if err != nil {
		return nil, err
	}
	if offer.ShopID != shopID {
		return nil, errWrongShop
	}
	if offer.Status == model.RetentionOfferRedeemed {
		return &offer, nil
	}
	if offer.Status == model.RetentionOfferExpired || (offer.ExpiresAt != nil && !offer.ExpiresAt.After(now)) {
		return nil, errExpired
	}
	if offer.Status != model.RetentionOfferOpen {
		return nil, errExpired
	}
	redeemedAt := now.UTC()
	err = s.db.WithContext(ctx).Model(&offer).Updates(map[string]interface{}{
		"status":      model.RetentionOfferRedeemed,
		"redeemed_at": redeemedAt,
		"redeemed_by": actorID,
	}).Error
	if err != nil {
		return nil, err
	}
	offer.Status = model.RetentionOfferRedeemed
	offer.RedeemedAt = &redeemedAt
	offer.RedeemedBy = &actorID
	return &offer, nil
}

func (s *Service) ListForUser(ctx context.Context, userID string) ([]model.RetentionOffer, error) {
	var offers []model.RetentionOffer
	err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&offers).Error
	if offers == nil {
		offers = []model.RetentionOffer{}
	}
	return offers, err
}

var (
	errNotFound  = errors.New("offer not found")
	errWrongShop = errors.New("offer belongs to another shop")
	errExpired   = errors.New("offer is expired")
)

func IsNotFound(err error) bool {
	return errors.Is(err, errNotFound) || errors.Is(err, gorm.ErrRecordNotFound)
}
func IsWrongShop(err error) bool { return errors.Is(err, errWrongShop) }
func IsExpired(err error) bool   { return errors.Is(err, errExpired) }

func (s *Service) StartScheduler(ctx context.Context) {
	go func() {
		run := func() {
			if err := s.RunBirthdayJob(ctx); err != nil {
				slog.Warn("birthday job failed", "error", err)
			}
		}
		run()
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				run()
			}
		}
	}()
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return containsAny(msg, "UNIQUE constraint failed", "duplicate key", "unique constraint")
}

func containsAny(s string, parts ...string) bool {
	for _, p := range parts {
		if len(p) > 0 && len(s) >= len(p) && containsFold(s, p) {
			return true
		}
	}
	return false
}

func containsFold(s, part string) bool {
	return len(s) >= len(part) && (s == part || len(part) == 0 || (len(s) > 0 && indexFold(s, part) >= 0))
}

func indexFold(s, part string) int {
	for i := 0; i+len(part) <= len(s); i++ {
		if equalFoldASCII(s[i:i+len(part)], part) {
			return i
		}
	}
	return -1
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
