package messaging

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"
)

func TypeHuman(
	el *rod.Element,
	text string,
	minDelay int,
	maxDelay int,
) {
	rand.Seed(time.Now().UnixNano())

	for _, ch := range text {
		el.MustInput(string(ch))		// Type one character at a time

		// Random delay between keystrokes
		delay := rand.Intn(maxDelay-minDelay+1) + minDelay
		time.Sleep(time.Duration(delay) * time.Millisecond)
	}
}