package report

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"minesentry/internal/store"
)

const reportFile = "reports.json"

// ReportRegistry keeps shift reports durable on disk.
type ReportRegistry struct {
	store   *store.FileStore
	reports []ShiftReport
}

// NewReportRegistry loads or creates the report registry.
func NewReportRegistry(root string) (*ReportRegistry, error) {
	fs := store.New(root)
	if err := fs.EnsureDir("."); err != nil {
		return nil, err
	}
	r := &ReportRegistry{store: fs}
	if err := r.load(); err != nil {
		return nil, err
	}
	return r, nil
}

// Create starts a draft shift report.
func (r *ReportRegistry) Create(mineID, shift string, at time.Time) (ShiftReport, error) {
	report := ShiftReport{
		ID:        uuid.NewString(),
		MineID:    mineID,
		Shift:     shift,
		At:        at.UTC(),
		Status:    StatusDraft,
		CreatedAt: time.Now().UTC(),
	}
	r.reports = append(r.reports, report)
	if err := r.save(); err != nil {
		return ShiftReport{}, err
	}
	return report, nil
}

// MarkGenerated flips a report to generated once its file is durable.
func (r *ReportRegistry) MarkGenerated(id, filePath string) (ShiftReport, error) {
	index := r.index(id)
	if index < 0 {
		return ShiftReport{}, ErrReportNotFound
	}
	r.reports[index].Status = StatusGenerated
	r.reports[index].FilePath = filePath
	if err := r.save(); err != nil {
		return ShiftReport{}, err
	}
	return r.reports[index], nil
}

// Get returns a report by id.
func (r *ReportRegistry) Get(id string) (ShiftReport, bool) {
	for _, report := range r.reports {
		if report.ID == id {
			return report, true
		}
	}
	return ShiftReport{}, false
}

// List returns the reports of a mining area, newest first.
func (r *ReportRegistry) List(mineID string) []ShiftReport {
	var out []ShiftReport
	for i := len(r.reports) - 1; i >= 0; i-- {
		if r.reports[i].MineID == mineID {
			out = append(out, r.reports[i])
		}
	}
	return out
}

// All returns every report, newest first.
func (r *ReportRegistry) All() []ShiftReport {
	out := make([]ShiftReport, len(r.reports))
	for i := range r.reports {
		out[len(r.reports)-1-i] = r.reports[i]
	}
	return out
}

// Count reports how many reports exist.
func (r *ReportRegistry) Count() int {
	return len(r.reports)
}

func (r *ReportRegistry) index(id string) int {
	for i := range r.reports {
		if r.reports[i].ID == id {
			return i
		}
	}
	return -1
}

func (r *ReportRegistry) load() error {
	var rows []ShiftReport
	err := r.store.ReadJSON(reportFile, &rows)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	r.reports = rows
	return nil
}

func (r *ReportRegistry) save() error {
	return r.store.WriteJSON(reportFile, r.reports)
}
