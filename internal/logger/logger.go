package logger

import (
	"go.uber.org/zap"
)

func New(environment string) (*zap.Logger, error) {
	// Use human-readable logs locally and structured JSON logs in production.
	if environment == "production" {
		return zap.NewProduction()
	}
	return zap.NewDevelopment()
}
