package personnel

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"minesentry/internal/audit"
	"minesentry/internal/quota"
	"minesentry/internal/store"
)

const locationFile = "locations.jsonl"

// Appender durably stores locations. The ordering inside writeLoc is the
// safety invariant: location durable -> cursor advance -> audit success.
type Appender struct {
	locations *store.FileStore
	people    *Registry
	cursor    *CursorService
	quota     *quota.Ledger
	audit     *audit.Recorder
	state     *StateService
}

// NewAppender builds the location appender with its dependencies.
func NewAppender(
	locationRoot string,
	people *Registry,
	cursor *CursorService,
	quotas *quota.Ledger,
	recorder *audit.Recorder,
) (*Appender, error) {
	locations := store.New(locationRoot)
	if err := locations.EnsureDir("."); err != nil {
		return nil, err
	}
	return &Appender{locations: locations, people: people, cursor: cursor, quota: quotas, audit: recorder}, nil
}

// SetState wires the presence state service used by the entry path.
func (a *Appender) SetState(states *StateService) {
	a.state = states
}

// Locate records one underground position for a miner.
func (a *Appender) Locate(personID string, at time.Time, zone string) (Location, error) {
	person, ok := a.people.Get(personID)
	if !ok {
		return Location{}, ErrPersonNotFound
	}
	if err := a.quota.Check(person.MineID); err != nil {
		return Location{}, err
	}
	return a.writeLoc(person, at, zone, audit.KindLocation)
}

// AppendEntry rejects over-capacity entries up front, records the entry
// location, then reserves a quota slot and flips the miner to underground only
// after the location is durable. The capacity check runs before the location
// write so an over-quota record never lands on disk.
func (a *Appender) AppendEntry(personID string, at time.Time) (Location, error) {
	person, ok := a.people.Get(personID)
	if !ok {
		return Location{}, ErrPersonNotFound
	}
	if err := a.quota.Check(person.MineID); err != nil {
		return Location{}, err
	}
	loc, err := a.writeLoc(person, at, "井口", audit.KindEntry)
	if err != nil {
		return Location{}, err
	}
	if err := a.quota.AddUsed(person.MineID, 1); err != nil {
		return Location{}, err
	}
	if err := a.state.Enter(personID); err != nil {
		return Location{}, err
	}
	return loc, nil
}

// writeLoc persists one location, then advances the cursor and finally
// records the audit success event.
func (a *Appender) writeLoc(person Person, at time.Time, zone, kind string) (Location, error) {
	seq, err := a.cursor.Next(person.ID)
	if err != nil {
		return Location{}, err
	}
	loc := Location{
		ID:       uuid.NewString(),
		PersonID: person.ID,
		Seq:      seq,
		At:       at.UTC(),
		Zone:     zone,
	}
	line, err := json.Marshal(loc)
	if err != nil {
		return Location{}, err
	}
	if err := a.locations.AppendLine(locationFile, string(line)); err != nil {
		return Location{}, err
	}
	if err := a.cursor.Advance(person.ID, seq); err != nil {
		return Location{}, err
	}
	if err := a.audit.Record(kind, person.ID, true, zone); err != nil {
		return Location{}, err
	}
	return loc, nil
}

// List returns every durable location of a miner in sequence order.
func (a *Appender) List(personID string) []Location {
	lines, err := a.locations.ReadLines(locationFile)
	if err != nil {
		return nil
	}
	var out []Location
	for _, line := range lines {
		var loc Location
		if json.Unmarshal([]byte(line), &loc) == nil && loc.PersonID == personID {
			out = append(out, loc)
		}
	}
	return out
}

// Count reports how many locations are stored.
func (a *Appender) Count() int {
	lines, err := a.locations.ReadLines(locationFile)
	if err != nil {
		return 0
	}
	return len(lines)
}

// SetQuota caps the location storage bytes (storage admin endpoint).
func (a *Appender) SetQuota(n int) {
	a.locations.SetQuota(n)
}
