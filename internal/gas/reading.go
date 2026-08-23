package gas

import (
	"encoding/json"
	"time"
)

const readingsFile = "readings.jsonl"

// Reading is one durable concentration sample.
type Reading struct {
	ID       string    `json:"id"`
	SensorID string    `json:"sensor_id"`
	Seq      int       `json:"seq"`
	At       time.Time `json:"at"`
	Value    float64   `json:"value"`
	Unit     string    `json:"unit"`
}

// Readings serves durable concentration samples.
type Readings struct {
	store readingsStore
}

// readingsStore narrows FileStore to the operations the readings service uses.
type readingsStore interface {
	AppendLine(rel, line string) error
	ReadLines(rel string) ([]string, error)
	SetQuota(n int)
}

// NewReadings builds the durable reading store rooted at dir.
func NewReadings(dir string) *Readings {
	return &Readings{store: newReadingsFileStore(dir)}
}

// Append durably stores one reading.
func (r *Readings) Append(reading Reading) error {
	line, err := json.Marshal(reading)
	if err != nil {
		return err
	}
	return r.store.AppendLine(readingsFile, string(line))
}

// List returns every reading of a sensor.
func (r *Readings) List(sensorID string) []Reading {
	lines, err := r.store.ReadLines(readingsFile)
	if err != nil {
		return nil
	}
	var out []Reading
	for _, line := range lines {
		var reading Reading
		if json.Unmarshal([]byte(line), &reading) == nil && reading.SensorID == sensorID {
			out = append(out, reading)
		}
	}
	return out
}

// Count reports how many readings are stored.
func (r *Readings) Count() int {
	lines, err := r.store.ReadLines(readingsFile)
	if err != nil {
		return 0
	}
	return len(lines)
}

// SetQuota caps the reading storage bytes.
func (r *Readings) SetQuota(n int) {
	r.store.SetQuota(n)
}
