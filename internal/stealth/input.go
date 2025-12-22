package stealth

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"
)

// RandomScroll performs a human-like scroll
func RandomScroll(page *rod.Page) {
	rand.Seed(time.Now().UnixNano())

	// Scroll down a bit
	steps := rand.Intn(5) + 3
	for i := 0; i < steps; i++ {
		// Random scroll amount
		deltaY := rand.Intn(100) + 50

		// Use mouse wheel
		_ = page.Mouse.Scroll(0, float64(deltaY), 0)

		// Random sleep between steps
		time.Sleep(time.Duration(rand.Intn(100)+50) * time.Millisecond)
	}

	// Occasional scroll back up (20% chance)
	if rand.Float64() < 0.2 {
		time.Sleep(500 * time.Millisecond)
		_ = page.Mouse.Scroll(0, -100, 0)
	}
}

// RandomMouseMove moves the mouse to a random position on the screen
func RandomMouseMove(page *rod.Page) {
	rand.Seed(time.Now().UnixNano())

	// Get viewport size (approximate)
	width := 1920
	height := 1080

	x := float64(rand.Intn(width))
	y := float64(rand.Intn(height))

	// Move mouse
	_ = page.Mouse.Move(x, y, 10) // 10 steps for smooth movement
}

// RandomHover hovers over a random element (if found)
func RandomHover(page *rod.Page) {
	// Try to find some common elements
	elements, err := page.Elements("a, button, input")
	if err != nil || len(elements) == 0 {
		return
	}

	// Pick a random one
	el := elements[rand.Intn(len(elements))]

	// Hover
	_ = el.Hover()
	time.Sleep(time.Duration(rand.Intn(500)+200) * time.Millisecond)
}
