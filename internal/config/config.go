package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	GoogleClientID        string
	GoogleClientSecret    string
	GoogleCredentialsFile string
	GoogleTokenFile       string
	GoogleCalendarID      string
	GoogleRedirectURL     string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		GoogleClientID:        os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret:    os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleCredentialsFile: envOrDefault("GOOGLE_CREDENTIALS_FILE", "credentials.json"),
		GoogleTokenFile:       envOrDefault("GOOGLE_TOKEN_FILE", "token.json"),
		GoogleCalendarID:      envOrDefault("GOOGLE_CALENDAR_ID", "primary"),
		GoogleRedirectURL:     envOrDefault("GOOGLE_REDIRECT_URL", "http://localhost"),
	}

	switch {
	case cfg.GoogleClientID != "" && cfg.GoogleClientSecret != "":
	case cfg.GoogleClientID == "" && cfg.GoogleClientSecret == "":
		if _, err := os.Stat(cfg.GoogleCredentialsFile); err != nil {
			return nil, fmt.Errorf(
				"set GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET in .env, or provide %s",
				cfg.GoogleCredentialsFile,
			)
		}
	default:
		return nil, fmt.Errorf("GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET must both be set")
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
