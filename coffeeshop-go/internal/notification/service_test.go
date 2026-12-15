package notification

import (
	"context"
	"testing"

	"github.com/mastilovic/coffeeshop-go/internal/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&model.UserNotification{}, &model.UserPushDevice{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func TestCreate_PushAttemptWhenDeviceRegistered(t *testing.T) {
	db := testDB(t)
	sender := &RecordingSender{}
	svc := NewService(db, sender)
	ctx := context.Background()

	if err := svc.RegisterDevice(ctx, "user-1", "phone", "token-a", "ios"); err != nil {
		t.Fatalf("register device: %v", err)
	}
	note, err := svc.Create(ctx, CreateInput{
		UserID: "user-1", Type: "CAMPAIGN", Title: "Pasta night", Body: "Tonight only", DeepLink: "/notifications/1",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var stored model.UserNotification
	if err := db.First(&stored, "id = ?", note.ID).Error; err != nil {
		t.Fatalf("inbox row missing: %v", err)
	}
	if sender.CallCount() != 1 {
		t.Fatalf("expected 1 push attempt, got %d", sender.CallCount())
	}
	if len(sender.Calls[0].Tokens) != 1 || sender.Calls[0].Tokens[0] != "token-a" {
		t.Fatalf("push tokens = %#v", sender.Calls[0].Tokens)
	}
}

func TestCreate_NoDevicesLeavesInbox(t *testing.T) {
	db := testDB(t)
	sender := &RecordingSender{}
	svc := NewService(db, sender)
	note, err := svc.Create(context.Background(), CreateInput{
		UserID: "user-1", Type: "BIRTHDAY", Title: "Happy birthday — first drink on us", Body: "Happy birthday — first drink on us",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var count int64
	db.Model(&model.UserNotification{}).Where("id = ?", note.ID).Count(&count)
	if count != 1 {
		t.Fatalf("expected inbox row, got %d", count)
	}
	if sender.CallCount() != 0 {
		t.Fatalf("expected no push attempt, got %d", sender.CallCount())
	}
}

func TestCreate_MissingCredentialsLeavesInbox(t *testing.T) {
	db := testDB(t)
	svc := NewService(db, NewPushSender("", ""))
	ctx := context.Background()
	if err := svc.RegisterDevice(ctx, "user-1", "phone", "token-a", "android"); err != nil {
		t.Fatalf("register device: %v", err)
	}
	note, err := svc.Create(ctx, CreateInput{
		UserID: "user-1", Type: "CAMPAIGN", Title: "Hi", Body: "Hi",
	})
	if err != nil {
		t.Fatalf("create with missing credentials: %v", err)
	}
	var count int64
	db.Model(&model.UserNotification{}).Where("id = ?", note.ID).Count(&count)
	if count != 1 {
		t.Fatalf("expected inbox row to remain, got %d", count)
	}
}
