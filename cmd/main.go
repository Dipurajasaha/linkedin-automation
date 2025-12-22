package main

import (
	"linkedin-automation/internal/auth"
	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/config"
	"linkedin-automation/internal/logger"
	"linkedin-automation/internal/search"
	"linkedin-automation/internal/storage"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {

	_ = godotenv.Load() // load .env if present

	// Load configuration
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		panic(err)
	}

	// Initialize logger
	if err := logger.Init(cfg.Logging.Mode); err != nil {
		panic(err)
	}

	// Launch browser
	b, err := browser.LaunchBrowser()
	if err != nil {
		logger.Logger.Fatal("Failed to launch browser", zap.Error(err))
	}
	defer b.Close()

	// Perform LinkedIn login
	logger.Logger.Info("Attempting LinkedIn login")
	if err := auth.Login(b); err != nil {
		logger.Logger.Warn("Login incomplete", zap.Error(err))
	}

	// Create ONE reusable page (IMPORTANT)
	page := b.MustPage("")
	defer page.Close()

	// URL-based pagination using SAME page
	logger.Logger.Info("Starting LinkedIn search with URL pagination")

	profiles, err := search.PaginateByURL(
		page,                  // reuse same page
		cfg.Search.Keywords,
		cfg.Search.Locations,
		5,                     // max pages
	)
	if err != nil {
		logger.Logger.Fatal("Pagination failed", zap.Error(err))
	}

	logger.Logger.Info(
		"Total profiles collected",
		zap.Int("count", len(profiles)),
	)

	store, err := storage.NewStore("data/profile.db")
	if err != nil {
		logger.Logger.Fatal("DB init failed", zap.Error(err))
	}

	saved := 0
	for _, p := range profiles {
		exists, err := store.ProfileExists(p)
		if err != nil {
			continue
		}

		if exists {
			continue
		}

		if err := store.SaveProfile(p); err == nil {
			saved ++
		}
	}

	logger.Logger.Info("New profiles saved", zap.Int("count", saved))
}
