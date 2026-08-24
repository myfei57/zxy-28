package alarm

import (
	"minesentry/internal/siren"
)

// Service orchestrates the alarm lifecycle on top of the durable registry
// and the siren trigger log.
type Service struct {
	registry *Registry
	sirens   *siren.Service
}

// NewService wires the lifecycle service.
func NewService(registry *Registry, sirens *siren.Service) *Service {
	return &Service{registry: registry, sirens: sirens}
}

// Trigger fires the siren once for an alarm and records the trigger.
func (s *Service) Trigger(alarmID string) error {
	alarm, ok := s.registry.Get(alarmID)
	if !ok {
		return ErrAlarmNotFound
	}
	if _, err := s.sirens.Fire(alarmID, alarm.MineID); err != nil {
		return err
	}
	return nil
}

// List returns the alarms of one mining area.
func (s *Service) List(mineID string) []Alarm {
	return s.registry.List(mineID)
}

// All returns every alarm, newest first.
func (s *Service) All() []Alarm {
	return s.registry.All()
}

// SirenCount returns how many times the alarm has triggered.
func (s *Service) SirenCount(alarmID string) int {
	return s.sirens.Count(alarmID)
}

// Count reports how many alarms exist.
func (s *Service) Count() int {
	return s.registry.Count()
}
