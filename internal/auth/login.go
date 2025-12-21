package auth

import (
	"errors"
	"os"
	"strings"

	"github.com/go-rod/rod"
)

// Login performs LinkedIn login using env credentials
func Login(browser *rod.Browser) error {

	email := os.Getenv("LINKEDIN_EMAIL")
	password := os.Getenv("LINKEDIN_PASSWORD")

	if email == "" || password == "" {
		return errors.New("linkedin credentials not set in environment")
	}

	page := browser.MustPage("https://www.linkedin.com/login")
	page.MustWaitLoad()

	page.MustElement(`#username`).MustInput(email)
	page.MustElement(`#password`).MustInput(password)

	wait := page.MustWaitNavigation()
	page.MustElement(`button[type="submit"]`).MustClick()
	wait()

	page.MustWaitIdle()

	currentURL := page.MustInfo().URL

	// CAPTCHA / 2FA detection
	if strings.Contains(currentURL, "checkpoint") {
		return errors.New("security checkpoint / captcha detected")
	}

	// Login failure detection
	if strings.Contains(currentURL, "/login") {
		return errors.New("login failed - still on login page")
	}

	return nil
}