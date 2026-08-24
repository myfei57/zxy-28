package verifycase

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"minesentry/internal/audit"
	"minesentry/internal/console"
	"minesentry/internal/personnel"
	"minesentry/internal/quota"
)

// TestPersonnelQueryCurrentState verifies that the console personnel query
// serves the live presence state instead of a stale snapshot.
func TestPersonnelQueryCurrentState(t *testing.T) {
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
	if _, err := appender.AppendEntry(person.ID, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	handler := console.New(console.Deps{
		Persons: people,
		States:  states,
		Clock:   time.Now,
	})
	exits := personnel.NewExitService(appender, states, quotas, recorder, people)
	if _, err := exits.Exit(person.ID, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/persons", nil)
	recorderHTTP := httptest.NewRecorder()
	handler.ServeHTTP(recorderHTTP, request)
	if recorderHTTP.Code != http.StatusOK {
		t.Fatalf("personnel query returned %d", recorderHTTP.Code)
	}
	var statesOut []personnel.PersonState
	if err := json.Unmarshal(recorderHTTP.Body.Bytes(), &statesOut); err != nil {
		t.Fatal(err)
	}
	if len(statesOut) != 1 {
		t.Fatalf("expected one person, got %d", len(statesOut))
	}
	if statesOut[0].State != personnel.StateSurface {
		t.Fatalf("person shown as %q although the exit was applied", statesOut[0].State)
	}
}
