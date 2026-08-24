package gas

import "minesentry/internal/store"

type readingsFileStore struct {
	inner *store.FileStore
}

func newReadingsFileStore(dir string) *readingsFileStore {
	return &readingsFileStore{inner: store.New(dir)}
}

func (f *readingsFileStore) AppendLine(rel, line string) error {
	return f.inner.AppendLine(rel, line)
}

func (f *readingsFileStore) ReadLines(rel string) ([]string, error) {
	return f.inner.ReadLines(rel)
}

func (f *readingsFileStore) SetQuota(n int) {
	f.inner.SetQuota(n)
}

type recordFileStore struct {
	inner *store.FileStore
}

func newRecordFileStore(dir string) *recordFileStore {
	return &recordFileStore{inner: store.New(dir)}
}

func (f *recordFileStore) AppendLine(rel, line string) error {
	return f.inner.AppendLine(rel, line)
}

func (f *recordFileStore) ReadLines(rel string) ([]string, error) {
	return f.inner.ReadLines(rel)
}

func (f *recordFileStore) SetQuota(n int) {
	f.inner.SetQuota(n)
}

type ruleFileStore struct {
	inner *store.FileStore
}

func newRuleFileStore(dir string) *ruleFileStore {
	return &ruleFileStore{inner: store.New(dir)}
}

func (f *ruleFileStore) EnsureDir(rel string) error {
	return f.inner.EnsureDir(rel)
}

func (f *ruleFileStore) ReadJSON(rel string, v any) error {
	return f.inner.ReadJSON(rel, v)
}

func (f *ruleFileStore) WriteJSON(rel string, v any) error {
	return f.inner.WriteJSON(rel, v)
}
