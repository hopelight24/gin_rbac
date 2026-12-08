package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port        string
	DBHost      string
	DBUser      string
	DBPass      string
	DBName      string
	DBPort      string
	SSLMode     string
	TimeZone    string

	DatabaseURL string // final DSN built dynamically

	JWTSecret   string
	SMTPHost    string
	SMTPPort    string
	SMTPUser    string
	SMTPPass    string
	FromEmail   string
}

func Load() Config {
	cfg := Config{
		Port:     getEnv("PORT", "8000"),

		DBHost:   getEnv("DB_HOST", "localhost"),
		DBUser:   getEnv("DB_USER", "postgres"),
		DBPass:   getEnv("DB_PASSWORD", ""),
		DBName:   getEnv("DB_NAME", ""),
		DBPort:   getEnv("DB_PORT", "5432"),
		SSLMode:  getEnv("SSL_MODE", "disable"),
		TimeZone: getEnv("TIMEZONE", "UTC"),

		JWTSecret: getEnv("JWT_SECRET", "dev-secret"),

		SMTPHost: getEnv("SMTP_HOST", ""),
		SMTPPort: getEnv("SMTP_PORT", "587"),
		SMTPUser: getEnv("SMTP_USER", ""),
		SMTPPass: getEnv("SMTP_PASS", ""),
		FromEmail: getEnv("FROM_EMAIL", "no-reply@example.com"),
	}

	// Build dynamic DSN
	cfg.DatabaseURL = fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		cfg.DBHost,
		cfg.DBUser,
		cfg.DBPass,
		cfg.DBName,
		cfg.DBPort,
		cfg.SSLMode,
		cfg.TimeZone,
	)

	return cfg
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
