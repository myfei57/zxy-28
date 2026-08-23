package gas

import (
	"time"

	"github.com/google/uuid"
)

// StatusService updates sensor monitoring status. The safety invariant is
// that the over-limit record is durable before the sensor flips to
// over-limit.
type StatusService struct {
	sensors *SensorRegistry
	records *RecordStore
}

// NewStatusService wires status transitions to the record store.
func NewStatusService(sensors *SensorRegistry, records *RecordStore) *StatusService {
	return &StatusService{sensors: sensors, records: records}
}

// SetState changes a sensor status. When the target status is over-limit, the
// supplied record is durably written before the status is persisted.
func (s *StatusService) SetState(sensorID, status string, record ExceedRecord) error {
	if _, ok := s.sensors.Get(sensorID); !ok {
		return ErrSensorNotFound
	}
	if status == StatusOverLimit && record.ID == "" {
		record.ID = uuid.NewString()
		record.SensorID = sensorID
		if record.At.IsZero() {
			record.At = time.Now().UTC()
		}
	}
	if status == StatusOverLimit {
		// Persist the over-limit record first; only once it is safely on
		// disk do we flip the sensor status. If the record write fails the
		// status stays normal, and if the status write fails afterwards the
		// orphaned record is harmless evidence rather than a missing one.
		if err := s.records.Write(record); err != nil {
			return err
		}
		if err := s.sensors.SetStatus(sensorID, status); err != nil {
			return err
		}
		return nil
	}
	return s.sensors.SetStatus(sensorID, status)
}
