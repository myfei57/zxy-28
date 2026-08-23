package mine

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"minesentry/internal/ns"
	"minesentry/internal/store"
)

const fileName = "mines.json"

// Registry keeps mining areas durable and scopes them to a namespace.
type Registry struct {
	store *store.FileStore
	ns    *ns.Registry
	mines []Mine
}

// NewRegistry loads or creates the mining area registry.
func NewRegistry(root string, namespaces *ns.Registry) (*Registry, error) {
	fs := store.New(root)
	if err := fs.EnsureDir("."); err != nil {
		return nil, err
	}
	r := &Registry{store: fs, ns: namespaces}
	if err := r.load(); err != nil {
		return nil, err
	}
	return r, nil
}

// Create registers a mining area under an existing namespace.
func (r *Registry) Create(namespaceID, code, name string, capacity int) (Mine, error) {
	if _, ok := r.ns.Get(namespaceID); !ok {
		return Mine{}, errors.New("mine: unknown namespace")
	}
	if _, ok := r.ByCode(code); ok {
		return Mine{}, ErrDuplicateCode
	}
	if capacity <= 0 {
		return Mine{}, errors.New("mine: capacity must be positive")
	}
	m := Mine{
		ID:          uuid.NewString(),
		NamespaceID: namespaceID,
		Code:        code,
		Name:        name,
		Status:      StatusActive,
		Capacity:    capacity,
		CreatedAt:   time.Now().UTC(),
	}
	r.mines = append(r.mines, m)
	if err := r.save(); err != nil {
		return Mine{}, err
	}
	return m, nil
}

// ByCode returns a mining area by code.
func (r *Registry) ByCode(code string) (Mine, bool) {
	for _, m := range r.mines {
		if m.Code == code {
			return m, true
		}
	}
	return Mine{}, false
}

// ListByNamespace returns every mining area of one namespace.
func (r *Registry) ListByNamespace(namespaceID string) []Mine {
	var out []Mine
	for _, m := range r.mines {
		if m.NamespaceID == namespaceID {
			out = append(out, m)
		}
	}
	return out
}

// List returns all mining areas in registration order.
func (r *Registry) List() []Mine {
	out := make([]Mine, len(r.mines))
	copy(out, r.mines)
	return out
}

// Count reports how many mining areas exist.
func (r *Registry) Count() int {
	return len(r.mines)
}

func (r *Registry) load() error {
	var rows []Mine
	err := r.store.ReadJSON(fileName, &rows)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	r.mines = rows
	return nil
}

func (r *Registry) save() error {
	return r.store.WriteJSON(fileName, r.mines)
}
