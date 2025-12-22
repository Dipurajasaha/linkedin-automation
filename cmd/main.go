package main

import (
	"strings"

	"linkedin-automation/internal/auth"
	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/config"
	"linkedin-automation/internal/logger"
	"linkedin-automation/internal/search"
	"linkedin-automation/internal/storage"
	"linkedin-automation/internal/messaging"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {

	// Load environment variables (.env is NOT committed)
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
	b, err := browser.LaunchBrowser()
	if err != nil {
		logger.Logger.Fatal("Failed to launch browser", zap.Error(err))
	}
	defer b.Close()

	// -------------------------------
	// Perform LinkedIn authentication
	// -------------------------------
	logger.Logger.Info("Attempting LinkedIn login")
	if err := auth.Login(b); err != nil {
		logger.Logger.Warn("Login incomplete", zap.Error(err))
	}

	// -------------------------------
	// Create ONE reusable page
	// (important: prevents new tabs)
	// -------------------------------
	page := b.MustPage("")
	defer page.Close()

	// -------------------------------
	// Search & pagination (URL-based)
	// -------------------------------
	logger.Logger.Info("Starting LinkedIn search with URL pagination")

	profiles, err := search.PaginateByURL(
		page,
		cfg.Search.Keywords,
		cfg.Search.Locations,
		5, // safety cap on pages
	)
	if err != nil {
		logger.Logger.Fatal("Pagination failed", zap.Error(err))
	}

	logger.Logger.Info(
		"Total profiles collected",
		zap.Int("count", len(profiles)),
	)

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

	logger.Logger.Info(
		"New accepted connections detected",
		zap.Int("count", newAccepted),
	)

	// -------------------------------
	// Send messages to new connections
	// -------------------------------
	tpl := "Hello {{name}}, thank you for connecting!"

	logger.Logger.Info(
		"Starting messaging phase",
		zap.Bool("dry_run", cfg.Messaging.DryRun),
	)

	sent := 0
	for _, url := range newlyAccepted {
		// enforce one-time send
		done, err := store.MessageSent(url)
		if err != nil || done {
			continue
		}

		// basic name inference (safe fallback)
		parts := strings.Split(strings.Trim(url, "/"), "/")
		name := "there" // 🔹 default fallback
		if len(parts) > 0 {
			name = parts[len(parts)-1]
		}

		msg := messaging.RenderTemplate(
			tpl,
			map[string]string{"name": name},
		)

		// Dry-run safe send
		if err := messaging.SendMessage(
			page, 
			url, 
			msg, 
			cfg.Messaging.DryRun,
			cfg.Typing,
		); err != nil {
			continue
		}

		// Persist intent (even in dry-run, for traceability)
		_= store.SaveMessage(url,msg)
		sent++
	}

	logger.Logger.Info(
		"Messaging completed",
		zap.Int("messages_processed", sent),
		zap.Bool("dry_run", cfg.Messaging.DryRun),
	)
}