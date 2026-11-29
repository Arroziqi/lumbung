package calendar

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func TestParseDate_Invalid(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"", "2026-13-01", "2026-02-30", "29-11-2026", "2026-11-29T00:00:00Z"} {
		if _, err := ParseDate(s); !errors.Is(err, ErrDate) {
			t.Errorf("ParseDate(%q) err = %v; want ErrDate", s, err)
		}
	}
}

func TestDate_TimeAndIsZero(t *testing.T) {
	t.Parallel()
	d := NewDate(2026, time.November, 29)
	if want := time.Date(2026, time.November, 29, 0, 0, 0, 0, time.UTC); !d.Time().Equal(want) {
		t.Errorf("Time() = %v; want %v", d.Time(), want)
	}
	if d.IsZero() || !(Date{}).IsZero() {
		t.Error("IsZero mismatch")
	}
}

func TestDate_JSONRoundTrip(t *testing.T) {
	t.Parallel()
	in := struct {
		On Date `json:"on"`
	}{NewDate(2026, time.February, 28)}
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"on":"2026-02-28"}` {
		t.Fatalf("marshal = %s", b)
	}
	var out struct {
		On Date `json:"on"`
	}
	if err := json.Unmarshal(b, &out); err != nil || !out.On.Equal(in.On) {
		t.Fatalf("unmarshal = %v, %v", out.On, err)
	}
	if err := json.Unmarshal([]byte(`{"on":"2026-02-30"}`), &out); !errors.Is(err, ErrDate) {
		t.Fatalf("invalid date err = %v; want ErrDate", err)
	}
}
