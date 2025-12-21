package main

import (
	"fmt"
	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/config"
	"linkedin-automation/internal/logger"

	"go.uber.org/zap"
)

func main() {

	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		panic(err)
	}

	if err := logger.Init(cfg.Logging.Mode); err != nil {
		panic(err)
	}

	logger.Logger.Info("Configuration and logger initialized")

	b, err := browser.LaunchBrowser()
	if err != nil {
		logger.Logger.Fatal("Failed to launch browser", zap.Error(err))
	}

	fmt.Println("hello")
	_ = b

	select {}
}