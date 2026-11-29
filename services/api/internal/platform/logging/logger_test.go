package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"
)

func TestNew_LevelFiltersAndWritesJSON(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	l := New(&buf, "warn")
	l.Info("hidden")
	l.Warn("shown", "k", "v")
	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("want exactly one JSON record, got %q: %v", buf.String(), err)
	}
	if rec["msg"] != "shown" || rec["k"] != "v" {
		t.Fatalf("record = %v", rec)
	}
}

func TestWithAndFrom(t *testing.T) {
	t.Parallel()
	l := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	if got := From(With(context.Background(), l)); got != l {
		t.Fatal("From must return the stored logger")
	}
	if got := From(context.Background()); got != slog.Default() {
		t.Fatal("From without a logger must return the default")
	}
}
