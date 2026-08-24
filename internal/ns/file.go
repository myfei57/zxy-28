package ns

import (
	"errors"

	"minesentry/internal/store"
)

// load reads the durable namespace list, treating an empty registry as valid.
func (r *Registry) load() error {
	var rows []Namespace
	err := r.store.ReadJSON(fileName, &rows)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	r.namespaces = rows
	return nil
}

// save writes the whole registry atomically to disk.
func (r *Registry) save() error {
	return r.store.WriteJSON(fileName, r.namespaces)
}
