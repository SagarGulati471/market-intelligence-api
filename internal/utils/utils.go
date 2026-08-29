package utils

import (
	"log/slog"
	"os"

	"github.com/SagarGulati471/market-intelligence-api/internal/config"
)

// Load the environment configuration to a global config object.
type EnvConfig struct {
	LogLevel string
}

func InitializeLogger(envConfig EnvConfig) *slog.Logger {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	logger.Info("Logger is initialized with logLevel", "logLevel", envConfig.LogLevel)
	return logger
}

func LoadEnvConfig() EnvConfig {
	config.LoadEnvConfig()

	envConfig := EnvConfig{
		LogLevel: os.Getenv("LOG_LEVEL"),
	}
	return envConfig

}
