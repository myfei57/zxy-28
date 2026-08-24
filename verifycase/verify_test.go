package verifycase

import (
	"path/filepath"
	"testing"
	"time"

	"minesentry/internal/audit"
	"minesentry/internal/personnel"
	"minesentry/internal/quota"
)

// TestAuditAfterLocationDurable verifies that the audit success event is
// recorded only after the location is durable.
func TestAuditAfterLocationDurable(t *testing.T) {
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
	for _, event := range recorder.ListByRef(person.ID) {
		if event.Kind == audit.KindLocation && event.OK {
			t.Fatal("audit claims the location durable although the write failed")
		}
	}
}
