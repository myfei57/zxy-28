// Package personnel models miners, their underground locations and the
// surface/underground state machine. Every location write is durably
// persisted before the position cursor advances so trajectories never lose a
// segment.
package personnel

import (
	"errors"
	"time"
)

// Person presence states.
const (
	StateSurface     = "surface"
	StateUnderground = "underground"
)

// Sentinel errors raised by the personnel package.
var (
	ErrPersonNotFound = errors.New("personnel: person not found")
	ErrBadgeTaken     = errors.New("personnel: badge number already registered")
)

// Person is one miner registered to a mining area.
type Person struct {
	ID        string    `json:"id"`
	MineID    string    `json:"mine_id"`
	Name      string    `json:"name"`
	BadgeNo   string    `json:"badge_no"`
	CreatedAt time.Time `json:"created_at"`
}

// Location is one durable position sample of a person.
type Location struct {
	ID       string    `json:"id"`
	PersonID string    `json:"person_id"`
	Seq      int       `json:"seq"`
	At       time.Time `json:"at"`
	Zone     string    `json:"zone"`
}

// PersonState pairs a person with their current presence state.
type PersonState struct {
	Person Person `json:"person"`
	State  string `json:"state"`
}
