// Package store provides the durable file primitives shared by every
// MineSentry subsystem: JSON registries, append-only event files and byte
// quotas that bound how much data each component may persist.
package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Sentinel errors returned by FileStore.
var (
	ErrNotFound      = errors.New("store: file not found")
	ErrQuotaExceeded = errors.New("store: write quota exceeded")
	ErrInvalidPath   = errors.New("store: invalid relative path")
)

// FileStore keeps files under one root directory and tracks the total number
// of bytes written so an operator can cap storage per subsystem.
type FileStore struct {
	root  string
	quota int64
	used  int64
	mu    sync.Mutex
}

// New creates a FileStore rooted at root. The directory is created lazily on
// the first write.
func New(root string) *FileStore {
	return &FileStore{root: root}
}

// SetQuota caps the cumulative bytes this store may write. A quota of zero
// disables the limit.
func (s *FileStore) SetQuota(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.quota = int64(n)
}

// charge accepts n more bytes when the quota still has room.
func (s *FileStore) charge(n int64) error {
	if s.quota > 0 && s.used+n > s.quota {
		return fmt.Errorf("%w: used=%d quota=%d", ErrQuotaExceeded, s.used, s.quota)
	}
	s.used += n
	return nil
}

// path resolves a relative path inside the store and refuses escapes.
func (s *FileStore) path(rel string) (string, error) {
	clean := filepath.Clean(strings.ReplaceAll(rel, "\\", "/"))
	if clean == "." {
		return s.root, nil
	}
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("%w: %q", ErrInvalidPath, rel)
	}
	return filepath.Join(s.root, clean), nil
}

// EnsureDir creates the relative directory (and parents) if missing.
func (s *FileStore) EnsureDir(rel string) error {
	p, err := s.path(rel)
	if err != nil {
		return err
	}
	return os.MkdirAll(p, 0o755)
}

// WriteFile durably writes data to rel, creating parent directories.
func (s *FileStore) WriteFile(rel string, data []byte) error {
	p, err := s.path(rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.charge(int64(len(data))); err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}

// ReadFile returns the raw content of rel.
func (s *FileStore) ReadFile(rel string) ([]byte, error) {
	p, err := s.path(rel)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, rel)
		}
		return nil, err
	}
	return data, nil
}
