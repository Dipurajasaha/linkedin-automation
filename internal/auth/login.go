package auth

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/stealth"
)

// Login performs LinkedIn login using env credentials
func Login(browser *rod.Browser) error {

	email := os.Getenv("LINKEDIN_EMAIL")
	password := os.Getenv("LINKEDIN_PASSWORD")

	if email == "" || password == "" {
		return errors.New("linkedin credentials not set in environment")
	}

	// Create page with stealth
	page := stealth.MustPage(browser)
	defer page.Close() // Ensure this page is closed after login check

	// Navigate to login
	page.MustNavigate("https://www.linkedin.com/login")
	page.MustWaitLoad()

	// Check if already logged in (redirected to feed)
	if strings.Contains(page.MustInfo().URL, "/feed") {
		// cleanupMessagingWindows(page) // Removed local implementation
		return nil
	}

	// Type with random delays
	time.Sleep(2 * time.Second)
	page.MustElement(`#username`).MustInput(email)

	time.Sleep(1 * time.Second)
	page.MustElement(`#password`).MustInput(password)

	time.Sleep(1 * time.Second)
	wait := page.MustWaitNavigation()
	page.MustElement(`button[type="submit"]`).MustClick()
	wait()

	page.MustWaitIdle()

	currentURL := page.MustInfo().URL

	// CAPTCHA / 2FA detection
	if strings.Contains(currentURL, "checkpoint") || strings.Contains(currentURL, "challenge") {
		fmt.Println("⚠️  Security checkpoint detected! Please solve the CAPTCHA in the browser manually.")
		fmt.Println("Press 'Enter' here in the terminal once you have solved it and are on the LinkedIn feed...")
		bufio.NewReader(os.Stdin).ReadString('\n')

		// Refresh URL info
		currentURL = page.MustInfo().URL
	}

	// Login failure detection
	if strings.Contains(currentURL, "/login") {
		return errors.New("login failed - still on login page")
	}

	// cleanupMessagingWindows(page) // Removed local implementation
	return nil
}
