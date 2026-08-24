package personnel

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"minesentry/internal/store"
)

const ackFile = "acks.jsonl"

// Ack is the durable upload acknowledgment for one gate segment.
type Ack struct {
	ID     string    `json:"id"`
	GateID string    `json:"gate_id"`
	Seq    int       `json:"seq"`
	At     time.Time `json:"at"`
}

// AckService durably records gate upload acknowledgments.
type AckService struct {
	store *store.FileStore
}

// NewAckService builds the acknowledgment store under root.
func NewAckService(root string) (*AckService, error) {
	fs := store.New(root)
	if err := fs.EnsureDir("."); err != nil {
		return nil, err
	}
	return &AckService{store: fs}, nil
}

// Record persists one acknowledgment and returns it.
func (a *AckService) Record(gateID string, seq int, at time.Time) (Ack, error) {
	ack := Ack{
		ID:     uuid.NewString(),
		GateID: gateID,
		Seq:    seq,
		At:     at.UTC(),
	}
	line, err := json.Marshal(ack)
	if err != nil {
		return Ack{}, err
	}
	if err := a.store.AppendLine(ackFile, string(line)); err != nil {
		return Ack{}, err
	}
	return ack, nil
}

// List returns the acknowledgments of one gate.
func (a *AckService) List(gateID string) []Ack {
	lines, err := a.store.ReadLines(ackFile)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		return nil
	}
	var out []Ack
	for _, line := range lines {
		var ack Ack
		if json.Unmarshal([]byte(line), &ack) == nil && ack.GateID == gateID {
			out = append(out, ack)
		}
	}
	return out
}

// Count reports how many acknowledgments exist.
func (a *AckService) Count() int {
	lines, err := a.store.ReadLines(ackFile)
	if err != nil {
		return 0
	}
	return len(lines)
}

// SetQuota caps the acknowledgment storage bytes (storage admin endpoint).
func (a *AckService) SetQuota(n int) {
	a.store.SetQuota(n)
}
