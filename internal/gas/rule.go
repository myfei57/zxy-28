package gas

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"minesentry/internal/store"
)

const ruleFile = "rules.json"

// ErrNoRule is returned when no effective rule exists for a sensor kind.
var ErrNoRule = errors.New("gas: no effective rule")

// Rule is one published threshold version for a sensor kind in a mining area.
type Rule struct {
	ID          string    `json:"id"`
	MineID      string    `json:"mine_id"`
	Kind        string    `json:"kind"`
	Threshold   float64   `json:"threshold"`
	Version     int       `json:"version"`
	PublishedAt time.Time `json:"published_at"`
	Effective   bool      `json:"effective"`
}

// RuleService keeps the published threshold rules durable. Evaluations must
// always read the currently effective version.
type RuleService struct {
	store ruleStore
	rules []Rule
}

// ruleStore narrows FileStore to rule operations.
type ruleStore interface {
	ReadJSON(rel string, v any) error
	WriteJSON(rel string, v any) error
}

// NewRuleService loads or creates the rule service.
func NewRuleService(root string) (*RuleService, error) {
	fs := newRuleFileStore(root)
	if err := fs.EnsureDir("."); err != nil {
		return nil, err
	}
	s := &RuleService{store: fs}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

// Publish retires the old threshold and activates a new version.
func (s *RuleService) Publish(mineID, kind string, threshold float64) (Rule, error) {
	version := 1
	for _, rule := range s.rules {
		if rule.MineID == mineID && rule.Kind == kind && rule.Version >= version {
			version = rule.Version + 1
		}
	}
	for i := range s.rules {
		if s.rules[i].MineID == mineID && s.rules[i].Kind == kind {
			s.rules[i].Effective = false
		}
	}
	rule := Rule{
		ID:          uuid.NewString(),
		MineID:      mineID,
		Kind:        kind,
		Threshold:   threshold,
		Version:     version,
		PublishedAt: time.Now().UTC(),
		Effective:   true,
	}
	s.rules = append(s.rules, rule)
	if err := s.save(); err != nil {
		return Rule{}, err
	}
	return rule, nil
}

// Current returns the live effective rule for a mining area and sensor kind.
func (s *RuleService) Current(mineID, kind string) (Rule, bool) {
	for i := len(s.rules) - 1; i >= 0; i-- {
		rule := s.rules[i]
		if rule.MineID == mineID && rule.Kind == kind && rule.Effective {
			return rule, true
		}
	}
	return Rule{}, false
}

// List returns every published rule of a mining area, newest first.
func (s *RuleService) List(mineID string) []Rule {
	var out []Rule
	for i := len(s.rules) - 1; i >= 0; i-- {
		if s.rules[i].MineID == mineID {
			out = append(out, s.rules[i])
		}
	}
	return out
}

// All returns every published rule, newest first.
func (s *RuleService) All() []Rule {
	out := make([]Rule, len(s.rules))
	for i := range s.rules {
		out[len(s.rules)-1-i] = s.rules[i]
	}
	return out
}

// Count reports how many rules exist.
func (s *RuleService) Count() int {
	return len(s.rules)
}

func (s *RuleService) load() error {
	var rows []Rule
	err := s.store.ReadJSON(ruleFile, &rows)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	s.rules = rows
	return nil
}

func (s *RuleService) save() error {
	return s.store.WriteJSON(ruleFile, s.rules)
}
