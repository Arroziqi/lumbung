package bootstrap

import (
	"context"
	"strings"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/modules/budgeting"
	"lumbung/services/api/internal/modules/capture"
	"lumbung/services/api/internal/modules/household"
	"lumbung/services/api/internal/modules/identity"
	"lumbung/services/api/internal/modules/ledger"
	"lumbung/services/api/internal/modules/notification"
	"lumbung/services/api/internal/modules/reporting"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/events"
	"lumbung/services/api/internal/platform/jobs"
)

// module is what every bounded context exposes to the composition root.
type module interface {
	Routes(r chi.Router)
	Subscribe(b *events.Bus)
}

// jobModule is a module with periodic jobs (ADR-0027); the runner registers them.
type jobModule interface {
	Jobs() []jobs.Job
}

// backgroundModule is a module with a long-running worker (the Telegram poller,
// ADR-0026); wait returns once it stopped after ctx is cancelled.
type backgroundModule interface {
	Background(ctx context.Context) (wait func())
}

// selfURL is this API's own origin for in-process test fakes ("127.0.0.1:8082" or
// ":8080" → http://127.0.0.1:port).
func selfURL(addr string) string {
	if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}
	return "http://" + addr
}

// registerJobs adds every module's jobs to the runner, in module order.
func (a *App) registerJobs() {
	for _, m := range a.modules {
		if jm, ok := m.(jobModule); ok {
			for _, j := range jm.Jobs() {
				a.Jobs.Add(j)
			}
		}
	}
}

// MigrationSets lists schemas in dependency order: platform first, then modules
// (database schema doc §1: identity → household → ledger → budgeting → capture).
func MigrationSets() []database.MigrationSet {
	return []database.MigrationSet{
		database.PlatformMigrations(),
		identity.Migrations(),
		household.Migrations(),
		ledger.Migrations(),
		budgeting.Migrations(),
		capture.Migrations(),
	}
}

// buildModules constructs modules and registers event subscriptions.
// Sync-in-transaction subscriptions (ADR-0006) must be listed explicitly here.
func (a *App) buildModules() error {
	// Identity serves profile photos to household peers (ADR-0023), but household needs
	// identity's directory first, so the peers contract is bound after both exist.
	peers := &latePeers{}
	ident := identity.New(identity.Deps{
		UoW: a.UoW, Bus: a.Bus, Clock: a.Clock, Tokens: a.Tokens, Limiter: a.Limiter,
		CookieSecure: a.Cfg.CookieSecure, TrustedProxyHops: a.Cfg.TrustedProxyHops, Peers: peers,
	})
	house := household.New(household.Deps{
		UoW: a.UoW, Bus: a.Bus, Clock: a.Clock, Tokens: a.Tokens, Users: ident.Directory(), Limiter: a.Limiter,
		WebBaseURL: a.Cfg.WebBaseURL, TrustedProxyHops: a.Cfg.TrustedProxyHops,
	})
	peers.Peers = house.Peers()
	notif, err := notification.New(notification.Deps{
		SMTPURL: a.Cfg.SMTPURL, MailFrom: a.Cfg.MailFrom, WebBaseURL: a.Cfg.WebBaseURL, Log: a.Log,
		Invitations: house.Delivery(),
	})
	if err != nil {
		return err
	}
	led := ledger.New(ledger.Deps{UoW: a.UoW, Bus: a.Bus, Clock: a.Clock, Tokens: a.Tokens, Members: house.Resolver(), Users: ident.Directory()})
	budget := budgeting.New(budgeting.Deps{
		UoW: a.UoW, Bus: a.Bus, Clock: a.Clock, Tokens: a.Tokens, Members: house.Resolver(), Spending: led.Spending(), Users: ident.Directory(),
	})
	report := reporting.New(reporting.Deps{
		Clock: a.Clock, Tokens: a.Tokens, Members: house.Resolver(), Spending: led.Spending(), Income: led.Income(), Transactions: led.Transactions(), Budgets: budget.Budgets(),
	})
	// capture (MVP 2, ADR-0025) reads the ledger history snapshot, records through the
	// ledger TransactionWriter and answers chat questions from reporting's overview.
	capt := capture.New(capture.Deps{
		UoW: a.UoW, Bus: a.Bus, Clock: a.Clock, Tokens: a.Tokens, Members: house.Resolver(), History: led.History(), Writer: led.Writer(),
		Households: house.Primary(), Users: ident.Directory(), Overview: report.Overview(), Recaps: report.Recap(), WebBaseURL: a.Cfg.WebBaseURL,
		Log: a.Log, Chat: capture.ChatConfig{Token: a.Cfg.TelegramBotToken, APIBase: a.Cfg.TelegramAPIBase, Fake: a.Cfg.TelegramFake, SelfURL: selfURL(a.Cfg.HTTPAddr)},
		OCR: capture.OCRConfig{URL: a.Cfg.OCRURL, Fake: a.Cfg.OCRFake},
	})
	a.modules = []module{ident, house, led, budget, report, notif, capt}
	for _, m := range a.modules {
		m.Subscribe(a.Bus)
	}
	// Sync-in-transaction subscriptions (ADR-0006), listed here on purpose:
	// default categories are created in the household's create transaction (SRS-HH-003).
	a.Bus.Subscribe(household.HouseholdCreated{}.EventName(), "ledger.SeedDefaultCategories", events.SyncInTx, led.SeedDefaultCategories())
	return nil
}

// mountModules registers module routes under /api/v1.
func (a *App) mountModules(api chi.Router) {
	for _, m := range a.modules {
		m.Routes(api)
	}
}

// latePeers forwards to household.Peers once the household module exists.
type latePeers struct{ household.Peers }
