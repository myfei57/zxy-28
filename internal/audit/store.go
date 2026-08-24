package audit

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"minesentry/internal/store"
)

const eventFile = "audit.jsonl"

// EventStore durably appends audit rows and serves queries over them.
type EventStore struct {
	store *store.FileStore
}

// NewEventStore creates an audit event store rooted at dir.
func NewEventStore(dir string) *EventStore {
	return &EventStore{store: store.New(dir)}
}

// Append writes one audit row durably and returns it.
func (e *EventStore) Append(kind, refID string, ok bool, detail string) (AuditEvent, error) {
	event := AuditEvent{
		ID:     uuid.NewString(),
		Kind:   kind,
		RefID:  refID,
		At:     time.Now().UTC(),
		OK:     ok,
		Detail: detail,
	}
	line, err := json.Marshal(event)
	if err != nil {
		return AuditEvent{}, err
	}
	if err := e.store.AppendLine(eventFile, string(line)); err != nil {
		return AuditEvent{}, err
	}
	return event, nil
}

// List returns every audit row in append order.
func (e *EventStore) List() []AuditEvent {
	lines, err := e.store.ReadLines(eventFile)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		return nil
	}
	out := make([]AuditEvent, 0, len(lines))
	for _, line := range lines {
		var event AuditEvent
		if json.Unmarshal([]byte(line), &event) == nil {
			out = append(out, event)
		}
	}
	return out
}

// ListByKind filters events by kind.
func (e *EventStore) ListByKind(kind string) []AuditEvent {
	var out []AuditEvent
	for _, event := range e.List() {
		if event.Kind == kind {
			out = append(out, event)
		}
	}
	return out
}

// ListByRef filters events by the referenced entity id.
func (e *EventStore) ListByRef(refID string) []AuditEvent {
	var out []AuditEvent
	for _, event := range e.List() {
		if event.RefID == refID {
			out = append(out, event)
		}
	}
	return out
}

// SetQuota caps the audit storage bytes (used by the storage admin endpoint).
func (e *EventStore) SetQuota(n int) {
	e.store.SetQuota(n)
}
