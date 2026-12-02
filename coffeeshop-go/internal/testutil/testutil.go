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
	)

	db.Exec("CREATE TABLE IF NOT EXISTS users (id TEXT PRIMARY KEY, name TEXT, username TEXT, email TEXT, password TEXT, user_type TEXT, keycloak_subject TEXT)")
	db.Exec(`CREATE TABLE IF NOT EXISTS user_role (
		user_id TEXT NOT NULL,
		role_id TEXT NOT NULL,
		PRIMARY KEY (user_id, role_id)
	)`)

	return db
}
