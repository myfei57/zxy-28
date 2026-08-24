// Package report builds shift safety reports from closed gas windows. The
// report file is durable before the report is marked generated, and a gas
// window is closed only after its summary file lands.
package report

import (
	"errors"
	"time"
)

// Report lifecycle states.
const (
	StatusDraft     = "draft"
	StatusGenerated = "generated"
)

// Window lifecycle states.
const (
	WindowOpen   = "open"
	WindowClosed = "closed"
)

// Sentinel errors raised by the report package.
var (
	ErrReportNotFound = errors.New("report: report not found")
	ErrWindowNotFound = errors.New("report: gas window not found")
)

// ShiftReport is one shift safety report.
type ShiftReport struct {
	ID        string    `json:"id"`
	MineID    string    `json:"mine_id"`
	Shift     string    `json:"shift"`
	At        time.Time `json:"at"`
	Status    string    `json:"status"`
	FilePath  string    `json:"file_path,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// GasWindow aggregates the gas readings of one shift window.
type GasWindow struct {
	ID          string    `json:"id"`
	MineID      string    `json:"mine_id"`
	Kind        string    `json:"kind"`
	Shift       string    `json:"shift"`
	Status      string    `json:"status"`
	ValueCount  int       `json:"value_count"`
	ExceedCount int       `json:"exceed_count"`
	TotalValue  float64   `json:"total_value"`
	MaxValue    float64   `json:"max_value"`
	SummaryPath string    `json:"summary_path,omitempty"`
	OpenedAt    time.Time `json:"opened_at"`
	ClosedAt    time.Time `json:"closed_at,omitempty"`
}
