package gate

import (
	"time"

	"minesentry/internal/personnel"
)

// Uploader streams location segments from a gate into the platform. The
// acknowledgment must be durable before the upload cursor moves.
type Uploader struct {
	acks   *personnel.AckService
	cursor *CursorService
}

// NewUploader wires the upload path to the acknowledgment and cursor stores.
func NewUploader(acks *personnel.AckService, cursor *CursorService) *Uploader {
	return &Uploader{acks: acks, cursor: cursor}
}

// Upload persists the acknowledgment for seq, then advances the upload
// cursor.
func (u *Uploader) Upload(gateID string, seq int, at time.Time) (personnel.Ack, error) {
	if err := u.cursor.Advance(gateID, seq); err != nil {
		return personnel.Ack{}, err
	}
	ack, err := u.acks.Record(gateID, seq, at)
	if err != nil {
		return ack, err
	}
	return ack, nil
}

// Cursor returns the durable upload frontier of a gate.
func (u *Uploader) Cursor(gateID string) (int, error) {
	return u.cursor.Current(gateID)
}
