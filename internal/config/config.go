package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr       string
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	IdleTimeout    time.Duration
	MinIOEndpoint  string
	MinIOAccessKey string
	MinIOSecretKey string
	MinIOSecure    bool
	MinIOBucket    string
	MinIOKeyPrefix string
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:       envOrDefault("HTTP_ADDR", ":8080"),
		ReadTimeout:    durationOrDefault("READ_TIMEOUT", 5*time.Second),
		WriteTimeout:   durationOrDefault("WRITE_TIMEOUT", 60*time.Second),
		IdleTimeout:    durationOrDefault("IDLE_TIMEOUT", 60*time.Second),
		MinIOEndpoint:  strings.TrimSpace(os.Getenv("MINIO_ENDPOINT")),
		MinIOAccessKey: strings.TrimSpace(os.Getenv("MINIO_ACCESS_KEY")),
		MinIOSecretKey: strings.TrimSpace(os.Getenv("MINIO_SECRET_KEY")),
		MinIOSecure:    boolOrDefault("MINIO_SECURE", false),
		MinIOBucket:    strings.TrimSpace(os.Getenv("MINIO_BUCKET")),
		MinIOKeyPrefix: strings.TrimSpace(envOrDefault("MINIO_KEY_PREFIX", "assets/")),
	}

	if cfg.MinIOKeyPrefix != "" && !strings.HasSuffix(cfg.MinIOKeyPrefix, "/") {
		cfg.MinIOKeyPrefix += "/"
	}

	var missing []string
	if cfg.MinIOEndpoint == "" {
		missing = append(missing, "MINIO_ENDPOINT")
	}
	if cfg.MinIOAccessKey == "" {
		missing = append(missing, "MINIO_ACCESS_KEY")
	}
	if cfg.MinIOSecretKey == "" {
		missing = append(missing, "MINIO_SECRET_KEY")
	}
	if cfg.MinIOBucket == "" {
		missing = append(missing, "MINIO_BUCKET")
	}
	if len(missing) > 0 {
		return Config{}, errors.New("missing required env: " + strings.Join(missing, ", "))
	}

	return cfg, nil
}

func envOrDefault(k, fallback string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return fallback
	}
	return v
}

func boolOrDefault(k string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func durationOrDefault(k string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	if d < 0 {
		return fallback
	}
	return d
}

func (c Config) Addr() string {
	if c.HTTPAddr == "" {
		return ":8080"
	}
	return c.HTTPAddr
}

func (c Config) Validate() error {
	if c.MinIOBucket == "" {
		return fmt.Errorf("minio bucket is required")
	}
	return nil
}
