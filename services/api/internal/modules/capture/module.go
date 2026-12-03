// Package capture is the capture bounded context (MVP 2, ADR-0025): entry parsing,
// drafts, import and chat. Only this root package is public; everything under internal/
// is private to the module (enforced by Go).
package capture

import (
	"context"
	"embed"
	"io/fs"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/adapters/http"
	"lumbung/services/api/internal/modules/capture/internal/app"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
	"lumbung/services/api/internal/modules/household"
	"lumbung/services/api/internal/modules/ledger"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/clock"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/events"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Deps are the platform services and other modules' public contracts capture needs.
type Deps struct {
	UoW     *database.UnitOfWork
	Bus     *events.Bus
	Clock   clock.Clock
	Tokens  *auth.Tokens
	Members household.Resolver
	History ledger.HistoryReader
}

// Module wires the module's use cases and adapters.
type Module struct{ http *http.Handlers }

// New constructs the module.
func New(d Deps) *Module {
	return &Module{http: &http.Handlers{
		Parse:       app.ParseEntry{History: histories{d.History}, Clock: d.Clock},
		RequireAuth: auth.Require(d.Tokens), RequireMember: auth.RequireMember(d.Members),
	}}
}

// Routes mounts the module's HTTP endpoints under /api/v1.
func (m *Module) Routes(r chi.Router) { m.http.Routes(r) }

// Subscribe registers handlers for other modules' events.
func (m *Module) Subscribe(*events.Bus) {}

// Migrations returns the module's schema migrations.
func Migrations() database.MigrationSet {
	sub, _ := fs.Sub(migrationsFS, "migrations")
	return database.MigrationSet{Schema: "capture", FS: sub}
}

// histories adapts ledger.HistoryReader to the parser's history (SRS-PRS-009).
type histories struct{ r ledger.HistoryReader }

func (h histories) Snapshot(ctx context.Context, householdID, userID ids.ID, since calendar.Date) (parser.History, error) {
	s, err := h.r.Snapshot(ctx, householdID, userID, since)
	if err != nil {
		return parser.History{}, err
	}
	archived := map[ids.ID]bool{}
	out := parser.History{Items: map[string]parser.ItemHistory{}, LastCategory: s.LastCategory}
	for _, c := range s.Categories {
		archived[c.ID] = c.Archived
		out.Categories = append(out.Categories, parser.Category{ID: c.ID, Name: c.Name, Archived: c.Archived})
	}
	if out.LastCategory != nil && archived[*out.LastCategory] {
		out.LastCategory = nil
	}
	for _, it := range s.Items {
		hi := parser.ItemHistory{Unit: it.Unit, LastPrice: map[string]parser.PricePoint{}}
		if !archived[it.CategoryID] { // archived → none (SRS-PRS-009)
			id := it.CategoryID
			hi.Category = &id
		}
		for _, p := range it.LastPrices {
			hi.LastPrice[p.Unit] = parser.PricePoint{UnitPrice: p.UnitPrice, Date: p.Date}
		}
		out.Items[parser.NameKey(it.Name)] = hi
	}
	return out, nil
}
