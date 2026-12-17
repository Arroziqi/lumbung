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

func TestLoadTestClock(t *testing.T) {
	t.Parallel()
	base := map[string]string{"APP_ENV": "test", "DATABASE_URL": "postgres://x"}
	with := func(kv ...string) map[string]string {
		m := map[string]string{}
		for k, v := range base {
			m[k] = v
		}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return m
	}
	c, err := load(env(base))
	if err != nil || !c.TestClock.IsZero() {
		t.Fatalf("unset: %v, %v", c.TestClock, err)
	}
	c, err = load(env(with("TEST_CLOCK", " 2026-11-18T10:00:00+07:00 ")))
	if want := time.Date(2026, time.November, 18, 3, 0, 0, 0, time.UTC); err != nil || !c.TestClock.Equal(want) {
		t.Fatalf("instant: %v, %v", c.TestClock, err)
	}
	c, err = load(env(with("TEST_CLOCK", "2026-11-18")))
	if want := time.Date(2026, time.November, 18, 0, 0, 0, 0, time.UTC); err != nil || !c.TestClock.Equal(want) {
		t.Fatalf("date: %v, %v", c.TestClock, err)
	}
	if _, err := load(env(with("TEST_CLOCK", "18/11/2026"))); err == nil || !strings.Contains(err.Error(), "TEST_CLOCK") {
		t.Fatalf("invalid value: err = %v", err)
	}
	for _, e := range []string{"dev", "prod"} {
		_, err := load(env(with("APP_ENV", e, "TEST_CLOCK", "2026-11-18", "JWT_SIGNING_KEY_CURRENT", "k")))
		if err == nil || !strings.Contains(err.Error(), "TEST_CLOCK is allowed only with APP_ENV=test") {
			t.Fatalf("APP_ENV=%s: err = %v", e, err)
		}
	}
}

// ADR-0026, SRS-CHN-011: chat runs with a token, or with the fake Bot API in tests only.
func TestLoadTelegram(t *testing.T) {
	t.Parallel()
	c, err := load(env(map[string]string{"DATABASE_URL": "postgres://x"}))
	if err != nil || c.ChatEnabled() || c.TelegramAPIBase != "https://api.telegram.org" {
		t.Fatalf("default: %+v %v", c, err)
	}
	c, err = load(env(map[string]string{"DATABASE_URL": "postgres://x", "TELEGRAM_BOT_TOKEN": " 123:abc ", "TELEGRAM_API_BASE": "http://127.0.0.1:9/"}))
	if err != nil || !c.ChatEnabled() || c.TelegramBotToken != "123:abc" || c.TelegramAPIBase != "http://127.0.0.1:9" {
		t.Fatalf("token: %+v %v", c, err)
	}
	c, err = load(env(map[string]string{"APP_ENV": "test", "DATABASE_URL": "postgres://x", "TELEGRAM_FAKE": "true"}))
	if err != nil || !c.ChatEnabled() || !c.TelegramFake {
		t.Fatalf("fake: %+v %v", c, err)
	}
	for name, m := range map[string]map[string]string{
		"fake outside test":     {"APP_ENV": "dev", "TELEGRAM_FAKE": "true"},
		"ocr fake outside test": {"APP_ENV": "dev", "OCR_FAKE": "true"},
		"bad ocr fake":          {"OCR_FAKE": "maybe"},
		"bad ocr url":           {"OCR_URL": "localhost:8001"},
		"bad fake":              {"TELEGRAM_FAKE": "maybe"},
		"bad base":              {"TELEGRAM_API_BASE": "ftp://x"},
	} {
		m["DATABASE_URL"] = "postgres://x"
		if _, err := load(env(m)); err == nil {
			t.Errorf("%s must fail", name)
		}
	}
}
