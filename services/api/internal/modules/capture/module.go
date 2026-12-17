// Package capture is the capture bounded context (MVP 2, ADR-0025): entry parsing,
// drafts, import and chat. Only this root package is public; everything under internal/
// is private to the module (enforced by Go).
package capture

import (
	"context"
	"embed"
	"io/fs"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/capture/internal/adapters/delimited"
	"lumbung/services/api/internal/modules/capture/internal/adapters/http"
	"lumbung/services/api/internal/modules/capture/internal/adapters/ocr"
	"lumbung/services/api/internal/modules/capture/internal/adapters/ocr/fakeocr"
	"lumbung/services/api/internal/modules/capture/internal/adapters/postgres"
	"lumbung/services/api/internal/modules/capture/internal/adapters/telegram"
	"lumbung/services/api/internal/modules/capture/internal/adapters/telegram/fakebot"
	"lumbung/services/api/internal/modules/capture/internal/adapters/xlsx"
	"lumbung/services/api/internal/modules/capture/internal/app"
	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
	"lumbung/services/api/internal/modules/capture/internal/domain/sheet"
	"lumbung/services/api/internal/modules/household"
	"lumbung/services/api/internal/modules/identity"
	"lumbung/services/api/internal/modules/ledger"
	"lumbung/services/api/internal/modules/reporting"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/clock"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/events"
	"lumbung/services/api/internal/platform/jobs"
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
	Chat    ChatConfig
	// OCR configures photo entry (ADR-0035).
	OCR OCRConfig
	Log *slog.Logger
	// Chat users (M9.3): the household a user acts in (D2-10) and display names.
	Households household.Primary
	// Overview answers chat questions (M10.1, BR-026); nil leaves them unanswered.
	Overview reporting.OverviewReader
	// Recaps computes the weekly recap (M10.2a); nil turns the recap job off.
	Recaps reporting.RecapReader
	Users  identity.UserDirectory
	// WebBaseURL builds the onboarding link in bot replies (SRS-CHN-009).
	WebBaseURL string
}

// ChatConfig configures the Telegram channel (ADR-0026).
type ChatConfig struct {
	Token   string // TELEGRAM_BOT_TOKEN; empty and not Fake = chat disabled (SRS-CHN-011)
	APIBase string // TELEGRAM_API_BASE
	// Fake serves a fake Bot API at /api/v1/_test/telegram and points the bot at it
	// (APP_ENV=test only, enforced by config). SelfURL is this API's own origin.
	Fake    bool
	SelfURL string
}

// OCRConfig configures photo entry (ADR-0035): URL is OCR_URL; Fake (APP_ENV=test
// only, enforced by config) reads photos with fakeocr. Neither = photo entry off.
type OCRConfig struct {
	URL  string
	Fake bool
}

// ocrReader returns the OCR the configuration asks for; nil = off.
func ocrReader(c OCRConfig) app.OCR {
	switch {
	case c.Fake:
		return fakeocr.Reader{}
	case c.URL != "":
		return ocr.New(c.URL)
	}
	return nil
}

// FakePath is where the fake Bot API is served under /api/v1 (APP_ENV=test only).
const FakePath = "/_test/telegram"

// Module wires the module's use cases and adapters.
type Module struct {
	http    *http.Handlers
	poller  *telegram.Poller
	deliver app.DeliverReplies
	cleanup app.Cleanup
	recap   *app.SendRecaps
	fake    *fakebot.Server
}

// New constructs the module.
func New(d Deps) *Module {
	m := &Module{}
	if d.Log == nil {
		d.Log = slog.Default()
	}
	hist := histories{d.History}
	imports, records := postgres.NewImports(d.UoW), postgres.NewRecords(d.UoW)
	m.http = &http.Handlers{
		Parse:         app.ParseEntry{History: hist, Clock: d.Clock},
		ParsePhoto:    app.ParsePhoto{Entry: app.ParseEntry{History: hist, Clock: d.Clock}, OCR: ocrReader(d.OCR)},
		StartImport:   app.StartImport{Repo: imports, Records: records, Readers: readers{}, UoW: d.UoW, Clock: d.Clock, NewID: ids.New},
		GetImport:     app.GetImport{Repo: imports, Records: records, Readers: readers{}, Clock: d.Clock},
		PreviewImport: app.PreviewImport{Repo: imports, Records: records, Readers: readers{}, History: hist, Clock: d.Clock},
		ConfirmImport: app.ConfirmImport{
			Repo: imports, Records: records, Readers: readers{}, History: hist, Writer: writer{d.Writer},
			UoW: d.UoW, Clock: d.Clock, NewID: ids.New,
		},
		RequireAuth: auth.Require(d.Tokens), RequireMember: auth.RequireMember(d.Members),
	}
	m.cleanup = app.Cleanup{Repo: postgres.NewCleanup(d.UoW), Imports: imports, Clock: d.Clock, Log: d.Log}
	m.chat(d)
	return m
}

