package quota

import (
	"errors"

	"github.com/google/uuid"

	"minesentry/internal/store"
)

const fileName = "quota.json"

// Ledger keeps one quota row per mining area and persists every reservation
// and release.
type Ledger struct {
	store storeQuotaStore
	rows  []Quota
}

// storeQuotaStore narrows FileStore to the operations the ledger uses so the
// durability layer can be swapped in tests.
type storeQuotaStore interface {
	EnsureDir(rel string) error
	ReadJSON(rel string, v any) error
	WriteJSON(rel string, v any) error
}

// NewLedger loads or creates the quota ledger under root.
func NewLedger(root string) (*Ledger, error) {
	fs := store.New(root)
	if err := fs.EnsureDir("."); err != nil {
		return nil, err
	}
	l := &Ledger{store: fs}
	if err := l.load(); err != nil {
		return nil, err
	}
	return l, nil
}

// SetCapacity establishes or updates the capacity of a mining area.
func (l *Ledger) SetCapacity(mineID string, capacity int) error {
	if capacity <= 0 {
		return errors.New("quota: capacity must be positive")
	}
	for i := range l.rows {
		if l.rows[i].MineID == mineID {
			l.rows[i].Capacity = capacity
			return l.save()
		}
	}
	l.rows = append(l.rows, Quota{
		ID:       uuid.NewString(),
		MineID:   mineID,
		Capacity: capacity,
		Used:     0,
	})
	return l.save()
}

// AddUsed reserves one more underground slot for a mining area.
func (l *Ledger) AddUsed(mineID string, n int) error {
	index := l.index(mineID)
	if index < 0 {
		return ErrNotFound
	}
	row := &l.rows[index]
	if row.Used+n > row.Capacity {
		return ErrQuotaFull
	}
	row.Used += n
	return l.save()
}

// Release frees underground slots when people leave the mine.
func (l *Ledger) Release(mineID string, n int) error {
	index := l.index(mineID)
	if index < 0 {
		return ErrNotFound
	}
	row := &l.rows[index]
	if row.Used < n {
		return ErrBadRelease
	}
	row.Used -= n
	return l.save()
}

// Load returns the quota row of a mining area.
func (l *Ledger) Load(mineID string) (Quota, error) {
	index := l.index(mineID)
	if index < 0 {
		return Quota{}, ErrNotFound
	}
	return l.rows[index], nil
}

// List returns every quota row.
func (l *Ledger) List() []Quota {
	out := make([]Quota, len(l.rows))
	copy(out, l.rows)
	return out
}

// Count reports how many mining areas have quota rows.
func (l *Ledger) Count() int {
	return len(l.rows)
}

func (l *Ledger) index(mineID string) int {
	for i := range l.rows {
		if l.rows[i].MineID == mineID {
			return i
		}
	}
	return -1
}

func (l *Ledger) load() error {
	var rows []Quota
	err := l.store.ReadJSON(fileName, &rows)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	l.rows = rows
	return nil
}

func (l *Ledger) save() error {
	return l.store.WriteJSON(fileName, l.rows)
}
