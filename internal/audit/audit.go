// Package audit keeps the append-only event trail of sampling, location,
// entry, exit, alarm, ack and report activity used by the safety ledger.
package audit

import (
	"time"
)

// Event kinds recorded by MineSentry subsystems.
const (
	KindSample   = "sample"
	KindLocation = "location"
	KindEntry    = "entry"
	KindExit     = "exit"
	KindAlarm    = "alarm"
	KindReport   = "report"
	KindRule     = "rule"
	KindUpload   = "upload"
)

// AuditEvent is one immutable audit row.
type AuditEvent struct {
	ID     string    `json:"id"`
	Kind   string    `json:"kind"`
	RefID  string    `json:"ref_id"`
	At     time.Time `json:"at"`
	OK     bool      `json:"ok"`
	Detail string    `json:"detail"`
}