// botUser caches the bot's username from getMe (SRS-CHN-003); errors are retried on the
// next call.
type botUser struct {
	mu   sync.Mutex
	name string
	get  func(ctx context.Context) (telegram.User, error)
}

func (b *botUser) Username(ctx context.Context) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.name == "" {
		u, err := b.get(ctx)
		if err != nil {
			return "", err
		}
		b.name = u.Username
	}
	return b.name, nil
}

// primary adapts household.Primary to app.Households.
type primary struct{ p household.Primary }

func (p primary) Primary(ctx context.Context, userID ids.ID) (app.HouseholdRef, bool, error) {
	h, role, ok, err := p.p.PrimaryHousehold(ctx, userID)
	return app.HouseholdRef{ID: h.ID, Name: h.Name, Timezone: h.Timezone, Role: role}, ok, err
}

// names adapts identity.UserDirectory to app.Users.
type names struct{ d identity.UserDirectory }

func (n names) Name(ctx context.Context, userID ids.ID) (string, error) {
	us, err := n.d.GetUsers(ctx, []ids.ID{userID})
	if err != nil {
		return "", err
	}
	return us[userID].FullName, nil
}

// chat builds the Telegram channel when it is configured (ADR-0026 rule 6).
func (m *Module) chat(d Deps) {
	c := d.Chat
	if c.Fake {
		m.fake = fakebot.New(d.Clock.Now)
		c.Token, c.APIBase = "fake", strings.TrimRight(c.SelfURL, "/")+"/api/v1"+FakePath
	}
	links := postgres.NewLinks(d.UoW)
	m.http.TelegramStatus = app.GetTelegramStatus{Links: links}
	m.http.CreateLinkCode = app.CreateLinkCode{Links: links, UoW: d.UoW, Clock: d.Clock}
	m.http.Unlink = app.Unlink{Links: links}
	m.http.SetRecap = app.SetRecap{Links: links, Status: m.http.TelegramStatus}
	if c.Token == "" {
		d.Log.Warn("TELEGRAM_BOT_TOKEN not set: chat disabled")
		return
	}
	repo := postgres.NewChat(d.UoW)
	bot := telegram.NewClient(c.APIBase, c.Token)
	me := &botUser{get: bot.GetMe}
	m.http.TelegramStatus.Bot, m.http.CreateLinkCode.Bot = me, me
	m.http.SetRecap.Status = m.http.TelegramStatus
	m.deliver = app.DeliverReplies{Repo: repo, Channel: bot, UoW: d.UoW, Clock: d.Clock, Log: d.Log}
	handle := app.HandleUpdate{
		Repo: repo, Links: links, Households: primary{d.Households}, Users: names{d.Users}, UoW: d.UoW, Clock: d.Clock, NewID: ids.New,
		OnboardingURL: strings.TrimRight(d.WebBaseURL, "/") + "/onboarding",
		State:         repo, History: histories{d.History}, Writer: writer{d.Writer},
		Files: bot, Photos: m.http.ParsePhoto,
	}
	if d.Overview != nil {
		handle.Overview = overviews{d.Overview}
	}
	if d.Recaps != nil {
		m.recap = &app.SendRecaps{
			Links: links, Households: primary{d.Households}, Recaps: recaps{d.Recaps}, Repo: repo,
			Clock: d.Clock, NewID: ids.New, Log: d.Log,
		}
		if c.Fake {
			m.fake.OnRecap(func(ctx context.Context, telegramUserID int64) (int, error) {
				var n int
				err := d.UoW.Do(ctx, func(ctx context.Context) error {
					var err error
					n, err = m.recap.ExecuteFor(ctx, telegramUserID)
					return err
				})
				if err == nil {
					_, err = m.deliver.Execute(ctx)
				}
				return n, err
			})
		}
	}
	m.poller = &telegram.Poller{Bot: bot, Lock: d.UoW, Handle: handle.Execute, Last: repo.LastUpdateID, Deliver: m.deliver.Execute, Log: d.Log}
	if c.Fake {
		m.poller.Timeout = fakebot.MaxWait
	}
}

