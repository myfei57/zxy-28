package personnel

import (
	"errors"

	"minesentry/internal/store"
)

const stateFile = "states.json"

// StateService keeps the surface/underground presence state of every miner.
type StateService struct {
	store  *store.FileStore
	states map[string]string
}

// NewStateService loads or creates the presence state store.
func NewStateService(root string) (*StateService, error) {
	fs := store.New(root)
	if err := fs.EnsureDir("."); err != nil {
		return nil, err
	}
	s := &StateService{store: fs, states: map[string]string{}}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

// Enter marks a miner underground and persists the transition.
func (s *StateService) Enter(personID string) error {
	s.states[personID] = StateUnderground
	return s.save()
}

// Exit marks a miner back on the surface and persists the transition.
func (s *StateService) Exit(personID string) error {
	s.states[personID] = StateSurface
	return s.save()
}

// Current returns the live presence state of a miner.
func (s *StateService) Current(personID string) (string, error) {
	state, ok := s.states[personID]
	if !ok {
		return "", ErrPersonNotFound
	}
	return state, nil
}

// Snapshot returns a copy of the current presence map for page rendering.
func (s *StateService) Snapshot() map[string]string {
	out := make(map[string]string, len(s.states))
	for id, state := range s.states {
		out[id] = state
	}
	return out
}

// CountUnderground counts miners currently below the surface.
func (s *StateService) CountUnderground() int {
	count := 0
	for _, state := range s.states {
		if state == StateUnderground {
			count++
		}
	}
	return count
}

func (s *StateService) load() error {
	var rows map[string]string
	err := s.store.ReadJSON(stateFile, &rows)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	if rows == nil {
		rows = map[string]string{}
	}
	s.states = rows
	return nil
}

func (s *StateService) save() error {
	return s.store.WriteJSON(stateFile, s.states)
}
