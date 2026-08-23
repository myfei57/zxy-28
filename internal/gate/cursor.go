package gate

import (
	"errors"

	"minesentry/internal/store"
)

const cursorFile = "cursors.json"

// CursorService tracks the last acknowledged upload sequence per gate.
type CursorService struct {
	store   *store.FileStore
	cursors map[string]int
}

// NewCursorService loads or creates the gate upload cursor store.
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

// Current returns the last acknowledged sequence of a gate.
func (c *CursorService) Current(gateID string) (int, error) {
	return c.cursors[gateID], nil
}

// Advance durably records that seq is the acknowledged upload frontier.
func (c *CursorService) Advance(gateID string, seq int) error {
	if seq <= c.cursors[gateID] {
		return nil
	}
	c.cursors[gateID] = seq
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
