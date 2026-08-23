package store

import "encoding/json"

// WriteJSON marshals v and durably stores it at rel.
func (s *FileStore) WriteJSON(rel string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return s.WriteFile(rel, data)
}

// ReadJSON loads rel and unmarshals it into v.
func (s *FileStore) ReadJSON(rel string, v any) error {
	data, err := s.ReadFile(rel)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
