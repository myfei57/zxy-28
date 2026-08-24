// Package gate models the mine shaft gates that stream personnel location
// segments into the platform. Each upload writes its acknowledgment durably
// before the upload cursor advances.
package gate

import (
	"errors"
	"time"
)

// Sentinel errors raised by the gate package.
var (
	ErrNotFound      = errors.New("gate: gate not found")
	ErrDuplicateCode = errors.New("gate: duplicate gate code")
)

// Gate is one shaft gate of a mining area.
type Gate struct {
	ID        string    `json:"id"`
	MineID    string    `json:"mine_id"`
	Code      string    `json:"code"`
	Direction string    `json:"direction"`
	CreatedAt time.Time `json:"created_at"`
}
