package audit

// Recorder is the high-level audit entry point used by domain services.
type Recorder struct {
	store *EventStore
}

// NewRecorder builds a recorder over an event store rooted at dir.
func NewRecorder(dir string) (*Recorder, error) {
	store := NewEventStore(dir)
	if err := store.store.EnsureDir("."); err != nil {
		return nil, err
	}
	return &Recorder{store: store}, nil
}

// Record writes one audit event durably.
func (r *Recorder) Record(kind, refID string, ok bool, detail string) error {
	_, err := r.store.Append(kind, refID, ok, detail)
	return err
}

// List returns every audit event.
func (r *Recorder) List() []AuditEvent {
	return r.store.List()
}

// ListByKind returns audit events of one kind.
func (r *Recorder) ListByKind(kind string) []AuditEvent {
	return r.store.ListByKind(kind)
}

// ListByRef returns audit events referencing one entity.
func (r *Recorder) ListByRef(refID string) []AuditEvent {
	return r.store.ListByRef(refID)
}

// SetQuota caps the audit storage bytes.
func (r *Recorder) SetQuota(n int) {
	r.store.SetQuota(n)
}
