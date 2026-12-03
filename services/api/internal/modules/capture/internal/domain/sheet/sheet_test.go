package sheet

import (
	"errors"
	"testing"
)

func TestSerialDate_ADR0028(t *testing.T) {
	cases := []struct {
		v     string
		d1904 bool
		want  string
		ok    bool
	}{
		{"1", false, "1900-01-01", true},
		{"59", false, "1900-02-28", true},
		{"60", false, "", false}, // Lotus quirk: 1900-02-29 does not exist
		{"61", false, "1900-03-01", true},
		{"46356", false, "2026-11-30", true},
		{"46356.75", false, "2026-11-30", true}, // time of day ignored
		{"2958465", false, "9999-12-31", true},
		{"2958466", false, "", false},
		{"0", false, "", false},
		{"0", true, "1904-01-01", true},
		{"44894", true, "2026-11-30", true},
		{"2957003", true, "9999-12-31", true},
		{"2957004", true, "", false},
		{"-1", false, "", false},
		{"4.6E4", false, "", false},
		{"", false, "", false},
		{"12a", false, "", false},
		{"12.5x", false, "", false},
		{"12345678", false, "", false},
	}
	for _, c := range cases {
		got, ok := SerialDate(c.v, c.d1904)
		if ok != c.ok || (ok && got.String() != c.want) {
			t.Errorf("SerialDate(%q, %v) = %v, %v; want %s, %v", c.v, c.d1904, got, ok, c.want, c.ok)
		}
	}
}

func TestBuilder_SRSIMP002(t *testing.T) {
	var b Builder
	if err := b.Add(1, []Cell{{Value: " "}, {}}); err != nil {
		t.Fatal(err)
	}
	if err := b.Add(2, []Cell{{Value: "a"}, {}, {Value: "c"}, {Value: ""}}); err != nil {
		t.Fatal(err)
	}
	if err := b.Add(3, []Cell{{}, {Value: "#N/A", Kind: Error}}); err != nil {
		t.Fatal(err)
	}
	tb := b.Table()
	if len(tb.Rows) != 2 || tb.Width != 3 || tb.Rows[0].Number != 2 || len(tb.Rows[0].Cells) != 3 {
		t.Fatalf("table = %+v", tb)
	}
	if tb.Rows[1].Cell(1).Kind != Error || tb.Rows[1].Cell(1).Empty() || !tb.Rows[1].Cell(7).Empty() || !tb.Rows[1].Cell(-1).Empty() {
		t.Fatalf("cells = %+v", tb.Rows[1])
	}

	wide := make([]Cell, MaxColumns+1)
	wide[MaxColumns] = Cell{Value: "x"}
	var le *LimitError
	if err := b.Add(4, wide); !errors.As(err, &le) || le.Limit != LimitColumns || le.Max != MaxColumns {
		t.Fatalf("wide row: %v", err)
	}
	wide = wide[:MaxColumns]
	wide[MaxColumns-1] = Cell{Value: "x"}
	if err := b.Add(4, wide); err != nil {
		t.Fatalf("30 columns must pass: %v", err)
	}

	var many Builder
	for i := 1; i <= MaxRows; i++ {
		if err := many.Add(i, []Cell{{Value: "x"}}); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
	}
	err := many.Add(MaxRows+1, []Cell{{Value: "x"}})
	if !errors.As(err, &le) || le.Limit != LimitRows || le.Max != MaxDataRows {
		t.Fatalf("too many rows: %v", err)
	}
	if le.Error() != "sheet: rows limit exceeded (max 1000)" {
		t.Fatalf("message %q", le.Error())
	}
}

func TestErrors(t *testing.T) {
	if !errors.Is(ErrNotUTF8, ErrUnreadable) {
		t.Fatal("ErrNotUTF8 must be unreadable")
	}
	err := Unreadable("missing %s", "workbook")
	if !errors.Is(err, ErrUnreadable) || err.Error() != "sheet: unreadable: missing workbook" {
		t.Fatalf("%v", err)
	}
}

func TestColumnName(t *testing.T) {
	for col, want := range map[int]string{-1: "", 0: "A", 2: "C", 25: "Z", 26: "AA", 29: "AD", 701: "ZZ", 702: "AAA"} {
		if got := ColumnName(col); got != want {
			t.Errorf("ColumnName(%d) = %q, want %q", col, got, want)
		}
	}
}
