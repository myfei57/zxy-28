package report

import "time"

// ShiftName maps a timestamp to the three-shift roster used by the mine:
// 早班 06:00-14:00, 中班 14:00-22:00, 晚班 22:00-06:00.
func ShiftName(at time.Time) string {
	hour := at.In(time.FixedZone("CST", 8*3600)).Hour()
	switch {
	case hour >= 6 && hour < 14:
		return "morning"
	case hour >= 14 && hour < 22:
		return "middle"
	default:
		return "night"
	}
}
