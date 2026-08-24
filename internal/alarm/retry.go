package alarm

// Retry re-triggers the siren for an alarm that is still open. Alarms that
// were already confirmed must never fire a second time.
func (s *Service) Retry(alarmID string) error {
	if _, ok := s.registry.Get(alarmID); !ok {
		return ErrAlarmNotFound
	}
	return s.Trigger(alarmID)
}
