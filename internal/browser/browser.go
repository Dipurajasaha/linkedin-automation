package browser

import (
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

func LaunchBrowser() (*rod.Browser, error) {

	// Configure launcher
	l := launcher.New().
		Headless(false).
		Set("disable-blink-features", "AutomationControlled").
		Set("disable-infobars", "1").
		Set("start-maximized", "1")

	// Explicit Chrome path (Windows)
	l.Bin("C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe")

	// Launch Chrome
	controlURL, err := l.Launch()
	if err != nil {
		return nil, err
	}

	// Connect to Chrome
	browser := rod.New().ControlURL(controlURL)
	if err := browser.Connect(); err != nil {
		return nil, err
	}

	return browser, nil
}
