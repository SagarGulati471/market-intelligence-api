package utils

import (
	"log/slog"
	"os"

	"github.com/SagarGulati471/market-intelligence-api/internal/config"
)

// Load the environment configuration to a global config object.
type EnvConfig struct {
	LogLevel   string
	DBHost     string
	DBUser     string
	DBPassword string
	DBName     string
	DBPort     string
	DBTIMEZONE string
}

func getEnv(key string, defaultValue string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultValue
}
func InitializeLogger(envConfig EnvConfig) *slog.Logger {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	logger.Info("Logger is initialized with logLevel", "logLevel", envConfig.LogLevel)
	return logger
}

func LoadEnvConfig() EnvConfig {
	config.LoadEnvConfig()

	envConfig := EnvConfig{
		LogLevel:   getEnv("LOG_LEVEL"),
		DBHost:     getEnv("DB_HOST"),
		DBUser:     getEnv("DB_USER"),
		DBPassword: getEnv("DB_PASSWORD"),
		DBName:     getEnv("DB_NAME"),
		DBPort:     getEnv("DB_PORT"),
		DBTIMEZONE: getEnv("DB_TIMEZONE"),
	}
	return envConfig

}
