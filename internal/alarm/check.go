package alarm

import (
	"github.com/google/uuid"

	"minesentry/internal/gas"
)

// Checker evaluates one reading against the currently effective threshold.
// An over-limit verdict writes the exceed record first, then flips the sensor
// status and finally triggers the siren.
type Checker struct {
	sensors *gas.SensorRegistry
	status  *gas.StatusService
	rules   *gas.RuleService
	alarms  *Registry
	service *Service
}

// NewChecker wires the evaluation path.
func NewChecker(
	sensors *gas.SensorRegistry,
	status *gas.StatusService,
	rules *gas.RuleService,
	alarms *Registry,
	service *Service,
) *Checker {
	return &Checker{
		sensors: sensors,
		status:  status,
		rules:   rules,
		alarms:  alarms,
		service: service,
	}
}

// Check evaluates a reading and returns the created alarm, or nil when the
// reading stays within the effective threshold.
func (c *Checker) Check(sensorID string, reading gas.Reading) (*Alarm, error) {
	sensor, ok := c.sensors.Get(sensorID)
	if !ok {
		return nil, gas.ErrSensorNotFound
	}
	// Evaluate against the currently effective threshold only. Caching the
	// threshold across rule publishes would judge fresh readings against a
	// superseded version and miss over-limit alarms.
	rule, ok := c.rules.Current(sensor.MineID, sensor.Kind)
	if !ok {
		return nil, gas.ErrNoRule
	}
	if reading.Value <= rule.Threshold {
		return nil, nil
	}
	record := gas.ExceedRecord{
		ID:          uuid.NewString(),
		SensorID:    sensorID,
		Seq:         reading.Seq,
		At:          reading.At,
		Value:       reading.Value,
		Threshold:   rule.Threshold,
		RuleVersion: rule.Version,
	}
	if err := c.status.SetState(sensorID, gas.StatusOverLimit, record); err != nil {
		return nil, err
	}
	alarm, err := c.alarms.Create(sensor, reading, rule)
	if err != nil {
		return nil, err
	}
	if err := c.service.Trigger(alarm.ID); err != nil {
		return nil, err
	}
	return &alarm, nil
}
