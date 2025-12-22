package main

import (
	"strings"
	"time"

	"linkedin-automation/internal/auth"
	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/config"
	"linkedin-automation/internal/logger"
	"linkedin-automation/internal/messaging"
	"linkedin-automation/internal/search"
	"linkedin-automation/internal/stealth"
	"linkedin-automation/internal/storage"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {

	// Load environment variables
	_ = godotenv.Load()

	// -------------------------------
	// Load YAML configuration
	// -------------------------------
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		panic(err)
	}

	// -------------------------------
	// Initialize structured logger
	// -------------------------------
	if err := logger.Init(cfg.Logging.Mode); err != nil {
		panic(err)
	}

	// -------------------------------
	// Launch browser (single instance)
	// -------------------------------
	b, err := browser.LaunchBrowser(cfg.Browser)
	if err != nil {
		logger.Logger.Fatal("Failed to launch browser", zap.Error(err))
	}
	defer b.Close()

	// -------------------------------
	// Perform LinkedIn authentication
	// -------------------------------
	logger.Logger.Info("Attempting LinkedIn login")
	if err := auth.Login(b); err != nil {
		logger.Logger.Warn("Login check encountered issue", zap.Error(err))
	}

	// -------------------------------
	// Create ONE reusable page
	// -------------------------------
	page := b.MustPage("")
	defer page.Close()

	// Ensure clean slate at startup
	messaging.CloseAllChatWindows(page)

	// -------------------------------
	// Search & pagination (URL-based)
	// -------------------------------
	logger.Logger.Info("Starting LinkedIn search with URL pagination")

	profiles, err := search.PaginateByURL(
		page,
		cfg.Search.Keywords,
		cfg.Search.Locations,
		3, // safety cap on pages
	)
	if err != nil {
		logger.Logger.Fatal("Pagination failed", zap.Error(err))
	}

	if len(profiles) == 0 {
		logger.Logger.Warn("No profiles found. Check search criteria or selectors.")
	} else {
		logger.Logger.Info(
			"Total profiles collected",
			zap.Int("count", len(profiles)),
		)
	}

	// -------------------------------
	// Initialize SQLite storage
	// -------------------------------
	store, err := storage.NewStore("data/profiles.db")
	if err != nil {
		logger.Logger.Fatal("DB init failed", zap.Error(err))
	}

	// -------------------------------
	// Persist discovered profiles
	// -------------------------------
	saved := 0
	for _, p := range profiles {
		exists, err := store.ProfileExists(p)
		if err != nil || exists {
			continue
		}
		if err := store.SaveProfile(p); err == nil {
			saved++
		}
	}

	logger.Logger.Info("New profiles saved", zap.Int("count", saved))

	// -------------------------------
	// Detect accepted connections
	// -------------------------------
	accepted, err := messaging.DetectAcceptedConnections(page)
	if err != nil {
		logger.Logger.Warn("Failed to detect accepted connections", zap.Error(err))
	}

	newlyAccepted := []string{}
	newAccepted := 0
	for _, url := range accepted {
		exists, err := store.IsAccepted(url)
		if err != nil || exists {
			continue
		}
		if err := store.SaveAccepted(url); err == nil {
			newAccepted++
			newlyAccepted = append(newlyAccepted, url)
		}
	}

	if newAccepted == 0 {
		logger.Logger.Info("No new accepted connections to process.")
	} else {
		logger.Logger.Info(
			"New accepted connections detected",
			zap.Int("count", newAccepted),
		)
	}

	// -------------------------------
	// Send messages to new connections
	// -------------------------------
	if len(newlyAccepted) == 0 {
		logger.Logger.Info("Skipping messaging phase (no new connections).")
		return
	}

	tpl := "Hello {{name}}, thank you for connecting!, this is a automated message."

	logger.Logger.Info(
		"Starting messaging phase",
		zap.Bool("dry_run", cfg.Messaging.DryRun),
	)

	limiter := messaging.NewRateLimiter()
	sent := 0

	for _, url := range newlyAccepted {

		// Enforce working hours
		if !messaging.WithinWorkingHours(
			cfg.Schedule.StartHour,
			cfg.Schedule.EndHour,
		) {
			logger.Logger.Info("Outside working Hours, stopping messaging")
			break
		}

		// Enforce rate limits
		if !limiter.Allow(
			cfg.RateLimit.MaxPerHour,
			cfg.RateLimit.MaxPerDay,
		) {
			logger.Logger.Info("Rate limit reached, stopping messaging")
			break
		}

		// Enforce one-time send
		done, err := store.MessageSent(url)
		if err != nil || done {
			continue
		}

		// Name inference
		parts := strings.Split(strings.Trim(url, "/"), "/")
		name := "there"
		if len(parts) > 0 {
			rawSlug := parts[len(parts)-1]
			nameParts := strings.Split(rawSlug, "-")
			if len(nameParts) > 0 {
				name = strings.Title(nameParts[0])
			}
		}

		msg := messaging.RenderTemplate(
			tpl,
			map[string]string{"name": name},
		)

		// Send message
		sentOK, err := messaging.SendMessage(
			page,
			url,
			msg,
			cfg.Messaging.DryRun,
			cfg.Typing,
		)

		if err != nil {
			logger.Logger.Error("Error processing profile", zap.String("url", url), zap.Error(err))
			// If error occurred, continue to next but cooldown first
		}

		// If sent OK or failed, we proceed.
		// If sentOK is false, we don't mark as sent in DB.

		if sentOK {
			_ = store.SaveMessage(url, msg)
			sent++
		}

		// Delay before next person
		delay := time.Duration(cfg.RateLimit.CooldownSec) * time.Second
		logger.Logger.Info("Cooldown...", zap.Duration("wait", delay))

		// Perform random stealth actions during cooldown
		stealth.RandomMouseMove(page)
		time.Sleep(delay / 2)
		stealth.RandomScroll(page)
		time.Sleep(delay / 2)
	}

	logger.Logger.Info(
		"Messaging completed",
		zap.Int("messages_processed", sent),
		zap.Bool("dry_run", cfg.Messaging.DryRun),
	)
}
