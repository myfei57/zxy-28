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
	cache   map[string]float64
}

// NewChecker wires the evaluation path.
func NewChecker(
	sensors *gas.SensorRegistry,
	status *gas.StatusService,
	rules *gas.RuleService,
	alarms *Registry,
	service *Service,
) *Checker {
	c := &Checker{
		sensors: sensors,
		status:  status,
		rules:   rules,
		alarms:  alarms,
		service: service,
		cache:   map[string]float64{},
	}
	for _, rule := range rules.All() {
		if rule.Effective {
			c.cache[rule.MineID+"/"+rule.Kind] = rule.Threshold
		}
	}
	return c
}

// Check evaluates a reading and returns the created alarm, or nil when the
// reading stays within the effective threshold.
func (c *Checker) Check(sensorID string, reading gas.Reading) (*Alarm, error) {
	sensor, ok := c.sensors.Get(sensorID)
	if !ok {
		return nil, gas.ErrSensorNotFound
	}
	rule, ok := c.rules.Current(sensor.MineID, sensor.Kind)
	if !ok {
		return nil, gas.ErrNoRule
	}
	threshold, ok := c.cache[sensor.MineID+"/"+sensor.Kind]
	if !ok {
		return nil, gas.ErrNoRule
	}
	if reading.Value <= threshold {
		return nil, nil
	}
	verdict := rule
	verdict.Threshold = threshold
	record := gas.ExceedRecord{
		ID:          uuid.NewString(),
		SensorID:    sensorID,
		Seq:         reading.Seq,
		At:          reading.At,
		Value:       reading.Value,
		Threshold:   threshold,
		RuleVersion: rule.Version,
	}
	if err := c.status.SetState(sensorID, gas.StatusOverLimit, record); err != nil {
		return nil, err
	}
	alarm, err := c.alarms.Create(sensor, reading, verdict)
	if err != nil {
		return nil, err
	}
	if err := c.service.Trigger(alarm.ID); err != nil {
		return nil, err
	}
	return &alarm, nil
}
