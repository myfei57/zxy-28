package alarm

// Retry re-triggers the siren for an alarm that is still open. Alarms that
// were already confirmed must never fire a second time.
func (s *Service) Retry(alarmID string) error {
	alarm, ok := s.registry.Get(alarmID)
	if !ok {
		return ErrAlarmNotFound
	}
	if alarm.Status == StatusConfirmed || alarm.Status == StatusClosed {
		return nil
	}
	return s.Trigger(alarmID)
}
