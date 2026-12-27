package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Port                    string
	DatabaseURL             string
	FirebaseProjectID       string
	FirebaseCredentialsJSON string
	JWTSecret               string
	JWTAccessTTL            time.Duration
	JWTRefreshTTL           time.Duration
	OSMNominatimURL         string
	OSMOverpassURL          string
	OSMUserAgent            string
	GTFSSourcePath          string
}

// Load reads required cloud credentials and optional settings from the environment.
func Load() (Config, error) {
	accessTTL, err := parseDurationEnv("JWT_ACCESS_TTL", 15*time.Minute)
	if err != nil {
		return Config{}, err
	}
	refreshTTL, err := parseDurationEnv("JWT_REFRESH_TTL", 7*24*time.Hour)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Port:                    getEnvOrDefault("PORT", "8080"),
		DatabaseURL:             strings.TrimSpace(os.Getenv("DATABASE_URL")),
		FirebaseProjectID:       strings.TrimSpace(os.Getenv("FIREBASE_PROJECT_ID")),
		FirebaseCredentialsJSON: strings.TrimSpace(os.Getenv("FIREBASE_CREDENTIALS_JSON")),
		JWTSecret:               strings.TrimSpace(os.Getenv("JWT_SECRET")),
		JWTAccessTTL:            accessTTL,
		JWTRefreshTTL:           refreshTTL,
		OSMNominatimURL:         strings.TrimRight(getEnvOrDefault("OSM_NOMINATIM_URL", "https://nominatim.openstreetmap.org"), "/"),
		OSMOverpassURL:          getEnvOrDefault("OSM_OVERPASS_URL", "https://overpass-api.de/api/interpreter"),
		OSMUserAgent:            getEnvOrDefault("OSM_USER_AGENT", "YatrioTransitBackend/1.0"),
		GTFSSourcePath:          getEnvOrDefault("GTFS_SOURCE_PATH", "/app/data/staticData.zip"),
	}

	var missing []string
	if cfg.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if cfg.FirebaseProjectID == "" {
		missing = append(missing, "FIREBASE_PROJECT_ID")
	}
	if cfg.FirebaseCredentialsJSON == "" && strings.TrimSpace(os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")) == "" {
		missing = append(missing, "FIREBASE_CREDENTIALS_JSON or GOOGLE_APPLICATION_CREDENTIALS")
	}
	if cfg.JWTSecret == "" {
		missing = append(missing, "JWT_SECRET")
	}

	if len(missing) > 0 {
		return Config{}, fmt.Errorf("%w: %s", errors.New("missing required cloud configuration"), strings.Join(missing, ", "))
	}

	return cfg, nil
}

func getEnvOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func parseDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s duration %q: %w", key, raw, err)
	}
	return d, nil
}
