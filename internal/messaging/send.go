package messaging

import (
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
	"go.uber.org/zap"

	"linkedin-automation/internal/config"
	"linkedin-automation/internal/logger"
)

// SendMessage opens LinkedIn message dialog and sends message reliably
func SendMessage(
	page *rod.Page,
	profileURL string,
	message string,
	dryRun bool,
	typing config.TypingConfig,
) (bool, error) {

	// -------------------------------
	// Step 0: Clean Slate (Handle Alerts & Popups)
	// -------------------------------

	// Force close any existing chat windows BEFORE navigating
	CloseAllChatWindows(page)

	// CRITICAL FIX: Spin up a goroutine to handle "Leave site?" alerts.
	// This listens for the NEXT dialog and accepts it (clicks "Leave").
	go func() {
		// We ignore errors here because if no dialog appears, that's good.
		_, _ = page.HandleDialog()
	}()

	// Also hit Escape to clear any lingering modals
	_ = page.Keyboard.Press(input.Escape)

	// -------------------------------
	// Step 1: Navigate to profile
	// -------------------------------
	// We use a longer timeout. If "Leave site" appears, the goroutine above handles it.
	if err := page.Timeout(20 * time.Second).Navigate(profileURL); err != nil {
		logger.Logger.Warn("Failed to navigate to profile", zap.Error(err))
		// If navigation failed, try to recover by reloading
		_ = page.Reload()
		return false, nil
	}

	time.Sleep(5 * time.Second) // Stability wait

	if dryRun {
		logger.Logger.Info("Dry-run enabled: navigation complete")
		return false, nil
	}

	// -------------------------------
	// Step 2: Find and click Message button
	// -------------------------------
	logger.Logger.Info("Searching for Message button...")

	// Selector: Look for button in main content specifically containing "Message" text
	const msgBtnSelector = `//main//button[descendant::text()[contains(., 'Message')]]`
	msgBtn, err := page.Timeout(5 * time.Second).ElementX(msgBtnSelector)

	if err != nil || msgBtn == nil {
		// Fallback: Standard aria-label
		msgBtn, err = page.Timeout(2 * time.Second).Element(`button[aria-label^="Message"]`)
	}

	if err != nil || msgBtn == nil {
		logger.Logger.Info("Message button not available (locked/disconnected)")
		return false, nil
	}

	if err := msgBtn.WaitVisible(); err != nil {
		logger.Logger.Warn("Message button found but not visible", zap.Error(err))
		return false, nil
	}
	_ = msgBtn.ScrollIntoView()
	time.Sleep(500 * time.Millisecond)

	// Click Message Button
	if err := msgBtn.Click(proto.InputMouseButtonLeft, 1); err != nil {
		logger.Logger.Debug("Native click failed, trying JS click", zap.Error(err))
		if _, jsErr := msgBtn.Eval("el => el.click()", nil); jsErr != nil {
			logger.Logger.Info("Message button click failed", zap.Error(jsErr))
			return false, nil
		}
	}

	logger.Logger.Info("Message button clicked")

	// -------------------------------
	// Step 3: Wait for message textbox
	// -------------------------------
	// Use a separate timeout for waiting, but get the element from the main page context
	// so it doesn't expire while we are typing.
	const boxSelector = `div[role="textbox"][contenteditable="true"]`

	// Wait for it to appear
	if _, err := page.Timeout(8 * time.Second).Element(boxSelector); err != nil {
		logger.Logger.Info("Message textbox did not appear")
		return false, nil
	}

	// Get the element without the short timeout
	box, err := page.Element(boxSelector)
	if err != nil || box == nil {
		logger.Logger.Warn("Message textbox found but could not be selected", zap.Error(err))
		return false, nil
	}

	// Ensure messaging window is closed when we are done (success or failure)
	defer func() {
		// SAFETY: Try to clear text box if it still exists and has content
		// This prevents "Leave site?" dialogs
		if box != nil {
			txt, _ := box.Text()
			if len(txt) > 0 {
				logger.Logger.Info("Clearing leftover text in message box...")
				_ = rod.Try(func() {
					_ = box.Timeout(2 * time.Second).SelectAllText()
					_ = page.Keyboard.Press(input.Backspace)
				})
				time.Sleep(500 * time.Millisecond)
			}
		}

		logger.Logger.Info("Closing messaging window...")

		// Use the robust shared function
		CloseAllChatWindows(page)
	}()

	// Focus
	if err := box.Click(proto.InputMouseButtonLeft, 1); err != nil {
		_ = box.Focus()
	}

	// -------------------------------
	// Step 4: Type message
	// -------------------------------
	logger.Logger.Info("Typing message...")
	if typing.Enabled {
		TypeHuman(box, message, typing.MinDelayMs, typing.MaxDelayMs)
	} else {
		if err := box.Input(message); err != nil {
			logger.Logger.Warn("Failed to input message", zap.Error(err))
			return false, err
		}
	}
	time.Sleep(1 * time.Second)

	// -------------------------------
	// Step 5: Send Message
	// -------------------------------
	var sendBtn *rod.Element

	// Selector: "Send" button
	sendBtn, err = page.Timeout(5 * time.Second).Element(`button[type="submit"]`)
	if err != nil {
		sendBtn, err = page.Timeout(2 * time.Second).ElementX(`//button[contains(., 'Send')]`)
	}

	if err != nil || sendBtn == nil {
		logger.Logger.Info("Send button not found")
		// FIX: Clear the text so we don't get stuck with "unsaved changes"
		_ = box.SelectAllText()
		_ = page.Keyboard.Press(input.Backspace)
		return false, nil
	}

	logger.Logger.Info("Clicking Send button")
	if err := sendBtn.Click(proto.InputMouseButtonLeft, 1); err != nil {
		if _, jsErr := sendBtn.Eval("el => el.click()"); jsErr != nil {
			logger.Logger.Warn("Failed to click Send", zap.Error(jsErr))

			// FIX: Clear text on failure to avoid "Leave site" popup
			_ = box.SelectAllText()
			_ = page.Keyboard.Press(input.Backspace)
			return false, nil
		}
	}

	// -------------------------------
	// Step 6: Verify & Cleanup
	// -------------------------------
	time.Sleep(4 * time.Second) // Increased wait time for network

	// Check if text is still there (Sent failed?)
	textRemaining, _ := box.Text()
	if len(textRemaining) > 5 {
		logger.Logger.Warn("Text still remains in box after sending. Clearing manually.")

		// Attempt to clear text safely
		// We use a short timeout context for these operations to prevent freezing
		_ = rod.Try(func() {
			_ = box.Timeout(2 * time.Second).SelectAllText()
			_ = page.Keyboard.Press(input.Backspace)
		})

		return false, nil // Return false so we don't mark as sent
	}

	logger.Logger.Info("Message sent successfully")
	time.Sleep(1 * time.Second)

	return true, nil
}
