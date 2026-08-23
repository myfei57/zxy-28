package personnel

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"minesentry/internal/store"
)

const fileName = "persons.json"

// Registry keeps miners durable on disk.
type Registry struct {
	store   *store.FileStore
	persons []Person
}

// NewRegistry loads or creates the personnel registry under root.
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

// Create registers a miner with a unique badge number.
func (r *Registry) Create(mineID, name, badgeNo string) (Person, error) {
	if _, ok := r.ByBadge(badgeNo); ok {
		return Person{}, ErrBadgeTaken
	}
	person := Person{
		ID:        uuid.NewString(),
		MineID:    mineID,
		Name:      name,
		BadgeNo:   badgeNo,
		CreatedAt: time.Now().UTC(),
	}
	r.persons = append(r.persons, person)
	if err := r.save(); err != nil {
		return Person{}, err
	}
	return person, nil
}

// Get returns a person by id.
func (r *Registry) Get(id string) (Person, bool) {
	for _, person := range r.persons {
		if person.ID == id {
			return person, true
		}
	}
	return Person{}, false
}

// ByBadge returns the person carrying a badge number.
func (r *Registry) ByBadge(badgeNo string) (Person, bool) {
	for _, person := range r.persons {
		if person.BadgeNo == badgeNo {
			return person, true
		}
	}
	return Person{}, false
}

// List returns all miners in registration order.
func (r *Registry) List() []Person {
	out := make([]Person, len(r.persons))
	copy(out, r.persons)
	return out
}

// ListByMine returns the miners assigned to one mining area.
func (r *Registry) ListByMine(mineID string) []Person {
	var out []Person
	for _, person := range r.persons {
		if person.MineID == mineID {
			out = append(out, person)
		}
	}
	return out
}

// Count reports how many miners are registered.
func (r *Registry) Count() int {
	return len(r.persons)
}

func (r *Registry) load() error {
	var rows []Person
	err := r.store.ReadJSON(fileName, &rows)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	r.persons = rows
	return nil
}

func (r *Registry) save() error {
	return r.store.WriteJSON(fileName, r.persons)
}
