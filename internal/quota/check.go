package quota

// Check verifies that a mining area still has underground capacity. It must
// run before any location write so an over-quota record is rejected up front.
func (l *Ledger) Check(mineID string) error {
	row, err := l.Load(mineID)
	if err != nil {
		return err
	}
	if row.Used >= row.Capacity {
		return ErrQuotaFull
	}
	return nil
}
