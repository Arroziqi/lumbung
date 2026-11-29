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
}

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

func or(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return strings.TrimSpace(v)
}
