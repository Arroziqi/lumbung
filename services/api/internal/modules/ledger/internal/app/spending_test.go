package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
)

func TestSpending_ByCategory_EmptyRangeSkipsTheRepository(t *testing.T) {
	repo := &txs{deleted: map[ids.ID]bool{}}
	uc := Spending{Deps: &Deps{Transactions: repo}}
	got, err := uc.ByCategory(context.Background(), ids.New(), calendar.NewDate(2026, 11, 2), calendar.NewDate(2026, 11, 1))
	if err != nil || got != nil || !repo.lastRange[0].IsZero() {
		t.Fatalf("got %v %v, repo called with %v", got, err, repo.lastRange)
	}
	got, err = uc.ByCategory(context.Background(), ids.New(), calendar.NewDate(2026, 11, 1), calendar.NewDate(2026, 11, 30))
	if err != nil || len(got) != 1 || repo.lastRange[1] != calendar.NewDate(2026, 11, 30) {
		t.Fatalf("got %v %v", got, err)
	}
}

func TestRecentTransactions_ClampsTheLimit(t *testing.T) {
	repo := &txs{deleted: map[ids.ID]bool{}}
	uc := RecentTransactions{Deps: &Deps{Transactions: repo}}
	for _, tt := range []struct{ in, want int }{{5, 5}, {0, 1}, {-3, 1}, {500, 20}} {
		if _, err := uc.Execute(context.Background(), ids.New(), calendar.NewDate(2026, 11, 18), tt.in); err != nil || repo.lastLimit != tt.want {
			t.Fatalf("limit %d → %d; want %d (%v)", tt.in, repo.lastLimit, tt.want, err)
		}
	}
}

func TestSummary_Title_DescriptionOrFirstItem(t *testing.T) {
	desc, blank := "Belanja mingguan", "  "
	for _, tt := range []struct {
		desc *string
		want string
	}{{&desc, "Belanja mingguan"}, {&blank, "Telur"}, {nil, "Telur"}} {
		if got := (Summary{Description: tt.desc, FirstItem: "Telur"}).Title(); got != tt.want {
			t.Fatalf("Title() = %q; want %q", got, tt.want)
		}
	}
}

func TestSpending_TopItems_ClampsAndSkipsEmptyRanges(t *testing.T) {
	repo := &txs{deleted: map[ids.ID]bool{}}
	uc := Spending{Deps: &Deps{Transactions: repo}}
	if got, err := uc.TopItems(context.Background(), ids.New(), calendar.NewDate(2026, 11, 2), calendar.NewDate(2026, 11, 1), 10); err != nil || got != nil || repo.lastLimit != 0 {
		t.Fatalf("empty range: %v %v %d", got, err, repo.lastLimit)
	}
	for _, tt := range []struct{ in, want int }{{10, 10}, {0, 1}, {99, 20}} {
		if _, err := uc.TopItems(context.Background(), ids.New(), calendar.NewDate(2026, 11, 1), calendar.NewDate(2026, 11, 30), tt.in); err != nil || repo.lastLimit != tt.want {
			t.Fatalf("limit %d → %d; want %d", tt.in, repo.lastLimit, tt.want)
		}
	}
}

// BR-031 rule 5 ordering: rises first, then by absolute change, then by name.
func TestSpending_PriceChangesOrder_BR031(t *testing.T) {
	repo := &txs{changes: []RangePriceChange{
		{Name: "Telur", Unit: "kg", Previous: 28000, Current: 26000},
		{Name: "Gula", Unit: "kg", Previous: 14000, Current: 14500},
		{Name: "Le Mineral", Unit: "pcs", Previous: 25000, Current: 26000},
		{Name: "Beras", Unit: "kg", Previous: 15000, Current: 14000},
	}}
	uc := Spending{Deps: &Deps{Transactions: repo}}
	d := calendar.NewDate(2026, time.December, 1)
	got, err := uc.PriceChanges(context.Background(), ids.New(), d, d.AddDays(30))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, r := range got {
		names = append(names, r.Name)
	}
	if strings.Join(names, ",") != "Le Mineral,Gula,Telur,Beras" {
		t.Fatalf("order %v", names)
	}
	if got, _ := uc.PriceChanges(context.Background(), ids.New(), d.AddDays(1), d); got != nil {
		t.Fatal("from after to")
	}
}

// BR-021 possible_duplicate: names are compared ignoring case and repeated spaces, as a set.
func TestSpending_FindDuplicate_BR021(t *testing.T) {
	repo := &txs{}
	uc := Spending{Deps: &Deps{Transactions: repo}}
	d := calendar.NewDate(2026, time.December, 2)
	if _, ok, err := uc.FindDuplicate(context.Background(), ids.New(), d, 10000, []string{"Teh  Botol", "gula", "GULA"}); ok || err != nil {
		t.Fatalf("none: %v %v", ok, err)
	}
	if strings.Join(repo.dupNames, ",") != "gula,teh botol" {
		t.Fatalf("names %v", repo.dupNames)
	}
	repo.dup = &Summary{FirstItem: "Teh"}
	if s, ok, _ := uc.FindDuplicate(context.Background(), ids.New(), d, 10000, []string{"teh"}); !ok || s.Title() != "Teh" {
		t.Fatalf("found %v %+v", ok, s)
	}
	repo.dupNames = nil
	if _, ok, _ := uc.FindDuplicate(context.Background(), ids.New(), d, 10000, []string{" "}); ok || repo.dupNames != nil {
		t.Fatal("no names: no lookup")
	}
}
