package gas

import (
	"encoding/json"
	"time"
)

const recordFile = "exceeds.jsonl"

// ExceedRecord is one durable over-limit event for a sensor.
type ExceedRecord struct {
	ID          string    `json:"id"`
	SensorID    string    `json:"sensor_id"`
	Seq         int       `json:"seq"`
	At          time.Time `json:"at"`
	Value       float64   `json:"value"`
	Threshold   float64   `json:"threshold"`
	RuleVersion int       `json:"rule_version"`
}

// RecordStore durably appends over-limit records.
type RecordStore struct {
	store recordStore
}

// recordStore narrows FileStore to record operations.
type recordStore interface {
	AppendLine(rel, line string) error
	ReadLines(rel string) ([]string, error)
	SetQuota(n int)
}

// NewRecordStore builds the over-limit record store rooted at dir.
func NewRecordStore(dir string) *RecordStore {
	return &RecordStore{store: newRecordFileStore(dir)}
}

// Write durably persists one over-limit record.
func (r *RecordStore) Write(record ExceedRecord) error {
	line, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return r.store.AppendLine(recordFile, string(line))
}

// List returns the over-limit records of one sensor.
func (r *RecordStore) List(sensorID string) []ExceedRecord {
	lines, err := r.store.ReadLines(recordFile)
	if err != nil {
		return nil
	}
	var out []ExceedRecord
	for _, line := range lines {
		var record ExceedRecord
		if json.Unmarshal([]byte(line), &record) == nil && record.SensorID == sensorID {
			out = append(out, record)
		}
	}
	return out
}

// Count reports how many over-limit records exist.
func (r *RecordStore) Count() int {
	lines, err := r.store.ReadLines(recordFile)
	if err != nil {
		return 0
	}
	return len(lines)
}

// SetQuota caps the over-limit record storage bytes (storage admin endpoint).
func (r *RecordStore) SetQuota(n int) {
	r.store.SetQuota(n)
}
