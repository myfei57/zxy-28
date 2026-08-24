package alarm

import "time"

// Confirm marks a triggered alarm as confirmed by the duty officer.
func (s *Service) Confirm(alarmID string) error {
	alarm, ok := s.registry.Get(alarmID)
	if !ok {
		return ErrAlarmNotFound
	}
	if alarm.Status != StatusTriggered {
		return ErrNotTriggered
	}
	return s.registry.Confirm(alarmID, time.Now().UTC())
}

// Close closes an alarm after it is handled.
func (s *Service) Close(alarmID string) error {
	alarm, ok := s.registry.Get(alarmID)
	if !ok {
		return ErrAlarmNotFound
	}
	if alarm.Status == StatusClosed {
		return nil
	}
	return s.registry.Close(alarmID)
}
