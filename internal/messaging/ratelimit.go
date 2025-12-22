package messaging

import (
	"time"
)

type RateLimiter struct {
	hourCount int
	dayCount int
	lastHour int
	lastDay int
}

func NewRateLimiter() *RateLimiter {
	now := time.Now()
	return &RateLimiter{
		lastHour: now.Hour(),
		lastDay: now.Day(),
	}
}

func (r *RateLimiter) Allow(maxPerHour, maxPerDay int) bool {
	now := time.Now()

	// reset hourly counter
	if now.Hour() != r.lastHour {
		r.hourCount = 0
		r.lastHour = now.Hour()
	}

	// reset daily counter
	if now.Day() != r.lastDay {
		r.dayCount = 0
		r.lastDay = now.Day()
	}

	// check limits
	if r.hourCount >= maxPerHour || r.dayCount >= maxPerDay {
		return false
	}

	r.hourCount++
	r.dayCount++
	return true
}