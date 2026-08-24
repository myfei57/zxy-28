package verifycase

import (
	"path/filepath"
	"testing"
	"time"

	"minesentry/internal/audit"
	"minesentry/internal/personnel"
	"minesentry/internal/quota"
)

// TestPersonnelCursorAfterLocationDurable verifies that the position cursor
// advances only after the location is durable.
func TestPersonnelCursorAfterLocationDurable(t *testing.T) {
	root := t.TempDir()
	people, err := personnel.NewRegistry(filepath.Join(root, "persons"))
	if err != nil {
		t.Fatal(err)
	}
	person, err := people.Create("M1", "张建国", "BG-001")
	if err != nil {
		t.Fatal(err)
	}
	quotas, err := quota.NewLedger(filepath.Join(root, "quota"))
	if err != nil {
		t.Fatal(err)
	}
	if err := quotas.SetCapacity("M1", 10); err != nil {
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
	appender.SetQuota(1)
	if _, err := appender.Locate(person.ID, time.Now().UTC(), "北翼"); err == nil {
		t.Fatal("expected the location write to fail")
	}
	current, err := cursor.Current(person.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current != 0 {
		t.Fatalf("cursor advanced to %d although the location was not durable", current)
	}
}
