package store

import (
	"os"
	"strings"
)

// AppendLine appends one line to an append-only file, charging the bytes
// against the store quota.
func (s *FileStore) AppendLine(rel, line string) error {
	p, err := s.path(rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dirOf(p), 0o755); err != nil {
		return err
	}
	payload := line + "\n"
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.charge(int64(len(payload))); err != nil {
		return err
	}
	file, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = file.WriteString(payload)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	return closeErr
}

// ReadLines returns every stored line without trailing newlines.
func (s *FileStore) ReadLines(rel string) ([]string, error) {
	data, err := s.ReadFile(rel)
	if err != nil {
		return nil, err
	}
	trimmed := strings.TrimSuffix(string(data), "\n")
	if trimmed == "" {
		return nil, nil
	}
	return strings.Split(trimmed, "\n"), nil
}

func dirOf(path string) string {
	index := strings.LastIndexAny(path, `/\`)
	if index < 0 {
		return "."
	}
	return path[:index]
}
