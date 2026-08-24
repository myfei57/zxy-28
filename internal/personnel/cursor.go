package personnel

import (
	"errors"

	"minesentry/internal/store"
)

const cursorFile = "cursors.json"

// CursorService tracks the last durable location sequence per miner. The
// cursor may only move after the location itself is durable.
type CursorService struct {
	store   *store.FileStore
	cursors map[string]int
}

// NewCursorService loads or creates the location cursor store.
func NewCursorService(root string) (*CursorService, error) {
	fs := store.New(root)
	if err := fs.EnsureDir("."); err != nil {
		return nil, err
	}
	c := &CursorService{store: fs, cursors: map[string]int{}}
	if err := c.load(); err != nil {
		return nil, err
	}
	return c, nil
}

// Current returns the last durable sequence of a miner (zero when none).
func (c *CursorService) Current(personID string) (int, error) {
	return c.cursors[personID], nil
}

// Next returns the sequence the next location would take without advancing.
func (c *CursorService) Next(personID string) (int, error) {
	return c.cursors[personID] + 1, nil
}

// Advance durably records that seq is now the location frontier.
func (c *CursorService) Advance(personID string, seq int) error {
	if seq <= c.cursors[personID] {
		return nil
	}
	c.cursors[personID] = seq
	return c.save()
}

func (c *CursorService) load() error {
	var rows map[string]int
	err := c.store.ReadJSON(cursorFile, &rows)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	if rows == nil {
		rows = map[string]int{}
	}
	c.cursors = rows
	return nil
}

func (c *CursorService) save() error {
	return c.store.WriteJSON(cursorFile, c.cursors)
}
