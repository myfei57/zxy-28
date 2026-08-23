package gas

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"minesentry/internal/store"
)

const fileName = "sensors.json"

// SensorRegistry keeps sensors durable and tracks their persisted metadata.
type SensorRegistry struct {
	store   *store.FileStore
	sensors []Sensor
}

// NewSensorRegistry loads or creates the sensor registry.
func NewSensorRegistry(root string) (*SensorRegistry, error) {
	fs := store.New(root)
	if err := fs.EnsureDir("."); err != nil {
		return nil, err
	}
	r := &SensorRegistry{store: fs}
	if err := r.load(); err != nil {
		return nil, err
	}
	return r, nil
}

// Create registers a sensor under a mining area and monitor point.
func (r *SensorRegistry) Create(mineID, pointID, code, kind, unit string) (Sensor, error) {
	if _, ok := r.ByCode(code); ok {
		return Sensor{}, ErrDuplicateCode
	}
	sensor := Sensor{
		ID:        uuid.NewString(),
		MineID:    mineID,
		PointID:   pointID,
		Code:      code,
		Kind:      kind,
		Unit:      unit,
		Status:    StatusNormal,
		SampleSeq: 0,
		CreatedAt: time.Now().UTC(),
	}
	r.sensors = append(r.sensors, sensor)
	if err := r.save(); err != nil {
		return Sensor{}, err
	}
	return sensor, nil
}

// Get returns a sensor by id.
func (r *SensorRegistry) Get(id string) (Sensor, bool) {
	for _, sensor := range r.sensors {
		if sensor.ID == id {
			return sensor, true
		}
	}
	return Sensor{}, false
}

// ByCode returns a sensor by code.
func (r *SensorRegistry) ByCode(code string) (Sensor, bool) {
	for _, sensor := range r.sensors {
		if sensor.Code == code {
			return sensor, true
		}
	}
	return Sensor{}, false
}

// List returns every sensor of a mining area.
func (r *SensorRegistry) List(mineID string) []Sensor {
	var out []Sensor
	for _, sensor := range r.sensors {
		if sensor.MineID == mineID {
			out = append(out, sensor)
		}
	}
	return out
}

// All returns every registered sensor.
func (r *SensorRegistry) All() []Sensor {
	out := make([]Sensor, len(r.sensors))
	copy(out, r.sensors)
	return out
}

// Count reports how many sensors exist.
func (r *SensorRegistry) Count() int {
	return len(r.sensors)
}

// SetStatus persists the raw sensor status field without any record ordering.
func (r *SensorRegistry) SetStatus(id, status string) error {
	index := -1
	for i, sensor := range r.sensors {
		if sensor.ID == id {
			index = i
			break
		}
	}
	if index < 0 {
		return ErrSensorNotFound
	}
	r.sensors[index].Status = status
	return r.save()
}

// AdvanceSampleSeq persists the durable sample frontier of a sensor.
func (r *SensorRegistry) AdvanceSampleSeq(id string, seq int) error {
	index := -1
	for i, sensor := range r.sensors {
		if sensor.ID == id {
			index = i
			break
		}
	}
	if index < 0 {
		return ErrSensorNotFound
	}
	if seq <= r.sensors[index].SampleSeq {
		return nil
	}
	r.sensors[index].SampleSeq = seq
	return r.save()
}

func (r *SensorRegistry) load() error {
	var rows []Sensor
	err := r.store.ReadJSON(fileName, &rows)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	r.sensors = rows
	return nil
}

func (r *SensorRegistry) save() error {
	return r.store.WriteJSON(fileName, r.sensors)
}
