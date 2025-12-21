package logger

import (
	"go.uber.org/zap"
)

// Logger is a global structured logger
var Logger *zap.Logger

// Init initializes the logger
// mode can be "dev" or "prod"
func Init(mode string) error {

	var err error

	if mode == "prod" {
		// Production logger: JSON, optimized, minimal noise
		Logger, err = zap.NewProduction()
	} else {
		// Development logger: human-readable, more verbose
		Logger, err = zap.NewDevelopment()
	}

	if err != nil {
		return err
	}

	return nil
}
