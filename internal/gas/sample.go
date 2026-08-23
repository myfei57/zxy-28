package gas

import (
	"time"

	"github.com/google/uuid"
)

// Sampler records concentration readings: the reading lands on disk before
// the sensor sample frontier advances.
type Sampler struct {
	sensors  *SensorRegistry
	readings *Readings
}

// NewSampler wires the sampler to the sensor registry and reading store.
func NewSampler(sensors *SensorRegistry, readingsRoot string) *Sampler {
	return &Sampler{sensors: sensors, readings: NewReadings(readingsRoot)}
}

// Sample stores one reading durably, then advances the sensor sample cursor.
func (s *Sampler) Sample(sensorID string, at time.Time, value float64) (Reading, error) {
	sensor, ok := s.sensors.Get(sensorID)
	if !ok {
		return Reading{}, ErrSensorNotFound
	}
	seq := sensor.SampleSeq + 1
	reading := Reading{
		ID:       uuid.NewString(),
		SensorID: sensorID,
		Seq:      seq,
		At:       at.UTC(),
		Value:    value,
		Unit:     sensor.Unit,
	}
	if err := s.readings.Append(reading); err != nil {
		return Reading{}, err
	}
	if err := s.sensors.AdvanceSampleSeq(sensorID, seq); err != nil {
		return Reading{}, err
	}
	return reading, nil
}

// Readings returns the durable readings of one sensor.
func (s *Sampler) Readings(sensorID string) []Reading {
	return s.readings.List(sensorID)
}

// Count reports how many readings are stored.
func (s *Sampler) Count() int {
	return s.readings.Count()
}
