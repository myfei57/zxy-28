package gate

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"minesentry/internal/store"
)

const fileName = "gates.json"

// Registry keeps gates durable on disk.
type Registry struct {
	store *store.FileStore
	gates []Gate
}

// NewRegistry loads or creates the gate registry.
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

// Create registers a shaft gate.
func (r *Registry) Create(mineID, code, direction string) (Gate, error) {
	if _, ok := r.ByCode(code); ok {
		return Gate{}, ErrDuplicateCode
	}
	gate := Gate{
		ID:        uuid.NewString(),
		MineID:    mineID,
		Code:      code,
		Direction: direction,
		CreatedAt: time.Now().UTC(),
	}
	r.gates = append(r.gates, gate)
	if err := r.save(); err != nil {
		return Gate{}, err
	}
	return gate, nil
}

// ByCode returns a gate by code.
func (r *Registry) ByCode(code string) (Gate, bool) {
	for _, gate := range r.gates {
		if gate.Code == code {
			return gate, true
		}
	}
	return Gate{}, false
}

// List returns every gate of a mining area.
func (r *Registry) List(mineID string) []Gate {
	var out []Gate
	for _, gate := range r.gates {
		if gate.MineID == mineID {
			out = append(out, gate)
		}
	}
	return out
}

// All returns every gate in registration order.
func (r *Registry) All() []Gate {
	out := make([]Gate, len(r.gates))
	copy(out, r.gates)
	return out
}

// Count reports how many gates exist.
func (r *Registry) Count() int {
	return len(r.gates)
}

func (r *Registry) load() error {
	var rows []Gate
	err := r.store.ReadJSON(fileName, &rows)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	r.gates = rows
	return nil
}

func (r *Registry) save() error {
	return r.store.WriteJSON(fileName, r.gates)
}
