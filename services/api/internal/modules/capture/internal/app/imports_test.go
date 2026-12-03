package app

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/domain/sheet"
)

type fakeRepo struct {
	created []Import
	deleted time.Time
	err     error
}

func (f *fakeRepo) Create(_ context.Context, im Import) error {
	f.created = append(f.created, im)
	return f.err
}

func (f *fakeRepo) Get(_ context.Context, _, _, id ids.ID, _ time.Time) (Import, error) {
	for _, im := range f.created {
		if im.ID == id {
			return im, nil
		}
	}
	return Import{}, ErrNotFound
}

func (f *fakeRepo) GetForUpdate(ctx context.Context, h, u, id ids.ID, now time.Time) (Import, error) {
	return f.Get(ctx, h, u, id, now)
}

func (f *fakeRepo) Delete(_ context.Context, _, id ids.ID) error {
	for i, im := range f.created {
		if im.ID == id {
			f.created = append(f.created[:i], f.created[i+1:]...)
		}
	}
	return nil
}

// fakeRecords keeps confirmed-import summaries in memory.
type fakeRecords struct{ rows []ImportRecord }

func (f *fakeRecords) Insert(_ context.Context, r ImportRecord) error {
	for _, x := range f.rows {
		if x.IdempotencyKey == r.IdempotencyKey {
			return ErrDuplicateKey
		}
	}
	f.rows = append(f.rows, r)
	return nil
}

func (f *fakeRecords) ByKey(_ context.Context, _, _, key ids.ID) (ImportRecord, error) {
	for _, x := range f.rows {
		if x.IdempotencyKey == key {
			return x, nil
		}
	}
	return ImportRecord{}, ErrNotFound
}

func (f *fakeRecords) LatestBySHA256(_ context.Context, _ ids.ID, sum [32]byte) (ImportRecord, error) {
	for i := len(f.rows) - 1; i >= 0; i-- {
		if f.rows[i].SHA256 == sum {
			return f.rows[i], nil
		}
	}
	return ImportRecord{}, ErrNotFound
}

func (f *fakeRepo) DeleteExpired(_ context.Context, now time.Time) (int64, error) {
	f.deleted = now
	return 0, nil
}

type fakeUoW struct{}

func (fakeUoW) Do(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

// fakeReaders serves sheets by index; a nil table is an empty sheet.
type fakeReaders struct {
	sheets []string
	tables []sheet.Table
	err    error
}

func (f fakeReaders) Read(_ string, _ []byte, i int) (Source, error) {
	if f.err != nil {
		return Source{}, f.err
	}
	src := Source{Sheets: f.sheets}
	if i >= len(f.tables) {
		return src, ErrNoSheet
	}
	src.Table = f.tables[i]
	return src, nil
}

func tbl(rows ...[]string) sheet.Table {
	var b sheet.Builder
	for i, r := range rows {
		cs := make([]sheet.Cell, len(r))
		for j, v := range r {
			cs[j] = sheet.Cell{Value: v}
		}
		_ = b.Add(i+1, cs)
	}
	return b.Table()
}

func fieldCode(err error) string {
	for _, c := range []string{"required", "too_large", "too_many_rows", "too_many_columns", "not_utf8", "unreadable", "no_rows"} {
		if isCode(err, c) {
			return c
		}
	}
	return fmt.Sprint(err)
}

func TestKindOf(t *testing.T) {
	for _, c := range []struct{ media, body, want string }{
		{"text/plain", "teh\t5000", KindPaste},
		{"TEXT/PLAIN", "[29/11/26, 21.14.15] Ibu: jeruk 3k\n[30/11/26, 08.00.00] Ibu: kangkung 10k", KindWhatsApp},
		{"text/plain", "[29/11/26, 21.14.15] Ibu: jeruk 3k", KindPaste},
		{"application/octet-stream", "PK\x03\x04rest", KindXLSX},
		{"text/csv", "PK\x03\x04rest", KindXLSX},
		{"", "a,b", KindCSV},
	} {
		if got := kindOf(c.media, []byte(c.body)); got != c.want {
			t.Errorf("kindOf(%q, %q) = %s, want %s", c.media, c.body, got, c.want)
		}
	}
}

func TestStartImport(t *testing.T) {
	a := actor.Actor{UserID: ids.New(), HouseholdID: ids.New()}
	now := time.Date(2026, 12, 2, 5, 0, 0, 0, time.UTC)
	data := tbl([]string{"Nama", "Harga"}, []string{"teh", "5000"})
	newUC := func(r Readers, repo *fakeRepo) StartImport {
		return StartImport{Repo: repo, Records: &fakeRecords{}, Readers: r, UoW: fakeUoW{}, Clock: clockAt(now), NewID: ids.New}
	}

	// an empty first sheet: the import starts on the first sheet with data
	repo := &fakeRepo{}
	v, err := newUC(fakeReaders{sheets: []string{"Kosong", "Judul", "Data"}, tables: []sheet.Table{{}, tbl([]string{"Nama", "Harga"}), data}}, repo).
		Execute(context.Background(), a, "application/octet-stream", []byte("PK\x03\x04x"))
	if err != nil || v.Sheet != 2 || v.Layout.DataRows != 1 || len(repo.created) != 1 || !repo.deleted.Equal(now) {
		t.Fatalf("view %+v err %v", v, err)
	}
	if im := repo.created[0]; im.Kind != KindXLSX || !im.ExpiresAt.Equal(now.Add(ImportTTL)) || im.CreatedBy != a.UserID {
		t.Fatalf("import %+v", im)
	}
	// every sheet empty
	if _, err := newUC(fakeReaders{sheets: []string{"A", "B"}, tables: []sheet.Table{{}, {}}}, &fakeRepo{}).
		Execute(context.Background(), a, "", []byte("PK\x03\x04x")); fieldCode(err) != "no_rows" {
		t.Fatalf("all empty: %v", err)
	}
	for _, c := range []struct {
		name string
		r    Readers
		body []byte
		want string
	}{
		{"blank", fakeReaders{}, []byte(" \n"), "required"},
		{"over 1 MB", fakeReaders{}, make([]byte, sheet.MaxFileBytes+1), "too_large"},
		{"limit", fakeReaders{err: &sheet.LimitError{Limit: sheet.LimitColumns, Max: 30}}, []byte("a,b"), "too_many_columns"},
		{"unreadable", fakeReaders{err: sheet.Unreadable("x")}, []byte("a,b"), "unreadable"},
	} {
		if _, err := newUC(c.r, &fakeRepo{}).Execute(context.Background(), a, "text/csv", c.body); fieldCode(err) != c.want {
			t.Errorf("%s: %v, want %s", c.name, err, c.want)
		}
	}
	boom := errors.New("db down")
	if _, err := newUC(fakeReaders{tables: []sheet.Table{data}}, &fakeRepo{err: boom}).Execute(context.Background(), a, "text/csv", []byte("a")); !errors.Is(err, boom) {
		t.Fatalf("repo error: %v", err)
	}
	if _, err := (fakeReaders{}).Read("", nil, 0); !errors.Is(err, ErrNoSheet) {
		t.Fatal("fake readers")
	}
}

func TestSourceErrorPassesOtherErrors(t *testing.T) {
	boom := errors.New("other")
	if sourceError("source", boom) != boom {
		t.Fatal("unexpected errors pass through")
	}
}
