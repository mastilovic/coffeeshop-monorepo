package testutil

import (
	"testing"

	"github.com/mastilovic/coffeeshop-go/internal/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func SetupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}

	db.AutoMigrate(
		&model.Role{},
		&model.Contact{},
		&model.Table{},
		&model.LoyaltyPlan{},
		&model.Menu{},
		&model.MenuItem{},
		&model.Shop{},
		&model.UserShop{},
		&model.Event{},
		&model.Review{},
		&model.ReviewComment{},
		&model.CommunityPost{},
		&model.Reservation{},
		&model.ReservationRequest{},
		&model.PlanTierCatalog{},
		&model.FeatureCatalog{},
		&model.PlanTierFeature{},
		&model.OwnerSubscription{},
		&model.OwnerSubscriptionFeature{},
		&model.ShopSubscription{},
		&model.ShopUsage{},
		&model.StampProgram{},
		&model.StampHolder{},
		&model.StampCard{},
		&model.StampEvent{},
		&model.StampPassDevice{},
		&model.UserNotification{},
		&model.UserPushDevice{},
		&model.RetentionCampaign{},
		&model.RetentionOffer{},
	)

	db.Exec("CREATE TABLE IF NOT EXISTS users (id TEXT PRIMARY KEY, name TEXT, username TEXT, email TEXT, password TEXT, user_type TEXT, keycloak_subject TEXT, birthday_month INTEGER, birthday_day INTEGER, birthday_year INTEGER, birthday_changed_at DATETIME)")
	db.Exec(`CREATE TABLE IF NOT EXISTS user_role (
		user_id TEXT NOT NULL,
		role_id TEXT NOT NULL,
		PRIMARY KEY (user_id, role_id)
	)`)

	db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS user_push_device_user_device_idx ON user_push_device (user_id, device_id)`)
	db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS retention_offer_birthday_uidx ON retention_offer (user_id, shop_id, birthday_year) WHERE offer_type = 'BIRTHDAY' AND birthday_year IS NOT NULL`)

	return db
}
