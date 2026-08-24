package verifycase

import (
	"path/filepath"
	"testing"
	"time"

	"minesentry/internal/audit"
	"minesentry/internal/personnel"
	"minesentry/internal/quota"
)

// TestEntryQuotaRejectsBeforeWrite verifies that an over-quota entry is
// rejected before any location data lands on disk.
func TestEntryQuotaRejectsBeforeWrite(t *testing.T) {
	root := t.TempDir()
	people, err := personnel.NewRegistry(filepath.Join(root, "persons"))
	if err != nil {
		t.Fatal(err)
	}
	first, err := people.Create("M1", "张建国", "BG-001")
	if err != nil {
		t.Fatal(err)
	}
	second, err := people.Create("M1", "李卫东", "BG-002")
	if err != nil {
		t.Fatal(err)
	}
	quotas, err := quota.NewLedger(filepath.Join(root, "quota"))
	if err != nil {
		t.Fatal(err)
	}
	if err := quotas.SetCapacity("M1", 1); err != nil {
		t.Fatal(err)
	}
	recorder, err := audit.NewRecorder(filepath.Join(root, "audit"))
	if err != nil {
		t.Fatal(err)
	}
	states, err := personnel.NewStateService(filepath.Join(root, "states"))
	if err != nil {
		t.Fatal(err)
	}
	cursor, err := personnel.NewCursorService(filepath.Join(root, "cursor"))
	if err != nil {
		t.Fatal(err)
	}
	appender, err := personnel.NewAppender(
		filepath.Join(root, "locations"), people, cursor, quotas, recorder,
	)
	if err != nil {
		t.Fatal(err)
	}
	appender.SetState(states)
	if _, err := appender.AppendEntry(first.ID, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if _, err := appender.AppendEntry(second.ID, time.Now().UTC()); err == nil {
		t.Fatal("expected the over-quota entry to be rejected")
	}
	if got := len(appender.List(second.ID)); got != 0 {
		t.Fatalf("over-quota location landed on disk (%d rows)", got)
	}
}
