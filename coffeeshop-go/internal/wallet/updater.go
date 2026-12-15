package wallet

import (
	"log/slog"
	"sync"
)

// AsyncUpdater records and retries pass update attempts without rolling back ledger writes.
type AsyncUpdater struct {
	mu       sync.Mutex
	attempts []string
	failIDs  map[string]bool
	onUpdate func(cardID string) error
}

func NewAsyncUpdater(onUpdate func(cardID string) error) *AsyncUpdater {
	return &AsyncUpdater{
		failIDs:  map[string]bool{},
		onUpdate: onUpdate,
	}
}

func (u *AsyncUpdater) FailNext(cardID string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.failIDs[cardID] = true
}

func (u *AsyncUpdater) Attempts() []string {
	u.mu.Lock()
	defer u.mu.Unlock()
	out := make([]string, len(u.attempts))
	copy(out, u.attempts)
	return out
}

func (u *AsyncUpdater) EnqueueUpdate(cardID string) {
	go u.runUpdate(cardID)
}

func (u *AsyncUpdater) EnqueueUpdateSync(cardID string) error {
	return u.runUpdate(cardID)
}

func (u *AsyncUpdater) runUpdate(cardID string) error {
	u.mu.Lock()
	u.attempts = append(u.attempts, cardID)
	shouldFail := u.failIDs[cardID]
	delete(u.failIDs, cardID)
	fn := u.onUpdate
	u.mu.Unlock()

	if shouldFail {
		slog.Warn("wallet pass update failed (simulated)", "cardId", cardID)
		return errUpdateFailed
	}
	if fn == nil {
		return nil
	}
	if err := fn(cardID); err != nil {
		slog.Warn("wallet pass update failed", "cardId", cardID, "error", err)
		return err
	}
	return nil
}

var errUpdateFailed = errString("wallet pass update failed")

type errString string

func (e errString) Error() string { return string(e) }
