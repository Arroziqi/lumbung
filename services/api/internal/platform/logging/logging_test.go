package logging

import "testing"

func TestMaskEmail(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{"ani@mail.com": "a***@mail.com", "x": "***", "@d.com": "***"} {
		if got := MaskEmail(in); got != want {
			t.Errorf("MaskEmail(%q) = %q; want %q", in, got, want)
		}
	}
}
