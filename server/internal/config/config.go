package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/adrg/xdg"
	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
type Config struct {
	Port           int
	DatabaseURL    string
	CORSOrigins    []string
	LogLevel       string
	StaticDir      string
	DatabaseDriver string

	// Tauri mode settings
	TauriMode      bool   // Running inside Tauri app (TAURI=true)
	TauriSecret    string // Shared secret for Tauri auth (XPROJECT_SECRET)
	StdinKeepalive bool   // Exit when stdin is closed (STDIN_KEEPALIVE=true)
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	_ = godotenv.Load()

	port, err := strconv.Atoi(getEnv("PORT", "8080"))
	if err != nil {
		return nil, fmt.Errorf("invalid PORT: %w", err)
	}

	driver := getEnv("DATABASE_DRIVER", "sqlite")
	// Default to XDG_DATA_HOME/xproject/xproject.db for Tauri mode compatibility
	defaultDSN := filepath.Join(xdg.DataHome, "xproject", "xproject.db")

	corsOrigins := defaultCORSOrigins()
	if origins := os.Getenv("CORS_ORIGINS"); origins != "" {
		corsOrigins = strings.Split(origins, ",")
	}

	tauriMode := parseBool(getEnv("TAURI", "false"))
	tauriSecret := getEnv("XPROJECT_SECRET", "")

	if tauriMode && tauriSecret == "" {
		return nil, fmt.Errorf("XPROJECT_SECRET is required when TAURI=true")
	}

	return &Config{
		Port:           port,
		DatabaseURL:    getEnv("DATABASE_DSN", defaultDSN),
		DatabaseDriver: driver,
		CORSOrigins:    corsOrigins,
		LogLevel:       getEnv("LOG_LEVEL", "info"),
		StaticDir:      getEnv("STATIC_DIR", "static/dist"),
		TauriMode:      tauriMode,
		TauriSecret:    tauriSecret,
		StdinKeepalive: parseBool(getEnv("STDIN_KEEPALIVE", "false")),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseBool(s string) bool {
	b, _ := strconv.ParseBool(s)
	return b
}

func defaultCORSOrigins() []string {
	return []string{
		"http://localhost:3000",
		"http://localhost:5173",
		"http://tauri.localhost",
		"tauri://localhost",
	}
}
