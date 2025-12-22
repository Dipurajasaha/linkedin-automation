package messaging

import (
	"time"

	"github.com/go-rod/rod"
)

// SendMessage sends OR simulates a LinkedIn message based on dryRun flag
func SendMessage(
	page *rod.Page,
	profileURL string,
	message string,
	dryRun bool,
) error {

	// Navigate to profile
	page.MustNavigate(profileURL)
	time.Sleep(3 * time.Second)

	if dryRun {
		// DRY-RUN: do NOT interact with UI
		return nil
	}

	// Open message dialog
	btn := page.MustElement(`button[aria-label^="Message"]`)
	btn.MustClick()
	time.Sleep(2 * time.Second)

	// Type message (no typing simulation yet)
	box := page.MustElement(`div[role="textbox"]`)
	box.MustInput(message)

	// Send message
	sendBtn := page.MustElement(`button[type="submit"]`)
	sendBtn.MustClick()
	time.Sleep(2 * time.Second)

	return nil
}