package config_test

import (
	"testing"

	"shortlink/internal/config"
)

func TestProductionRequiresSecureCookie(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("PUBLIC_BASE_URL", "https://sho.rt")

	if _, err := config.Load(); err == nil {
		t.Fatal("Load() succeeded with COOKIE_SECURE=false in production")
	}
}

func TestProductionDefaultsToSecureCookie(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("COOKIE_SECURE", "")
	t.Setenv("PUBLIC_BASE_URL", "https://sho.rt")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.CookieSecure {
		t.Fatal("CookieSecure = false in production")
	}
}
