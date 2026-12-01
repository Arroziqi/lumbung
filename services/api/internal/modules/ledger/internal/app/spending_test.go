package app

import (
	"context"
	"testing"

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
