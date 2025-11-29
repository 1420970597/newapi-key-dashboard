package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the dashboard
type Config struct {
	// New-API connection settings
	NewAPIURL     string
	AdminUsername string
	AdminPassword string

	// Cache settings
	CacheRefreshInterval time.Duration
	StatsTimeRange       int // hours

	// Server settings
	ServerPort int
	GinMode    string

	// Storage settings
	HistoryDBPath    string
	HistoryRetention int // days

	// Monitoring targets
	TargetGroups []string
}

// Load loads configuration from environment variables and .env file
func Load() (*Config, error) {
	// Load .env file if exists (ignore error if file doesn't exist)
	_ = godotenv.Load()

	return &Config{
		NewAPIURL:            getEnv("NEW_API_URL", "http://localhost:3000"),
		AdminUsername:        getEnv("NEW_API_ADMIN_USERNAME", ""),
		AdminPassword:        getEnv("NEW_API_ADMIN_PASSWORD", ""),
		CacheRefreshInterval: time.Duration(getEnvInt("CACHE_REFRESH_INTERVAL", 60)) * time.Second,
		StatsTimeRange:       getEnvInt("STATS_TIME_RANGE", 24),
		ServerPort:           getEnvInt("SERVER_PORT", 8080),
		GinMode:              getEnv("GIN_MODE", "release"),
		HistoryDBPath:        getEnv("HISTORY_DB_PATH", "./data/history.db"),
		HistoryRetention:     getEnvInt("HISTORY_RETENTION", 7),
		TargetGroups:         getEnvSlice("TARGET_GROUPS", []string{"claude-code-慢速", "claude-code-高速"}),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		parts := strings.Split(value, ",")
		result := make([]string, 0, len(parts))
		for _, part := range parts {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				result = append(result, trimmed)
			}
		}
		if len(result) > 0 {
			return result
		}
	}
	return defaultValue
}
