package report

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"minesentry/internal/store"
)

const windowFile = "windows.json"

// WindowService keeps per-shift gas windows durable and closes them only
// after their summary file is durable.
type WindowService struct {
	store     *store.FileStore
	summaries *Summarizer
	windows   []GasWindow
}

// NewWindowService loads or creates the window registry.
func NewWindowService(root, summaryRoot string) (*WindowService, error) {
	fs := store.New(root)
	if err := fs.EnsureDir("."); err != nil {
		return nil, err
	}
	w := &WindowService{store: fs, summaries: NewSummarizer(summaryRoot)}
	if err := w.load(); err != nil {
		return nil, err
	}
	return w, nil
}

// EnsureOpen returns the open window for a mine/kind/shift, creating it when
// missing.
func (w *WindowService) EnsureOpen(mineID, kind, shift string, at time.Time) (GasWindow, error) {
	if window, ok := w.Find(mineID, kind, shift); ok {
		return window, nil
	}
	window := GasWindow{
		ID:       uuid.NewString(),
		MineID:   mineID,
		Kind:     kind,
		Shift:    shift,
		Status:   WindowOpen,
		OpenedAt: at.UTC(),
	}
	w.windows = append(w.windows, window)
	if err := w.save(); err != nil {
		return GasWindow{}, err
	}
	return window, nil
}

// Record folds one reading into the window aggregate.
func (w *WindowService) Record(mineID, kind, shift string, at time.Time, value float64, exceed bool) (GasWindow, error) {
	window, err := w.EnsureOpen(mineID, kind, shift, at)
	if err != nil {
		return GasWindow{}, err
	}
	index := w.index(window.ID)
	row := &w.windows[index]
	row.ValueCount++
	row.TotalValue += value
	if value > row.MaxValue {
		row.MaxValue = value
	}
	if exceed {
		row.ExceedCount++
	}
	if err := w.save(); err != nil {
		return GasWindow{}, err
	}
	return *row, nil
}

// Close writes the summary file durably, then marks the window closed.
func (w *WindowService) Close(mineID, kind, shift string, at time.Time) (GasWindow, error) {
	window, ok := w.Find(mineID, kind, shift)
	if !ok {
		return GasWindow{}, ErrWindowNotFound
	}
	if window.Status == WindowClosed {
		return window, nil
	}
	index := w.index(window.ID)
	w.windows[index].Status = WindowClosed
	w.windows[index].ClosedAt = at.UTC()
	if err := w.save(); err != nil {
		return GasWindow{}, err
	}
	content := w.summaries.Compose(window)
	path, err := w.summaries.Write(window.ID, content)
	if err != nil {
		return GasWindow{}, err
	}
	w.windows[index].SummaryPath = path
	if err := w.save(); err != nil {
		return GasWindow{}, err
	}
	return w.windows[index], nil
}

// Find returns the window of a mine/kind/shift.
func (w *WindowService) Find(mineID, kind, shift string) (GasWindow, bool) {
	for _, window := range w.windows {
		if window.MineID == mineID && window.Kind == kind && window.Shift == shift {
			return window, true
		}
	}
	return GasWindow{}, false
}

// List returns the windows of a mining area and shift, newest first.
func (w *WindowService) List(mineID, shift string) []GasWindow {
	var out []GasWindow
	for i := len(w.windows) - 1; i >= 0; i-- {
		window := w.windows[i]
		if (mineID == "" || window.MineID == mineID) && (shift == "" || window.Shift == shift) {
			out = append(out, window)
		}
	}
	return out
}

// Count reports how many windows exist.
func (w *WindowService) Count() int {
	return len(w.windows)
}

// Summarizer exposes the summary writer used by the storage admin endpoint.
func (w *WindowService) Summarizer() *Summarizer {
	return w.summaries
}

func (w *WindowService) index(id string) int {
	for i := range w.windows {
		if w.windows[i].ID == id {
			return i
		}
	}
	return -1
}

func (w *WindowService) load() error {
	var rows []GasWindow
	err := w.store.ReadJSON(windowFile, &rows)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	w.windows = rows
	return nil
}

func (w *WindowService) save() error {
	return w.store.WriteJSON(windowFile, w.windows)
}
