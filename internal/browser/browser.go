package browser

import (
	"os"

	"linkedin-automation/internal/config"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

func LaunchBrowser(cfg config.BrowserConfig) (*rod.Browser, error) {

	// Handle session persistence
	userDataDir := "chrome-data"
	if !cfg.PersistSession {
		// If not persisting, remove the directory to start fresh
		_ = os.RemoveAll(userDataDir)
	}

	// Configure launcher
	l := launcher.New().
		Headless(cfg.Headless).
		Set("disable-blink-features", "AutomationControlled").
		Set("disable-infobars", "1").
		Set("start-maximized", "1").
		UserDataDir(userDataDir) // Persist session

	// Explicit Chrome path (Windows)
	if cfg.ChromePath != "" {
		l.Bin(cfg.ChromePath)
	}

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
