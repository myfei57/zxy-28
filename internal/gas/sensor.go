// Package gas models gas and dust sensors, their durable readings and the
// over-limit records that drive alarm evaluation.
package gas

import (
	"errors"
	"time"
)

// Sensor status values.
const (
	StatusNormal    = "normal"
	StatusOverLimit = "over-limit"
)

// Sensor kinds.
const (
	KindGas  = "gas"
	KindDust = "dust"
)

// Sentinel errors raised by the gas package.
var (
	ErrSensorNotFound = errors.New("gas: sensor not found")
	ErrDuplicateCode  = errors.New("gas: duplicate sensor code")
)

// Sensor is one installed gas or dust detector.
type Sensor struct {
	ID        string    `json:"id"`
	MineID    string    `json:"mine_id"`
	PointID   string    `json:"point_id"`
	Code      string    `json:"code"`
	Kind      string    `json:"kind"`
	Unit      string    `json:"unit"`
	Status    string    `json:"status"`
	SampleSeq int       `json:"sample_seq"`
	CreatedAt time.Time `json:"created_at"`
}
