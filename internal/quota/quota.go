// Package quota bounds how many people may stay underground per mining area.
// Every entry writes through the ledger before the location data is stored so
// an over-quota record never lands on disk.
package quota

import (
	"errors"
)

// Sentinel errors returned by the quota ledger.
var (
	ErrNotFound   = errors.New("quota: quota record not found")
	ErrQuotaFull  = errors.New("quota: entry quota exhausted")
	ErrBadRelease = errors.New("quota: cannot release more than used")
)

// Quota is the per-mine underground capacity ledger row.
type Quota struct {
	ID       string `json:"id"`
	MineID   string `json:"mine_id"`
	Capacity int    `json:"capacity"`
	Used     int    `json:"used"`
}
