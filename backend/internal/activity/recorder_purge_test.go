package activity

import (
	"sync"
	"testing"
	"time"

	activitydb "github.com/gtsteffaniak/filebrowser/backend/internal/database/activity"
)

type purgeTrackingStore struct {
	mu          sync.Mutex
	purgeCalls  int
	lastCutoff  int64
	returnCount int64
}

func (p *purgeTrackingStore) BulkInsertActivity([]activitydb.Entry) error {
	return nil
}

func (p *purgeTrackingStore) PurgeActivityBefore(cutoffUnix int64) (int64, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.purgeCalls++
	p.lastCutoff = cutoffUnix
	return p.returnCount, nil
}

func TestRecorderShouldPurgeWhenDisabled(t *testing.T) {
	store := &purgeTrackingStore{returnCount: 3}

	disabledDefault := &Recorder{
		store:             store,
		retentionDays:     30,
		enabled:           false,
		purgeWhenDisabled: false,
	}
	if disabledDefault.shouldPurge() {
		t.Fatal("expected shouldPurge=false when disabled and purgeWhenDisabled=false")
	}

	disabledWithPurge := &Recorder{
		store:             store,
		retentionDays:     7,
		enabled:           false,
		purgeWhenDisabled: true,
	}
	if !disabledWithPurge.shouldPurge() {
		t.Fatal("expected shouldPurge=true when disabled and purgeWhenDisabled=true")
	}

	before := time.Now().Add(-7 * 24 * time.Hour).Unix()
	removed, err := disabledWithPurge.purgeExpired()
	if err != nil {
		t.Fatalf("purgeExpired: %v", err)
	}
	if removed != 3 || store.purgeCalls != 1 {
		t.Fatalf("expected 3 removed and 1 purge call, got removed=%d calls=%d", removed, store.purgeCalls)
	}
	if store.lastCutoff < before-2 || store.lastCutoff > before+2 {
		t.Fatalf("unexpected cutoff %d (want ~%d)", store.lastCutoff, before)
	}

	// Nil store must never panic.
	nilStore := &Recorder{
		store:             nil,
		retentionDays:     7,
		enabled:           false,
		purgeWhenDisabled: true,
	}
	if nilStore.shouldPurge() {
		t.Fatal("expected shouldPurge=false when store is nil")
	}
}
