// Package capture is the capture bounded context (MVP 2, ADR-0025): entry parsing,
// drafts, import and chat. Only this root package is public; everything under internal/
// is private to the module (enforced by Go).
package capture

import (
	"context"
	"embed"
	"io/fs"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/adapters/delimited"
	"lumbung/services/api/internal/modules/capture/internal/adapters/http"
	"lumbung/services/api/internal/modules/capture/internal/adapters/postgres"
	"lumbung/services/api/internal/modules/capture/internal/adapters/xlsx"
	"lumbung/services/api/internal/modules/capture/internal/app"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
	"lumbung/services/api/internal/modules/capture/internal/domain/sheet"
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
	Writer  ledger.TransactionWriter
}

// Module wires the module's use cases and adapters.
type Module struct{ http *http.Handlers }

// New constructs the module.
func New(d Deps) *Module {
	hist := histories{d.History}
	imports, records := postgres.NewImports(d.UoW), postgres.NewRecords(d.UoW)
	return &Module{http: &http.Handlers{
		Parse:         app.ParseEntry{History: hist, Clock: d.Clock},
		StartImport:   app.StartImport{Repo: imports, Records: records, Readers: readers{}, UoW: d.UoW, Clock: d.Clock, NewID: ids.New},
		GetImport:     app.GetImport{Repo: imports, Records: records, Readers: readers{}, Clock: d.Clock},
		PreviewImport: app.PreviewImport{Repo: imports, Records: records, Readers: readers{}, History: hist, Clock: d.Clock},
		ConfirmImport: app.ConfirmImport{
			Repo: imports, Records: records, Readers: readers{}, History: hist, Writer: writer{d.Writer},
			UoW: d.UoW, Clock: d.Clock, NewID: ids.New,
		},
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

// readers adapts the import readers to app.Readers (ADR-0028, SRS-IMP-003).
type readers struct{}

func (readers) Read(kind string, content []byte, sheetIndex int) (app.Source, error) {
	switch kind {
	case app.KindXLSX:
		wb, err := xlsx.Open(content)
		if err != nil {
			return app.Source{}, err
		}
		src := app.Source{Sheets: wb.Sheets, Date1904: wb.Date1904}
		if sheetIndex >= len(wb.Sheets) {
			return src, app.ErrNoSheet
		}
		src.Table, err = wb.Read(sheetIndex)
		return src, err
	case app.KindCSV:
		t, err := delimited.ReadCSV(content)
		return app.Source{Table: t}, err
	case app.KindPaste:
		t, err := delimited.ReadPasted(string(content))
		return app.Source{Table: t}, err
	}
	return app.Source{}, sheet.Unreadable("kind %q has no table", kind)
}

// writer adapts ledger.TransactionWriter to app.Writer (SRS-TRX-017).
type writer struct{ w ledger.TransactionWriter }

func (w writer) RecordMany(ctx context.Context, a actor.Actor, txs []app.NewTransaction) ([]ids.ID, error) {
	in := make([]ledger.NewTransaction, len(txs))
	for i, t := range txs {
		x := ledger.NewTransaction{CategoryID: t.CategoryID, Date: t.Date, Description: t.Description}
		for _, it := range t.Items {
			x.Items = append(x.Items, ledger.NewItem{Name: it.Name, Quantity: it.Quantity.String(), Unit: it.Unit, UnitPrice: it.UnitPrice, LineTotal: it.LineTotal})
		}
		in[i] = x
	}
	return w.w.RecordMany(ctx, a, in)
}
