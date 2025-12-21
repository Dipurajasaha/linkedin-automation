package main

import (
	"linkedin-automation/internal/auth"
	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/config"
	"linkedin-automation/internal/logger"

	"go.uber.org/zap"
	"github.com/joho/godotenv"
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

	select {}
}
