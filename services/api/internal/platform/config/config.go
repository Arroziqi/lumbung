// Package config loads process configuration from environment variables and fails fast
// on invalid values (docs/03-architecture/cross-cutting-concerns.md §7).
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Env is the deployment environment.
type Env string

const (
	EnvDev  Env = "dev"
	EnvTest Env = "test"
	EnvProd Env = "prod"
)

// Config is the API process configuration.
type Config struct {
	Env              Env
	HTTPAddr         string
	DatabaseURL      string
	LogLevel         string
	WebBaseURL       string
	TrustedProxyHops int
	ShutdownTimeout  time.Duration
	RequestTimeout   time.Duration
	MigrateOnStart   bool
	// JWTKeyCurrent / JWTKeyPrevious: base64 Ed25519 seeds (`api keygen`). Required in
	// prod; in dev/test an empty current key means an ephemeral key per process.
	JWTKeyCurrent  string
	JWTKeyPrevious string
	SMTPURL        string
	MailFrom       string
	// CookieSecure sets Secure on the refresh cookie; may be false only in dev.
	CookieSecure bool
	// TestClock, when not zero, is the instant the app clock starts at; it then advances
	// in real time. Allowed only with APP_ENV=test (E2E date control, ADR-0022).
	TestClock time.Time
	// TelegramBotToken enables the Telegram bot (ADR-0026); empty = chat disabled
	// (SRS-CHN-011). Never logged.
	TelegramBotToken string
	// TelegramAPIBase is the Bot API origin (tests point it at a fake).
	TelegramAPIBase string
	// TelegramFake serves a fake Bot API inside the API and points the bot at it
	// (APP_ENV=test only; E2E, ADR-0020).
	TelegramFake bool
	// OCRURL is the base URL of the self-hosted OCR service (ADR-0035); empty = photo
	// entry off.
	OCRURL string
	// OCRFake reads photos with the built-in fake OCR (APP_ENV=test only, ADR-0035).
	OCRFake bool
}

// ChatEnabled reports whether the Telegram bot runs.
func (c Config) ChatEnabled() bool { return c.TelegramBotToken != "" || c.TelegramFake }

// Load reads configuration from the environment.
func Load() (Config, error) { return load(os.Getenv) }

func load(get func(string) string) (Config, error) {
	var errs []error
	c := Config{
		Env:            Env(or(get("APP_ENV"), string(EnvDev))),
		HTTPAddr:       or(get("HTTP_ADDR"), ":8080"),
		DatabaseURL:    get("DATABASE_URL"),
		LogLevel:       strings.ToLower(or(get("LOG_LEVEL"), "info")),
		WebBaseURL:     or(get("WEB_BASE_URL"), "http://localhost:3000"),
		JWTKeyCurrent:  strings.TrimSpace(get("JWT_SIGNING_KEY_CURRENT")),
		JWTKeyPrevious: strings.TrimSpace(get("JWT_SIGNING_KEY_PREVIOUS")),
		SMTPURL:        strings.TrimSpace(get("SMTP_URL")),
		MailFrom:       strings.TrimSpace(get("MAIL_FROM")),

		TelegramBotToken: strings.TrimSpace(get("TELEGRAM_BOT_TOKEN")),
		TelegramAPIBase:  strings.TrimRight(or(get("TELEGRAM_API_BASE"), "https://api.telegram.org"), "/"),
		OCRURL:           strings.TrimRight(strings.TrimSpace(get("OCR_URL")), "/"),
	}
	switch c.Env {
	case EnvDev, EnvTest, EnvProd:
	default:
		errs = append(errs, fmt.Errorf("APP_ENV must be dev, test or prod, got %q", c.Env))
	}
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("LOG_LEVEL must be debug, info, warn or error, got %q", c.LogLevel))
	}
	var err error
	if c.TrustedProxyHops, err = strconv.Atoi(or(get("TRUSTED_PROXY_HOPS"), "0")); err != nil || c.TrustedProxyHops < 0 {
		errs = append(errs, errors.New("TRUSTED_PROXY_HOPS must be a non-negative integer"))
	}
	if c.ShutdownTimeout, err = time.ParseDuration(or(get("SHUTDOWN_TIMEOUT"), "10s")); err != nil {
		errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT: %w", err))
	}
	if c.MigrateOnStart, err = strconv.ParseBool(or(get("MIGRATE_ON_START"), "true")); err != nil {
		errs = append(errs, errors.New("MIGRATE_ON_START must be true or false"))
	}
	if c.RequestTimeout, err = time.ParseDuration(or(get("REQUEST_TIMEOUT"), "15s")); err != nil {
		errs = append(errs, fmt.Errorf("REQUEST_TIMEOUT: %w", err))
	}
	if c.CookieSecure, err = strconv.ParseBool(or(get("COOKIE_SECURE"), "true")); err != nil {
		errs = append(errs, errors.New("COOKIE_SECURE must be true or false"))
	}
	if v := strings.TrimSpace(get("TEST_CLOCK")); v != "" {
		if c.Env != EnvTest {
			errs = append(errs, fmt.Errorf("TEST_CLOCK is allowed only with APP_ENV=test, got APP_ENV=%q", c.Env))
		} else if c.TestClock, err = parseInstant(v); err != nil {
			errs = append(errs, err)
		}
	}
	if c.TelegramFake, err = strconv.ParseBool(or(get("TELEGRAM_FAKE"), "false")); err != nil {
		errs = append(errs, errors.New("TELEGRAM_FAKE must be true or false"))
	} else if c.TelegramFake && c.Env != EnvTest {
		errs = append(errs, fmt.Errorf("TELEGRAM_FAKE is allowed only with APP_ENV=test, got APP_ENV=%q", c.Env))
	}
	if c.OCRFake, err = strconv.ParseBool(or(get("OCR_FAKE"), "false")); err != nil {
		errs = append(errs, errors.New("OCR_FAKE must be true or false"))
	} else if c.OCRFake && c.Env != EnvTest {
		errs = append(errs, fmt.Errorf("OCR_FAKE is allowed only with APP_ENV=test, got APP_ENV=%q", c.Env))
	}
	if c.OCRURL != "" && !strings.HasPrefix(c.OCRURL, "https://") && !strings.HasPrefix(c.OCRURL, "http://") {
		errs = append(errs, errors.New("OCR_URL must be an http(s) URL"))
	}
	if !strings.HasPrefix(c.TelegramAPIBase, "https://") && !strings.HasPrefix(c.TelegramAPIBase, "http://") {
		errs = append(errs, errors.New("TELEGRAM_API_BASE must be an http(s) URL"))
	}
	if c.Env == EnvProd {
		if c.JWTKeyCurrent == "" {
			errs = append(errs, errors.New("JWT_SIGNING_KEY_CURRENT is required in prod (generate with `api keygen`)"))
		}
		if !c.CookieSecure {
			errs = append(errs, errors.New("COOKIE_SECURE must be true in prod"))
		}
	}
	return c, errors.Join(errs...)
}

// parseInstant reads an RFC 3339 instant or a date (YYYY-MM-DD, midnight UTC).
func parseInstant(v string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t, nil
	}
	if t, err := time.Parse(time.DateOnly, v); err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("TEST_CLOCK must be an RFC 3339 instant or a YYYY-MM-DD date, got %q", v)
}

func or(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return strings.TrimSpace(v)
}
