package messaging

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
)

// TypeHuman simulates human typing with variable speed and occasional typos
func TypeHuman(
	el *rod.Element,
	text string,
	minDelay int,
	maxDelay int,
) {
	rand.Seed(time.Now().UnixNano())

	// Probability of making a typo (e.g., 5%)
	typoRate := 0.05

	for i := 0; i < len(text); i++ {
		char := string(text[i])

		// 1. Simulate Typo
		if rand.Float64() < typoRate {
			// Type a random wrong character
			wrongChar := string(rune('a' + rand.Intn(26)))
			_ = el.Input(wrongChar)
			randomSleep(minDelay, maxDelay)

			// Realize mistake (short pause)
			time.Sleep(time.Duration(rand.Intn(300)+200) * time.Millisecond)

			// Backspace
			_ = el.Input(input.Backspace)
			randomSleep(minDelay, maxDelay)
		}

		// 2. Type correct character
		_ = el.Input(char)

		// 3. Random delay
		randomSleep(minDelay, maxDelay)
	}
}

func randomSleep(min, max int) {
	delay := rand.Intn(max-min+1) + min
	time.Sleep(time.Duration(delay) * time.Millisecond)
}