// RecapEvery is how often due weekly recaps are looked for (ADR-0027 rule 2).
const RecapEvery = 5 * time.Minute

// CleanupEvery is the interval of the retention job (SRS-CHT-010, SRS-IMP-011).
const CleanupEvery = time.Hour

// ReplyRetryEvery is the outbox retry interval (ADR-0027 rule 2).
const ReplyRetryEvery = 5 * time.Second

// Jobs are capture's periodic jobs (ADR-0027): the reply retry when chat runs.
func (m *Module) Jobs() []jobs.Job {
	out := []jobs.Job{{Name: "capture.cleanup", Every: CleanupEvery, Run: m.cleanup.Execute}}
	if m.poller == nil {
		return out
	}
	out = append(out, jobs.Job{Name: "capture.reply-retry", Every: ReplyRetryEvery, Run: func(ctx context.Context) error {
		_, err := m.deliver.Execute(ctx)
		return err
	}})
	if m.recap != nil {
		out = append(out, jobs.Job{Name: "capture.weekly-recap", Every: RecapEvery, Run: func(ctx context.Context) error {
			_, err := m.recap.Execute(ctx)
			return err
		}})
	}
	return out
}

// Background starts the Telegram poller (one per database, ADR-0026 rule 3); wait
// returns once it stopped after ctx is cancelled.
func (m *Module) Background(ctx context.Context) (wait func()) {
	if m.poller == nil {
		return func() {}
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		m.poller.Run(ctx)
	}()
	return func() { <-done }
}

// Routes mounts the module's HTTP endpoints under /api/v1.
func (m *Module) Routes(r chi.Router) {
	m.http.Routes(r)
	if m.fake != nil {
		r.Mount(FakePath, m.fake.Handler())
	}
}

// Subscribe registers handlers for other modules' events.
func (m *Module) Subscribe(*events.Bus) {}

// Migrations returns the module's schema migrations.
func Migrations() database.MigrationSet {
	sub, _ := fs.Sub(migrationsFS, "migrations")
	return database.MigrationSet{Schema: "capture", FS: sub}
}

// histories adapts ledger.HistoryReader to the parser's history (SRS-PRS-009).
type histories struct{ r ledger.HistoryReader }

func (h histories) Duplicate(ctx context.Context, householdID ids.ID, day calendar.Date, total money.IDR, names []string) (*parser.DuplicateRef, error) {
	s, err := h.r.Duplicate(ctx, householdID, day, total, names)
	if err != nil || s == nil {
		return nil, err
	}
	return &parser.DuplicateRef{ID: s.ID, Title: s.Title, Total: s.Total, Date: s.Date}, nil
}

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
func (h histories) Income(ctx context.Context, householdID, userID ids.ID) (parser.IncomeHistory, error) {
	s, err := h.r.Income(ctx, householdID, userID)
	if err != nil {
		return parser.IncomeHistory{}, err
	}
	out := parser.IncomeHistory{LastCategory: s.LastCategory}
	for _, c := range s.Categories {
		out.Categories = append(out.Categories, parser.Category{ID: c.ID, Name: c.Name, Archived: c.Archived})
	}
	return out, nil
}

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

func newTx(t app.NewTransaction) ledger.NewTransaction {
	x := ledger.NewTransaction{CategoryID: t.CategoryID, Date: t.Date, Description: t.Description}
	for _, it := range t.Items {
		x.Items = append(x.Items, ledger.NewItem{Name: it.Name, Quantity: it.Quantity.String(), Unit: it.Unit, UnitPrice: it.UnitPrice, LineTotal: it.LineTotal})
	}
	return x
}

func (w writer) Record(ctx context.Context, a actor.Actor, t app.NewTransaction) (app.RecordedTx, error) {
	rec, err := w.w.Record(ctx, a, newTx(t))
	return recordedTx(rec), err
}

