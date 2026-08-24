// Package alarm implements the over-limit alarm lifecycle: evaluation reads
// the live threshold, the over-limit record lands before the sensor state
// changes, the siren fires and retries must never repeat a confirmed alarm.
package alarm

import (
	"errors"
	"time"
)

// Alarm lifecycle states.
const (
	StatusTriggered = "triggered"
	StatusConfirmed = "confirmed"
	StatusClosed    = "closed"
)

// Sentinel errors raised by the alarm package.
var (
	ErrAlarmNotFound = errors.New("alarm: alarm not found")
	ErrNotTriggered  = errors.New("alarm: alarm is not in triggered state")
)

// Alarm is one over-limit alarm record.
type Alarm struct {
	ID          string     `json:"id"`
	SensorID    string     `json:"sensor_id"`
	MineID      string     `json:"mine_id"`
	At          time.Time  `json:"at"`
	Value       float64    `json:"value"`
	Threshold   float64    `json:"threshold"`
	RuleVersion int        `json:"rule_version"`
	Status      string     `json:"status"`
	ConfirmedAt *time.Time `json:"confirmed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}
