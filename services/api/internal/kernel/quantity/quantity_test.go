package quantity

import (
	"errors"
	"testing"
)

func TestParse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in      string
		want    Q
		wantErr error
	}{
		{"1", 1000, nil},
		{"0.5", 500, nil},
		{"0.125", 125, nil},
		{"0.25", 250, nil},
		{"10", 10000, nil},
		{"1000000", Max, nil},
		{" 2 ", 2000, nil},
		{"0", 0, ErrNotPositive},
		{"0.000", 0, ErrNotPositive},
		{"0.1234", 0, ErrTooManyDecs},
		{"1000000.001", 0, ErrTooLarge},
		{"12345678", 0, ErrTooLarge},
		{"", 0, ErrFormat},
		{"abc", 0, ErrFormat},
		{"1.", 0, ErrFormat},
		{".5", 0, ErrFormat},
		{"0,5", 0, ErrFormat},
		{"-1", 0, ErrFormat},
	}
	for _, tt := range tests {
		got, err := Parse(tt.in)
		if !errors.Is(err, tt.wantErr) || got != tt.want {
			t.Errorf("Parse(%q) = %d, %v; want %d, %v", tt.in, got, err, tt.want, tt.wantErr)
		}
	}
}

func TestString(t *testing.T) {
	t.Parallel()
	for q, want := range map[Q]string{1000: "1", 500: "0.5", 125: "0.125", 250: "0.25", 1500: "1.5", 10010: "10.01"} {
		if got := q.String(); got != want {
			t.Errorf("Q(%d).String() = %q; want %q", q, got, want)
		}
	}
}

func TestQ_MilliUnits(t *testing.T) {
	t.Parallel()
	if got := Q(1500).MilliUnits(); got != 1500 {
		t.Fatalf("MilliUnits = %d; want 1500", got)
	}
}
