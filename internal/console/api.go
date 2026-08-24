// Package console exposes the MineSentry operator HTTP API and the four
// embedded front-end pages (areas, personnel, alarms, audit) backed by every
// subsystem.
package console

import (
	"encoding/json"
	"net/http"
	"time"

	"minesentry/internal/alarm"
	"minesentry/internal/audit"
	"minesentry/internal/gas"
	"minesentry/internal/gate"
	"minesentry/internal/mine"
	"minesentry/internal/ns"
	"minesentry/internal/personnel"
	"minesentry/internal/quota"
	"minesentry/internal/report"
	"minesentry/internal/siren"
)

// Deps carries every subsystem the console wires together.
type Deps struct {
	NS           *ns.Registry
	Mines        *mine.Registry
	Monitors     *mine.MonitorRegistry
	Persons      *personnel.Registry
	States       *personnel.StateService
	Appender     *personnel.Appender
	Exits        *personnel.ExitService
	Acks         *personnel.AckService
	Cursors      *personnel.CursorService
	Sensors      *gas.SensorRegistry
	Sampler      *gas.Sampler
	Records      *gas.RecordStore
	Rules        *gas.RuleService
	Gates        *gate.Registry
	Uploader     *gate.Uploader
	AlarmService *alarm.Service
	Checker      *alarm.Checker
	Sirens       *siren.Service
	SirenDevices *siren.DeviceRegistry
	Reports      *report.ReportRegistry
	Builder      *report.Builder
	Windows      *report.WindowService
	Summaries    *report.Summarizer
	Files        *report.FileWriter
	Quotas       *quota.Ledger
	Audit        *audit.Recorder
	Clock        func() time.Time
}

// Server is the console HTTP server.
type Server struct {
	deps     Deps
	router   http.Handler
	snapshot map[string]string
}

// New builds the console handler and captures the personnel presence
// snapshot used by the dashboard pages.
func New(deps Deps) http.Handler {
	if deps.Clock == nil {
		deps.Clock = time.Now
	}
	s := &Server{deps: deps}
	s.snapshot = deps.States.Snapshot()
	s.routes()
	return s.router
}

func (s *Server) now() time.Time {
	return s.deps.Clock().UTC()
}

// handleListPersons serves the personnel roster with the live presence state
// of every miner.
func (s *Server) handleListPersons(w http.ResponseWriter, r *http.Request) {
	mineID := r.URL.Query().Get("mine_id")
	var persons []personnel.Person
	if mineID == "" {
		persons = s.deps.Persons.List()
	} else {
		persons = s.deps.Persons.ListByMine(mineID)
	}
	states := make([]personnel.PersonState, 0, len(persons))
	for _, person := range persons {
		state, ok := s.snapshot[person.ID]
		if !ok {
			state = personnel.StateSurface
		}
		states = append(states, personnel.PersonState{Person: person, State: state})
	}
	s.writeJSON(w, http.StatusOK, states)
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *Server) readJSON(w http.ResponseWriter, r *http.Request, value any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	return decoder.Decode(value)
}

func (s *Server) writeError(w http.ResponseWriter, status int, err error) {
	s.writeJSON(w, status, map[string]string{"error": err.Error()})
}
