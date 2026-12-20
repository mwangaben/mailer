package mailer

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

// NewFromEnv builds a Mailer based on environment variables.
func NewFromEnv(out io.Writer, logger *slog.Logger) (*Mailer, error) {
	mailerType := cleanEnv("MAIL_MAILER", "log")
	fromAddr := cleanEnv("MAIL_FROM_ADDRESS", "hello@example.com")
	fromName := cleanEnv("MAIL_FROM_NAME", "My App")

	var driver Driver

	switch strings.ToLower(mailerType) {
	case "log":
		logger.Info("Using Log mail driver (Development mode)")
		driver = NewLogDriver(out)

	case "smtp":
		portStr := cleanEnv("MAIL_PORT", "1025") // Default to Mailhog port
		port, err := strconv.Atoi(portStr)
		if err != nil {
			return nil, fmt.Errorf("invalid MAIL_PORT in env: %w", err)
		}

		cfg := SMTPConfig{
			Host:     cleanEnv("MAIL_HOST", "localhost"),
			Port:     port,
			Username: cleanEnv("MAIL_USERNAME", ""),
			Password: cleanEnv("MAIL_PASSWORD", ""),
		}

		logger.Info("Using SMTP mail driver", "host", cfg.Host, "port", cfg.Port, "auth", cfg.Username != "")
		driver = NewSMTPDriver(cfg, logger)

	default:
		return nil, fmt.Errorf("unsupported MAIL_MAILER: %s", mailerType)
	}

	return NewMailer(driver, WithDefaultFrom(fromAddr, fromName)), nil
}

// getEnv reads an environment variable with a fallback.
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

// cleanEnv reads an env var and converts literal "null" or "NULL" to an empty string.
func cleanEnv(key, fallback string) string {
	val := getEnv(key, fallback)
	if strings.ToLower(val) == "null" {
		return ""
	}
	return val
}
