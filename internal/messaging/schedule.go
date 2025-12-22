package messaging

import (
	"time"
)

// WithinWorkingHours checks if current time is within allowed range
func WithinWorkingHours(startHour, endHour int) bool {
	h := time.Now().Hour()
	return h >= startHour && h < endHour
}
