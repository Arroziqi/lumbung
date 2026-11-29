package ids

import "testing"

func TestNewIsV7AndOrdered(t *testing.T) {
	t.Parallel()
	a, b := New(), New()
	if a.Version() != 7 || b.Version() != 7 {
		t.Fatalf("want v7, got %d %d", a.Version(), b.Version())
	}
	if a.String() >= b.String() {
		t.Fatalf("v7 ids should sort by creation time: %s !< %s", a, b)
	}
	if _, err := Parse(a.String()); err != nil {
		t.Fatal(err)
	}
}
