package config

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestLoadDefaults(t *testing.T) {
	t.Parallel()
	c, err := load(env(map[string]string{"DATABASE_URL": "postgres://localhost/x"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Env != EnvDev || c.HTTPAddr != ":8080" || c.LogLevel != "info" || c.ShutdownTimeout != 10*time.Second {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestLoadProdRequiresKeyAndSecureCookie(t *testing.T) {
	t.Parallel()
	_, err := load(env(map[string]string{"APP_ENV": "prod", "DATABASE_URL": "postgres://x", "COOKIE_SECURE": "false"}))
	if err == nil || !strings.Contains(err.Error(), "JWT_SIGNING_KEY_CURRENT") || !strings.Contains(err.Error(), "COOKIE_SECURE") {
		t.Fatalf("err = %v", err)
	}
	c, err := load(env(map[string]string{"DATABASE_URL": "postgres://x", "COOKIE_SECURE": "false", "SMTP_URL": " smtp://localhost:1025 "}))
	if err != nil || c.CookieSecure || c.SMTPURL != "smtp://localhost:1025" {
		t.Fatalf("dev config = %+v, %v", c, err)
	}
	if _, err := load(env(map[string]string{"DATABASE_URL": "postgres://x", "COOKIE_SECURE": "maybe"})); err == nil {
		t.Fatal("invalid COOKIE_SECURE must fail")
	}
}

func TestLoadCollectsAllErrors(t *testing.T) {
	t.Parallel()
	_, err := load(env(map[string]string{"APP_ENV": "staging", "LOG_LEVEL": "loud", "TRUSTED_PROXY_HOPS": "-1"}))
	if err == nil {
		t.Fatal("expected errors")
	}
	for _, want := range []string{"APP_ENV", "DATABASE_URL", "LOG_LEVEL", "TRUSTED_PROXY_HOPS"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %s", err, want)
		}
	}
}
