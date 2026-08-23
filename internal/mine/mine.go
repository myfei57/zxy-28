// Package mine models mining areas (采区), their monitor points and the
// active/suspended lifecycle that gates sampling and personnel movement.
package mine

import (
	"errors"
	"time"
)

// Mine lifecycle states.
const (
	StatusActive    = "active"
	StatusSuspended = "suspended"
)

// Errors raised by the mine registry.
var (
	ErrDuplicateCode = errors.New("mine: duplicate mine code")
	ErrNotFound      = errors.New("mine: mine not found")
	ErrBadTransition = errors.New("mine: invalid status transition")
)

// Mine is one mining area inside a namespace.
type Mine struct {
	ID          string    `json:"id"`
	NamespaceID string    `json:"namespace_id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Status      string    `json:"status"`
	Capacity    int       `json:"capacity"`
	CreatedAt   time.Time `json:"created_at"`
}
