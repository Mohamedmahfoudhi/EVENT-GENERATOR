package config

import (
	"strings"
	"testing"
)

func setRequired(t *testing.T) {
	t.Helper()
	for k, v := range map[string]string{
		"APP_URL": "https://instantevent.tn/", "APP_SECRET": "0123456789abcdef0123456789abcdef", "DATABASE_URL": "postgres://x", "REDIS_URL": "redis://x",
		"S3_ENDPOINT": "s3", "S3_BUCKET": "b", "S3_ACCESS_KEY": "k", "S3_SECRET_KEY": "s",
		"SMTP_HOST": "smtp", "SMTP_TLS": "mandatory", "APP_ENV": "development", "MAIL_FROM": "no-reply@instantevent.tn",
	} {
		t.Setenv(k, v)
	}
}

func TestLoad(t *testing.T) {
	setRequired(t)
	t.Setenv("APP_ENV", "production")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppURL != "https://instantevent.tn" || !cfg.SecureCookies() {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestLoadRejectsUnsafeProduction(t *testing.T) {
	setRequired(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("APP_URL", "http://instantevent.tn")
	t.Setenv("SMTP_TLS", "none")
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "https in production") || !strings.Contains(err.Error(), "SMTP_TLS") {
		t.Fatalf("expected both production errors, got %v", err)
	}
}

func TestLoadRejectsInvalidURL(t *testing.T) {
	setRequired(t)
	t.Setenv("APP_URL", "not a url")
	if _, err := Load(); err == nil {
		t.Fatal("expected an invalid APP_URL to be rejected")
	}
}
