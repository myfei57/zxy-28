package report

import (
	"errors"

	"minesentry/internal/store"
)

// ErrReportFileMissing is returned when a report file is gone.
var ErrReportFileMissing = errors.New("report: report file missing")

// FileWriter durably writes report files.
type FileWriter struct {
	store *store.FileStore
}

// NewFileWriter builds the report file writer under root.
func NewFileWriter(root string) *FileWriter {
	return &FileWriter{store: store.New(root)}
}

// Write stores the report content and returns its relative path. The file is
// durable before the caller may mark the report generated.
func (f *FileWriter) Write(id, content string) (string, error) {
	rel := id + ".txt"
	if err := f.store.WriteFile(rel, []byte(content)); err != nil {
		return "", err
	}
	return rel, nil
}

// Read returns the content of a stored report file.
func (f *FileWriter) Read(rel string) (string, error) {
	data, err := f.store.ReadFile(rel)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return "", ErrReportFileMissing
		}
		return "", err
	}
	return string(data), nil
}

// SetQuota caps the report file storage bytes (storage admin endpoint).
func (f *FileWriter) SetQuota(n int) {
	f.store.SetQuota(n)
}
