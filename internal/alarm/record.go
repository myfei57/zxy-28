package alarm

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"minesentry/internal/gas"
	"minesentry/internal/store"
)

const fileName = "alarms.json"

// Registry keeps alarm records durable on disk.
type Registry struct {
	store  *store.FileStore
	alarms []Alarm
}

// NewRegistry loads or creates the alarm registry.
func NewRegistry(root string) (*Registry, error) {
	fs := store.New(root)
	if err := fs.EnsureDir("."); err != nil {
		return nil, err
	}
	r := &Registry{store: fs}
	if err := r.load(); err != nil {
		return nil, err
	}
	return r, nil
}

// Create records a new triggered alarm.
func (r *Registry) Create(sensor gas.Sensor, reading gas.Reading, rule gas.Rule) (Alarm, error) {
	alarm := Alarm{
		ID:          uuid.NewString(),
		SensorID:    sensor.ID,
		MineID:      sensor.MineID,
		At:          reading.At,
		Value:       reading.Value,
		Threshold:   rule.Threshold,
		RuleVersion: rule.Version,
		Status:      StatusTriggered,
		CreatedAt:   time.Now().UTC(),
	}
	r.alarms = append(r.alarms, alarm)
	if err := r.save(); err != nil {
		return Alarm{}, err
	}
	return alarm, nil
}

// Get returns an alarm by id.
func (r *Registry) Get(id string) (Alarm, bool) {
	for _, alarm := range r.alarms {
		if alarm.ID == id {
			return alarm, true
		}
	}
	return Alarm{}, false
}

// List returns the alarms of one mining area, newest first.
func (r *Registry) List(mineID string) []Alarm {
	var out []Alarm
	for i := len(r.alarms) - 1; i >= 0; i-- {
		if r.alarms[i].MineID == mineID {
			out = append(out, r.alarms[i])
		}
	}
	return out
}

// All returns every alarm, newest first.
func (r *Registry) All() []Alarm {
	out := make([]Alarm, len(r.alarms))
	for i := range r.alarms {
		out[len(r.alarms)-1-i] = r.alarms[i]
	}
	return out
}

// Confirm marks an alarm confirmed at the given time.
func (r *Registry) Confirm(id string, at time.Time) error {
	index := r.index(id)
	if index < 0 {
		return ErrAlarmNotFound
	}
	r.alarms[index].Status = StatusConfirmed
	r.alarms[index].ConfirmedAt = &at
	return r.save()
}

// Close marks an alarm closed.
func (r *Registry) Close(id string) error {
	index := r.index(id)
	if index < 0 {
		return ErrAlarmNotFound
	}
	if r.alarms[index].Status == StatusClosed {
		return nil
	}
	r.alarms[index].Status = StatusClosed
	return r.save()
}

// Count reports how many alarms exist.
func (r *Registry) Count() int {
	return len(r.alarms)
}

func (r *Registry) index(id string) int {
	for i := range r.alarms {
		if r.alarms[i].ID == id {
			return i
		}
	}
	return -1
}

func (r *Registry) load() error {
	var rows []Alarm
	err := r.store.ReadJSON(fileName, &rows)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	r.alarms = rows
	return nil
}

func (r *Registry) save() error {
	return r.store.WriteJSON(fileName, r.alarms)
}
