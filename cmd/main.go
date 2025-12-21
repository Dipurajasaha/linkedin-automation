package main

import (
	"linkedin-automation/internal/auth"
	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/config"
	"linkedin-automation/internal/logger"
	"linkedin-automation/internal/search"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {

	_ = godotenv.Load() // load .env if present

	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		panic(err)
	}

	if err := logger.Init(cfg.Logging.Mode); err != nil {
		panic(err)
	}

	b, err := browser.LaunchBrowser()
	if err != nil {
		logger.Logger.Fatal("Failed to launch browser", zap.Error(err))
	}

	logger.Logger.Info("Attempting LinkedIn login")

	if err := auth.Login(b); err != nil {
		logger.Logger.Warn("Login incomplete", zap.Error(err))
	}

	logger.Logger.Info("Starting LinkedIn search")

	page, err := search.RunSearch(b, cfg.Search.Keywords, cfg.Search.Locations)
	if err != nil {
		logger.Logger.Fatal("Search Failed", zap.Error(err))
	}

	profiles, err := search.ExtractProfiles(page)
	if err != nil {
		logger.Logger.Fatal("Profile Extraction Failed", zap.Error(err))
	}

	logger.Logger.Info("Profiles extracted", zap.Int("count", len(profiles)))

	for _, p := range profiles {
		logger.Logger.Debug("Profile found", zap.String("url", p))
	}

	select {}
}
