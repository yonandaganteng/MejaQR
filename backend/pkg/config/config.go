package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port               string
	AppEnv             string
	DatabaseURL        string
	DBSimpleProtocol   bool
	JWTSecret          string
	JWTTTL             time.Duration
	CookieSecure       bool
	CORSAllowedOrigins []string
	UploadDir          string
	MaxUploadBytes     int64
}

func Load() (*Config, error) {
	// Muat file .env lokal jika ada (tanpa menimpa env yang sudah diset OS/platform)
	loadDotEnv(".env")

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL wajib diisi (lihat .env.example)")
	}

	appEnv := getEnvOrDefault("APP_ENV", "development")
	isProduction := strings.EqualFold(appEnv, "production") || strings.TrimSpace(os.Getenv("VERCEL")) != ""

	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if isProduction {
		if len(jwtSecret) < 32 {
			return nil, fmt.Errorf("JWT_SECRET wajib diisi minimal 32 karakter di environment production")
		}
	} else if jwtSecret == "" {
		jwtSecret = "mejaqr-dev-secret-change-me-in-production"
	}

	ttlHours := getEnvInt("JWT_TTL_HOURS", 168)
	maxUploadMB := getEnvInt("MAX_UPLOAD_MB", 4)

	originsRaw := strings.TrimSpace(os.Getenv("ALLOWED_ORIGINS"))
	if originsRaw == "" {
		originsRaw = getEnvOrDefault("CORS_ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")
	}
	var origins []string
	for _, item := range strings.Split(originsRaw, ",") {
		trimmed := strings.TrimRight(strings.TrimSpace(item), "/")
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	defaultUploadDir := "./uploads"
	if strings.TrimSpace(os.Getenv("VERCEL")) != "" {
		defaultUploadDir = "/tmp/uploads"
	}

	return &Config{
		Port:               getEnvOrDefault("PORT", "8080"),
		AppEnv:             appEnv,
		DatabaseURL:        dbURL,
		DBSimpleProtocol:   getEnvBool("DB_SIMPLE_PROTOCOL", false),
		JWTSecret:          jwtSecret,
		JWTTTL:             time.Duration(ttlHours) * time.Hour,
		CookieSecure:       getEnvBool("COOKIE_SECURE", false),
		CORSAllowedOrigins: origins,
		UploadDir:          getEnvOrDefault("UPLOAD_DIR", defaultUploadDir),
		MaxUploadBytes:     int64(maxUploadMB) * 1024 * 1024,
	}, nil
}

func getEnvOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func getEnvBool(key string, fallback bool) bool {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch raw {
	case "true", "1", "yes":
		return true
	case "false", "0", "no":
		return false
	default:
		return fallback
	}
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}
