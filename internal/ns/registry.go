package ns

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"minesentry/internal/store"
)

// ErrNotFound is returned when a namespace is missing.
var ErrNotFound = errors.New("ns: namespace not found")

const fileName = "namespaces.json"

// Registry keeps namespaces durable on disk.
type Registry struct {
	store      *store.FileStore
	namespaces []Namespace
}

// NewRegistry loads or creates the namespace registry under root.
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

// Create registers a new namespace and persists it.
func (r *Registry) Create(code, name string) (Namespace, error) {
	if _, ok := r.ByCode(code); ok {
		return Namespace{}, ErrDuplicateCode
	}
	namespace := Namespace{
		ID:        uuid.NewString(),
		Code:      code,
		Name:      name,
		CreatedAt: time.Now().UTC(),
	}
	r.namespaces = append(r.namespaces, namespace)
	if err := r.save(); err != nil {
		return Namespace{}, err
	}
	return namespace, nil
}

// Get returns a namespace by id.
func (r *Registry) Get(id string) (Namespace, bool) {
	for _, namespace := range r.namespaces {
		if namespace.ID == id {
			return namespace, true
		}
	}
	return Namespace{}, false
}

// ByCode returns a namespace by its stable code.
func (r *Registry) ByCode(code string) (Namespace, bool) {
	for _, namespace := range r.namespaces {
		if namespace.Code == code {
			return namespace, true
		}
	}
	return Namespace{}, false
}

// List returns all namespaces in registration order.
func (r *Registry) List() []Namespace {
	out := make([]Namespace, len(r.namespaces))
	copy(out, r.namespaces)
	return out
}

// Count reports how many namespaces exist.
func (r *Registry) Count() int {
	return len(r.namespaces)
}
