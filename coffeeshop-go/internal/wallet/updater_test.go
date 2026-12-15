package wallet_test

import (
	"sync/atomic"
	"testing"

	"github.com/mastilovic/coffeeshop-go/internal/wallet"
)

func TestAsyncUpdater_RecordsAttemptAndSurvivesFailure(t *testing.T) {
	var calls atomic.Int32
	u := wallet.NewAsyncUpdater(func(cardID string) error {
		calls.Add(1)
		return nil
	})

	if err := u.EnqueueUpdateSync("card-ok"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	u.FailNext("card-fail")
	if err := u.EnqueueUpdateSync("card-fail"); err == nil {
		t.Fatal("expected simulated failure")
	}

	attempts := u.Attempts()
	if len(attempts) != 2 {
		t.Fatalf("attempts=%v", attempts)
	}
	if calls.Load() != 1 {
		t.Fatalf("onUpdate calls=%d, want 1 (failed attempt should not call success path)", calls.Load())
	}
}
