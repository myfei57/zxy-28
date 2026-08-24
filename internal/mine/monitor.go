package mine

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"minesentry/internal/store"
)

const monitorFileName = "monitors.json"

// MonitorPoint is a fixed sampling location inside a mining area.
type MonitorPoint struct {
	ID        string    `json:"id"`
	MineID    string    `json:"mine_id"`
	Code      string    `json:"code"`
	Kind      string    `json:"kind"`
	Location  string    `json:"location"`
	CreatedAt time.Time `json:"created_at"`
}

// MonitorRegistry keeps sampling points durable per mining area.
type MonitorRegistry struct {
	store  *store.FileStore
	points []MonitorPoint
}

// NewMonitorRegistry loads or creates the monitor point registry.
func NewMonitorRegistry(root string) (*MonitorRegistry, error) {
	fs := store.New(root)
	if err := fs.EnsureDir("."); err != nil {
		return nil, err
	}
	r := &MonitorRegistry{store: fs}
	if err := r.load(); err != nil {
		return nil, err
	}
	return r, nil
}

// Create registers a monitor point under a mining area.
func (r *MonitorRegistry) Create(mineID, code, kind, location string) (MonitorPoint, error) {
	point := MonitorPoint{
		ID:        uuid.NewString(),
		MineID:    mineID,
		Code:      code,
		Kind:      kind,
		Location:  location,
		CreatedAt: time.Now().UTC(),
	}
	r.points = append(r.points, point)
	if err := r.save(); err != nil {
		return MonitorPoint{}, err
	}
	return point, nil
}

// List returns every monitor point of a mining area.
func (r *MonitorRegistry) List(mineID string) []MonitorPoint {
	var out []MonitorPoint
	for _, point := range r.points {
		if point.MineID == mineID {
			out = append(out, point)
		}
	}
	return out
}

// All returns every monitor point in registration order.
func (r *MonitorRegistry) All() []MonitorPoint {
	out := make([]MonitorPoint, len(r.points))
	copy(out, r.points)
	return out
}

// Count reports how many monitor points exist.
func (r *MonitorRegistry) Count() int {
	return len(r.points)
}

func (r *MonitorRegistry) load() error {
	var rows []MonitorPoint
	err := r.store.ReadJSON(monitorFileName, &rows)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	r.points = rows
	return nil
}

func (r *MonitorRegistry) save() error {
	return r.store.WriteJSON(monitorFileName, r.points)
}
