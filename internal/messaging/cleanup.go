package messaging

import (
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"

	"linkedin-automation/internal/logger"
)

// CloseAllChatWindows attempts to close all open messaging bubbles
func CloseAllChatWindows(page *rod.Page) {
	logger.Logger.Info("Attempting to close chat windows...")
	time.Sleep(500 * time.Millisecond) // Wait for UI to settle

	// Try to close all open messaging bubbles
	// We loop a few times to ensure we catch them all
	for i := 0; i < 3; i++ {
		clicked := false

		// 1. Try standard selectors
		// Added: button containing SVG with data-test-icon="close-small"
		closeBtns, _ := page.Timeout(2 * time.Second).Elements(`
			button.msg-overlay-bubble-header__control--close-btn, 
			button[aria-label^="Close"], 
			button[data-control-name="overlay.close_conversation_window"],
			button:has(svg[data-test-icon="close-small"])
		`)

		for _, btn := range closeBtns {
			if visible, _ := btn.Visible(); visible {
				logger.Logger.Debug("Found close button via selector, clicking...")
				_ = btn.Click(proto.InputMouseButtonLeft, 1)
				clicked = true
				time.Sleep(300 * time.Millisecond)
			}
		}

		// 2. JS Fallback: Find headers and click the close button (usually the last one)
		// We also look for the specific SVG icon path if possible
		if !clicked {
			logger.Logger.Debug("Selectors failed, trying JS fallback...")
			_, _ = page.Eval(`() => {
				// Strategy A: Find headers and click the last button
				const headers = document.querySelectorAll('.msg-overlay-bubble-header');
				headers.forEach(header => {
					const btns = header.querySelectorAll('button');
					if (btns.length > 0) {
						// The close button is usually the last one
						const lastBtn = btns[btns.length - 1];
						lastBtn.click();
					}
				});

				// Strategy B: Find any SVG with "close" in its data-test-icon attribute
				const closeIcons = document.querySelectorAll('svg[data-test-icon*="close"]');
				closeIcons.forEach(icon => {
					const btn = icon.closest('button');
					if (btn) btn.click();
				});
			}`)
		}

		// 3. Minimize Fallback: If close fails, try to minimize
		if !clicked {
			logger.Logger.Debug("Close failed, trying to minimize...")
			minimizeBtns, _ := page.Timeout(1 * time.Second).Elements(`
				button[data-control-name="overlay.minimize_conversation_window"],
				button:has(svg[data-test-icon="chevron-down-small"])
			`)
			for _, btn := range minimizeBtns {
				if visible, _ := btn.Visible(); visible {
					_ = btn.Click(proto.InputMouseButtonLeft, 1)
					clicked = true // effectively "closed" for our purposes
					time.Sleep(300 * time.Millisecond)
				}
			}
		}

		// 4. Escape key as a final resort
		if !clicked {
			logger.Logger.Debug("Using Escape key...")
			_ = page.Keyboard.Press(input.Escape)
		}

		time.Sleep(500 * time.Millisecond)
	}
}