func (w writer) Get(ctx context.Context, a actor.Actor, id ids.ID) (app.RecordedTx, error) {
	rec, err := w.w.Get(ctx, a, id)
	return recordedTx(rec), err
}

func (w writer) Update(ctx context.Context, a actor.Actor, id ids.ID, version int, t app.NewTransaction) (app.RecordedTx, error) {
	rec, err := w.w.Update(ctx, a, id, version, newTx(t))
	return recordedTx(rec), err
}

func recordedTx(rec ledger.RecordedTransaction) app.RecordedTx {
	out := app.RecordedTx{Income: rec.Income, ID: rec.ID, Version: rec.Version, Date: rec.Date, CategoryID: rec.Category.ID, Category: rec.Category.Name, Total: rec.Total}
	for _, it := range rec.Items {
		ri := chat.RecordedItem{Name: it.Name, Qty: it.Quantity, Unit: it.Unit, Basis: it.Basis, UnitPrice: it.UnitPrice, Subtotal: it.Subtotal}
		if it.PriceChange != nil {
			ri.Previous, ri.Change = it.PriceChange.Previous, it.PriceChange.Change
		}
		out.Items = append(out.Items, ri)
	}
	return out
}

func newIncome(in app.NewIncome) ledger.NewIncome {
	return ledger.NewIncome{CategoryID: in.CategoryID, Date: in.Date, Description: in.Description, Amount: in.Amount}
}

func (w writer) RecordIncome(ctx context.Context, a actor.Actor, in app.NewIncome) (app.RecordedTx, error) {
	rec, err := w.w.RecordIncome(ctx, a, newIncome(in))
	return recordedTx(rec), err
}

func (w writer) UpdateIncome(ctx context.Context, a actor.Actor, id ids.ID, version int, in app.NewIncome) (app.RecordedTx, error) {
	rec, err := w.w.UpdateIncome(ctx, a, id, version, newIncome(in))
	return recordedTx(rec), err
}

func (w writer) Delete(ctx context.Context, a actor.Actor, id ids.ID) error {
	return w.w.Delete(ctx, a, id)
}

// overviews adapts reporting.OverviewReader to app.Overviews (SRS-CHT-007).
type overviews struct{ r reporting.OverviewReader }

func (o overviews) Overview(ctx context.Context, a actor.Actor) (app.Overview, error) {
	v, err := o.r.Overview(ctx, a)
	if err != nil {
		return app.Overview{}, err
	}
	out := app.Overview{
		Today: v.Today, MonthPeriod: v.Month.Period, MonthBudget: v.Month.Budget, MonthActual: v.Month.Actual,
		Week: chat.WeekFigures{Start: v.Week.Start, End: v.Week.End, Target: v.Week.Target, Actual: v.Week.Actual, Remaining: v.Week.Remaining, Over: v.Week.Over},
	}
	out.Savings = chat.Savings{
		From: v.Month.Period.First(), To: v.Month.Period.Last(), Income: v.Savings.Income, Spending: v.Savings.Spending,
		Net: v.Savings.Net, RateTenths: v.Savings.RateTenths,
	}
	for _, c := range v.Categories {
		out.Categories = append(out.Categories, chat.NamedAmount{Name: c.Name, Amount: c.Amount})
	}
	for _, r := range v.Recent {
		out.Recent = append(out.Recent, app.RecentTx{Date: r.Date, Title: r.Title, Total: r.Total, CreatedBy: r.CreatedBy})
	}
	return out, nil
}

// recaps adapts reporting.RecapReader to app.Recaps (SRS-RCP-005).
type recaps struct{ r reporting.RecapReader }

func (x recaps) WeekRecap(ctx context.Context, a actor.Actor, weekStart calendar.Date) (chat.Recap, error) {
	v, err := x.r.WeekRecap(ctx, a, weekStart)
	if err != nil {
		return chat.Recap{}, err
	}
	out := chat.Recap{Start: v.Start, End: v.End, Actual: v.Actual, Target: v.Target, Over: v.Over, NextTarget: v.NextTarget}
	for _, c := range v.Categories {
		out.Categories = append(out.Categories, chat.NamedAmount{Name: c.Name, Amount: c.Amount})
	}
	for _, p := range v.PriceRises {
		out.PriceRises = append(out.PriceRises, chat.NamedAmount{Name: p.Name, Amount: p.Change})
	}
	return out, nil
}
