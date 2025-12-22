package messaging

import (
	"time"

	"github.com/go-rod/rod"

	"linkedin-automation/internal/config"
)

// SendMessage sends OR simulates a LinkedIn message based on dryRun flag
func SendMessage(
	page *rod.Page,
	profileURL string,
	message string,
	dryRun bool,
	typing config.TypingConfig,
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

	// Type message
	box := page.MustElement(`div[role="textbox"]`)

	if typing.Enabled {
		TypeHuman(
			box,
			message,
			typing.MinDelayMs,
			typing.MinDelayMs,
		)
	} else {
		box.MustInput(message)
	}

	// Send message
	sendBtn := page.MustElement(`button[type="submit"]`)
	sendBtn.MustClick()
	time.Sleep(2 * time.Second)

	return nil
}