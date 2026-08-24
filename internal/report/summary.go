package report

import (
	"fmt"
	"strings"

	"minesentry/internal/store"
)

// Summarizer composes and durably stores gas window summary files.
type Summarizer struct {
	store *store.FileStore
}

// NewSummarizer builds the summary writer under root.
func NewSummarizer(root string) *Summarizer {
	return &Summarizer{store: store.New(root)}
}

// Compose renders the window aggregate as plain text.
func (s *Summarizer) Compose(window GasWindow) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "window=%s\n", window.ID)
	fmt.Fprintf(&builder, "mine=%s kind=%s shift=%s\n", window.MineID, window.Kind, window.Shift)
	fmt.Fprintf(&builder, "values=%d exceeds=%d\n", window.ValueCount, window.ExceedCount)
	fmt.Fprintf(&builder, "total=%.3f max=%.3f\n", window.TotalValue, window.MaxValue)
	return builder.String()
}

// Write durably stores the summary and returns its relative path.
func (s *Summarizer) Write(windowID, content string) (string, error) {
	rel := windowID + ".summary.txt"
	if err := s.store.WriteFile(rel, []byte(content)); err != nil {
		return "", err
	}
	return rel, nil
}

// SetQuota caps the summary storage bytes (storage admin endpoint).
func (s *Summarizer) SetQuota(n int) {
	s.store.SetQuota(n)
}
