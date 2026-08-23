package siren

import "time"

// SirenEvent is one durable siren trigger row.
type SirenEvent struct {
	ID       string    `json:"id"`
	AlarmID  string    `json:"alarm_id"`
	DeviceID string    `json:"device_id"`
	At       time.Time `json:"at"`
}
