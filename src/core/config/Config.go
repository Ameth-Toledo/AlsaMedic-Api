package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL        string
	Port               string
	JWTSecret          string
	JWTExpiration      time.Duration
	CORSAllowedOrigins []string
	CookieSecure       bool
	CookieSameSite     string
	CookieDomain       string
	DocsEnabled        bool
	MigrationsEnabled  bool
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = localDatabaseURL()
	}
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	jwtExpiration := 24 * time.Hour
	if raw := os.Getenv("JWT_EXPIRATION"); raw != "" {
		parsed, err := time.ParseDuration(raw)
		if err != nil {
			return nil, fmt.Errorf("JWT_EXPIRATION inválida: %w", err)
		}
		jwtExpiration = parsed
	}

	corsAllowedOrigins := []string{
		"http://localhost:4321",
		"http://127.0.0.1:4321",
	}
	if raw := os.Getenv("CORS_ALLOWED_ORIGINS"); raw != "" {
		corsAllowedOrigins = nil
		for _, origin := range strings.Split(raw, ",") {
			if trimmed := strings.TrimSpace(origin); trimmed != "" {
				corsAllowedOrigins = append(corsAllowedOrigins, trimmed)
			}
		}
	}

	return &Config{
		DatabaseURL:        databaseURL,
		Port:               port,
		JWTSecret:          jwtSecret,
		JWTExpiration:      jwtExpiration,
		CORSAllowedOrigins: corsAllowedOrigins,
		CookieSecure:       strings.EqualFold(os.Getenv("AUTH_COOKIE_SECURE"), "true"),
		CookieSameSite:     os.Getenv("AUTH_COOKIE_SAMESITE"),
		CookieDomain:       strings.TrimSpace(os.Getenv("AUTH_COOKIE_DOMAIN")),
		DocsEnabled:        !strings.EqualFold(os.Getenv("DOCS_ENABLED"), "false"),
		MigrationsEnabled:  !strings.EqualFold(os.Getenv("MIGRATIONS_ENABLED"), "false"),
	}, nil
}

func localDatabaseURL() string {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	name := os.Getenv("DB_NAME")

	if host == "" || port == "" || user == "" || name == "" {
		return ""
	}

	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		url.QueryEscape(user),
		url.QueryEscape(password),
		host,
		port,
		name,
	)
}
