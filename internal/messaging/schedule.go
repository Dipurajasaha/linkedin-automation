package messaging

import (
	"time"
)

func WithinWorkingHiours(startHour, endHour int) bool {
	h := time.Now().Hour()
	return h >= startHour && h < endHour
}
