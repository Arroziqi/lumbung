package delimited

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"lumbung/services/api/internal/modules/capture/internal/domain/sheet"
)

func rows(t sheet.Table) [][]string {
	var out [][]string
	for _, r := range t.Rows {
		var vs []string
		for _, c := range r.Cells {
			if c.Kind != sheet.Text {
				vs = append(vs, "!kind")
			}
			vs = append(vs, c.Value)
		}
		out = append(out, append([]string{fmt.Sprint(r.Number)}, vs...))
	}
	return out
}

func TestDetect_SRSIMP003(t *testing.T) {
	cases := map[string]struct {
		in   string
		want byte
	}{
		"comma":                    {"Nama,Harga\nteh,5000\nkopi,7000\n", ','},
		"semicolon decimal comma":  {"Nama;Jumlah;Harga\ntelur;1,5;28000\nberas;2,25;15000\n", ';'},
		"tab":                      {"Nama\tHarga\nteh\t5.000\n", '\t'},
		"pipe":                     {"nama|harga\nteh|5000\nkopi|7000\n", '|'},
		"quoted commas ignored":    {"Nama;Catatan\nteh;\"manis, dingin\"\nkopi;\"pahit, panas\"\n", ';'},
		"one column":               {"teh\nkopi\n", ','},
		"empty":                    {"", ','},
		"tie goes to higher count": {"a,b;c;d\ne,f;g;h\n", ';'},
		"tie goes to order":        {"a;b,c\n", ';'},
		"crlf and blank lines":     {"Nama,Harga\r\n\r\nteh,5000\r\n", ','},
		"quoted line break":        {"Nama;Catatan\nteh;\"baris\nkedua\"\n", ';'},
		"most consistent wins":     {"a,b,c;d\ne,f;g\nh,i;j\nk,l;m\n", ';'},
	}
	for name, c := range cases {
		if got := Detect([]byte(c.in)); got != c.want {
			t.Errorf("%s: Detect = %q, want %q", name, got, c.want)
		}
	}
	var many strings.Builder
	for i := 0; i < 25; i++ {
		many.WriteString("a,b\n")
	}
	many.WriteString("c;d;e;f\nc;d;e;f\n") // after line 20: not looked at
	if got := Detect([]byte(many.String())); got != ',' {
		t.Errorf("first 20 lines only: %q", got)
	}
}

func TestReadCSV_SRSIMP003(t *testing.T) {
	in := "\xEF\xBB\xBFTanggal;Nama barang;Jumlah;Harga\r\n" +
		"30/11/2026;\"Minyak \"\"Bimoli\"\"\";2;18.500\r\n" +
		"\r\n" +
		";;;\r\n" +
		"01/12/2026;\"Kopi\nsachet\";1,5;7.000;\r\n" +
		"02/12/2026;pipa 5\" pvc;1;12.000\r\n"
	got, err := ReadCSV([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"1", "Tanggal", "Nama barang", "Jumlah", "Harga"},
		{"2", "30/11/2026", `Minyak "Bimoli"`, "2", "18.500"},
		{"5", "01/12/2026", "Kopi\nsachet", "1,5", "7.000"},
		{"7", "02/12/2026", `pipa 5" pvc`, "1", "12.000"},
	}
	if !reflect.DeepEqual(rows(got), want) || got.Width != 4 {
		t.Fatalf("got  %q (width %d)\nwant %q", rows(got), got.Width, want)
	}
}

func TestReadPasted_SRSIMP001(t *testing.T) {
	// Excel and Google Sheets copy a range as tab-separated text; a multi-line cell is quoted.
	in := "Nama\tJumlah\tHarga\n\"Telur\nayam\"\t1,5\t28.000\nTeh\t\t5.000\n"
	got, err := ReadPasted(in)
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"1", "Nama", "Jumlah", "Harga"},
		{"2", "Telur\nayam", "1,5", "28.000"},
		{"4", "Teh", "", "5.000"},
	}
	if !reflect.DeepEqual(rows(got), want) {
		t.Fatalf("got %q", rows(got))
	}
}

func TestRejects_SRSIMP002_003(t *testing.T) {
	var le *sheet.LimitError
	if _, err := ReadCSV(make([]byte, sheet.MaxFileBytes+1)); !errors.As(err, &le) || le.Limit != sheet.LimitFile {
		t.Fatalf("size: %v", err)
	}
	if _, err := ReadCSV([]byte("Nama,Harga\nkop\xe9,5000\n")); !errors.Is(err, sheet.ErrNotUTF8) || !errors.Is(err, sheet.ErrUnreadable) {
		t.Fatalf("latin-1: %v", err)
	}
	if _, err := ReadCSV([]byte("\xff\xfeN\x00a\x00")); !errors.Is(err, sheet.ErrNotUTF8) {
		t.Fatalf("utf-16: %v", err)
	}
	var b strings.Builder
	for i := 0; i <= sheet.MaxRows; i++ {
		b.WriteString("teh,5000\n")
	}
	if _, err := ReadCSV([]byte(b.String())); !errors.As(err, &le) || le.Limit != sheet.LimitRows {
		t.Fatalf("rows: %v", err)
	}
	if _, err := ReadPasted(strings.Repeat("x\t", sheet.MaxColumns) + "x\n"); !errors.As(err, &le) || le.Limit != sheet.LimitColumns {
		t.Fatalf("columns: %v", err)
	}
	if _, err := ReadCSV([]byte("a,\"b\"x,c\n")); err != nil {
		t.Fatalf("lazy quotes must accept a stray quote: %v", err)
	}
}

// FuzzReadCSV: never panics, and a table it returns is within the limits.
func FuzzReadCSV(f *testing.F) {
	f.Add("Nama;Harga\nteh;5.000\n")
	f.Add("a\t\"b\nc\"\td\n")
	f.Add("\xEF\xBB\xBFx,\"y\"\"z\",\n")
	f.Fuzz(func(t *testing.T, in string) {
		tb, err := ReadCSV([]byte(in))
		if err != nil {
			return
		}
		if len(tb.Rows) > sheet.MaxRows || tb.Width > sheet.MaxColumns {
			t.Fatalf("limits not enforced: %d rows, %d columns", len(tb.Rows), tb.Width)
		}
	})
}
