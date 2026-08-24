package personnel

import (
	"time"

	"minesentry/internal/audit"
	"minesentry/internal/quota"
)

// ExitService handles leaving the mine: the exit location must be durable
// before the presence state and quota are released.
type ExitService struct {
	appender *Appender
	state    *StateService
	quota    *quota.Ledger
	audit    *audit.Recorder
	people   *Registry
}

// NewExitService wires the exit path.
func NewExitService(
	appender *Appender,
	state *StateService,
	quotas *quota.Ledger,
	recorder *audit.Recorder,
	people *Registry,
) *ExitService {
	return &ExitService{appender: appender, state: state, quota: quotas, audit: recorder, people: people}
}

// Exit records the exit location, moves the miner to surface and releases the
// underground slot.
func (e *ExitService) Exit(personID string, at time.Time) (Location, error) {
	person, ok := e.people.Get(personID)
	if !ok {
		return Location{}, ErrPersonNotFound
	}
	loc, err := e.appender.writeLoc(person, at, "井口", audit.KindExit)
	if err != nil {
		return loc, err
	}
	if err := e.state.Exit(personID); err != nil {
		return loc, err
	}
	if err := e.quota.Release(person.MineID, 1); err != nil {
		return loc, err
	}
	return loc, nil
}
