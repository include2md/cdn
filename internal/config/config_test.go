package config

import (
	"os"
	"testing"
)

func TestLoadMissingRequiredEnv(t *testing.T) {
	t.Setenv("HTTP_ADDR", ":8080")
	_ = os.Unsetenv("MINIO_ENDPOINT")
	_ = os.Unsetenv("MINIO_ACCESS_KEY")
	_ = os.Unsetenv("MINIO_SECRET_KEY")
	_ = os.Unsetenv("MINIO_BUCKET")

	_, err := Load()
	if err == nil {
		t.Fatalf("expected error when required env vars are missing")
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("MINIO_ENDPOINT", "minio:9000")
	t.Setenv("MINIO_ACCESS_KEY", "minioadmin")
	t.Setenv("MINIO_SECRET_KEY", "minioadmin")
	t.Setenv("MINIO_BUCKET", "frontend-assets")
	_ = os.Unsetenv("HTTP_ADDR")
	_ = os.Unsetenv("MINIO_KEY_PREFIX")
	_ = os.Unsetenv("MINIO_SECURE")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("HTTPAddr = %q, want :8080", cfg.HTTPAddr)
	}
	if cfg.MinIOKeyPrefix != "assets/" {
		t.Fatalf("MinIOKeyPrefix = %q, want assets/", cfg.MinIOKeyPrefix)
	}
	if cfg.MinIOSecure {
		t.Fatalf("MinIOSecure = true, want false")
	}
}
