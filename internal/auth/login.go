package auth

import (
	"errors"
	"os"
	"strings"

	"github.com/go-rod/rod"
)

// login performs LinedIn login using env credentials
func Login(browser *rod.Browser) error {

	email := os.Getenv("LINKEDIN_EMAIL")
	password := os.Getenv("LINKEDIN_PASSWORD")

	if email == "" || password == "" {
		return errors.New("linkedin credentials not set in environment")
	}

	page := browser.MustPage("https://www.linkedin.com/login")

	page.MustElement(`#username`).MustInput(email)
	page.MustElement(`#password`).MustInput(password)
	page.MustElement(`button[type="submit"]`).MustClick()

	page.MustWaitLoad()

	// Basic checkpoint detection
	if strings.Contains(page.MustInfo().URL, "checkpoint") {
		return errors.New("security checkpoint / capture detected")
	}

	return nil
}