// Package siren models the acoustic/optical alarm devices installed in a
// mining area and the append-only trigger log that records every firing.
package siren

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"minesentry/internal/store"
)

// ErrNoEnabledDevice is returned when a mining area has no enabled siren.
var ErrNoEnabledDevice = errors.New("siren: no enabled device")

const logFile = "siren-log.jsonl"

// Service fires siren devices and keeps the trigger log.
type Service struct {
	store   *store.FileStore
	devices *DeviceRegistry
}

// NewService wires the trigger log to the device registry.
func NewService(root string, devices *DeviceRegistry) *Service {
	return &Service{store: store.New(root), devices: devices}
}

// Fire picks an enabled device of the mining area and records one trigger.
func (s *Service) Fire(alarmID, mineID string) (SirenEvent, error) {
	device, ok := s.devices.Pick(mineID)
	if !ok {
		return SirenEvent{}, ErrNoEnabledDevice
	}
	event := SirenEvent{
		ID:       uuid.NewString(),
		AlarmID:  alarmID,
		DeviceID: device.ID,
		At:       time.Now().UTC(),
	}
	line, err := json.Marshal(event)
	if err != nil {
		return SirenEvent{}, err
	}
	if err := s.store.AppendLine(logFile, string(line)); err != nil {
		return SirenEvent{}, err
	}
	return event, nil
}

// Count reports how many times an alarm has triggered a siren.
func (s *Service) Count(alarmID string) int {
	return len(s.List(alarmID))
}

// List returns the siren events of one alarm.
func (s *Service) List(alarmID string) []SirenEvent {
	lines, err := s.store.ReadLines(logFile)
	if err != nil {
		return nil
	}
	var out []SirenEvent
	for _, line := range lines {
		var event SirenEvent
		if json.Unmarshal([]byte(line), &event) == nil && event.AlarmID == alarmID {
			out = append(out, event)
		}
	}
	return out
}
