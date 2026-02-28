package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all configuration for the user-service.
type Config struct {
	Port        int
	DatabaseURL string
	DBHost      string
	DBPort      int
	DBUser      string
	DBPassword  string
	DBName      string
	DBSSLMode   string
	AuthSvcURL  string
	Environment string
	LogLevel    string
}

// Load reads configuration from environment variables.
func Load() *Config {
	port, _ := strconv.Atoi(getEnv("PORT", "3002"))
	dbPort, _ := strconv.Atoi(getEnv("DB_PORT", "5432"))

	cfg := &Config{
		Port:        port,
		DBHost:      getEnv("DB_HOST", "localhost"),
		DBPort:      dbPort,
		DBUser:      getEnv("DB_USER", "postgres"),
		DBPassword:  getEnv("DB_PASSWORD", "postgres"),
		DBName:      getEnv("DB_NAME", "almizan_users"),
		DBSSLMode:   getEnv("DB_SSLMODE", "disable"),
		AuthSvcURL:  getEnv("AUTH_SERVICE_URL", "http://localhost:3001"),
		Environment: getEnv("ENVIRONMENT", "development"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
	}

	cfg.DatabaseURL = fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)

	return cfg
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
