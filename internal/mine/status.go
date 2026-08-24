package mine

// SetStatus transitions a mining area between active and suspended and
// persists the new lifecycle state.
func (r *Registry) SetStatus(id, status string) error {
	index := -1
	for i, m := range r.mines {
		if m.ID == id {
			index = i
			break
		}
	}
	if index < 0 {
		return ErrNotFound
	}
	current := r.mines[index].Status
	if current == status {
		return nil
	}
	if !(current == StatusActive && status == StatusSuspended ||
		current == StatusSuspended && status == StatusActive) {
		return ErrBadTransition
	}
	r.mines[index].Status = status
	return r.save()
}
