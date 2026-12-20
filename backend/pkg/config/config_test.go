package config

import "testing"

func TestLoadJWTSecretProductionGuard(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgresql://user:pass@localhost:5432/db")

	t.Run("production missing secret fails", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("VERCEL", "")
		t.Setenv("JWT_SECRET", "")
		if _, err := Load(); err == nil {
			t.Fatal("expected error when JWT_SECRET is empty in production")
		}
	})

	t.Run("vercel short secret fails", func(t *testing.T) {
		t.Setenv("APP_ENV", "development")
		t.Setenv("VERCEL", "1")
		t.Setenv("JWT_SECRET", "too-short")
		if _, err := Load(); err == nil {
			t.Fatal("expected error when JWT_SECRET < 32 chars on Vercel")
		}
	})

	t.Run("production valid secret succeeds", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("VERCEL", "1")
		t.Setenv("JWT_SECRET", "12345678901234567890123456789012")
		cfg, err := Load()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.JWTSecret != "12345678901234567890123456789012" {
			t.Fatalf("unexpected secret: %q", cfg.JWTSecret)
		}
	})

	t.Run("development allows fallback", func(t *testing.T) {
		t.Setenv("APP_ENV", "development")
		t.Setenv("VERCEL", "")
		t.Setenv("JWT_SECRET", "")
		cfg, err := Load()
		if err != nil {
			t.Fatalf("unexpected error in dev: %v", err)
		}
		if cfg.JWTSecret == "" {
			t.Fatal("expected fallback secret in development")
		}
	})
}
