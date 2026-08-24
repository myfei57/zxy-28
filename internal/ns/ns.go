// Package ns models mine namespaces: a namespace groups mining areas that
// belong to the same mine enterprise and scopes every other registry.
package ns

import (
	"errors"
	"time"
)

// ErrDuplicateCode is returned when a namespace code is already registered.
var ErrDuplicateCode = errors.New("ns: duplicate namespace code")

// Namespace identifies one mine enterprise namespace.
type Namespace struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}
