// Package http exposes the capture endpoints of contracts/openapi/openapi.yaml.
package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/capture/internal/app"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/httpserver"
)

// Handlers wires HTTP to the capture use cases.
type Handlers struct {
	Parse         app.ParseEntry
	ParsePhoto    app.ParsePhoto
	StartImport   app.StartImport
	GetImport     app.GetImport
	PreviewImport app.PreviewImport
	ConfirmImport app.ConfirmImport
	// Telegram link (M9.3); user-scoped, no household.
	TelegramStatus app.GetTelegramStatus
	CreateLinkCode app.CreateLinkCode
	Unlink         app.Unlink
	SetRecap       app.SetRecap
	RequireAuth    func(http.Handler) http.Handler
	RequireMember  func(http.Handler) http.Handler
}

// Routes mounts the endpoints on the /api/v1 router.
func (h *Handlers) Routes(r chi.Router) {
	u := r.With(h.RequireAuth)
	u.Get("/me/telegram", h.getTelegramLink)
	u.Delete("/me/telegram", h.unlinkTelegram)
	u.Patch("/me/telegram", h.updateTelegramLink)
	u.Post("/me/telegram/link-code", h.createTelegramLinkCode)
	m := r.With(h.RequireAuth, h.RequireMember)
	m.Post("/households/{householdId}/entry-drafts/parse", h.parse)
	m.Post("/households/{householdId}/entry-drafts/parse-photo", h.parsePhoto)
	m.Post("/households/{householdId}/imports", h.startImport)
	m.Get("/households/{householdId}/imports/{importId}", h.getImport)
	m.Post("/households/{householdId}/imports/{importId}/preview", h.previewImport)
	m.Post("/households/{householdId}/imports/{importId}/confirm", h.confirmImport)
}

type noteDTO struct {
	Code   string `json:"code"`
	Amount *int64 `json:"amount"`
}

type priceChangeDTO struct {
	PreviousUnitPrice int64  `json:"previous_unit_price"`
	PreviousDate      string `json:"previous_date"`
	Change            int64  `json:"change"`
}

type itemDTO struct {
	Name        string          `json:"name"`
	Quantity    string          `json:"quantity"`
	Unit        string          `json:"unit"`
	PriceBasis  string          `json:"price_basis"`
	Price       *int64          `json:"price"`
	UnitPrice   *int64          `json:"unit_price"`
	Subtotal    *int64          `json:"subtotal"`
	Notes       []noteDTO       `json:"notes"`
	PriceChange *priceChangeDTO `json:"price_change"`
}

type issueDTO struct {
	Code      string   `json:"code"`
	ItemIndex *int     `json:"item_index"`
	Field     string   `json:"field"`
	Choices   []string `json:"choices"`
	Text      *string  `json:"text"`
	Amount    *int64   `json:"amount"`
}

type warningDTO struct {
	Code         string        `json:"code"`
	StatedAmount *int64        `json:"stated_amount"`
	TotalAmount  int64         `json:"total_amount"`
	Duplicate    *duplicateDTO `json:"duplicate"`
}

type duplicateDTO struct {
	TransactionID   string `json:"transaction_id"`
	Title           string `json:"title"`
	TotalAmount     int64  `json:"total_amount"`
	TransactionDate string `json:"transaction_date"`
}

// warning maps a draft warning (BR-021).
func warning(w parser.Warning) warningDTO {
	out := warningDTO{Code: w.Code, TotalAmount: w.Total.Int64()}
	if w.Code == parser.WarningTotalMismatch {
		v := w.Stated.Int64()
		out.StatedAmount = &v
	}
	if d := w.Duplicate; d != nil {
		out.Duplicate = &duplicateDTO{TransactionID: d.ID.String(), Title: d.Title, TotalAmount: d.Total.Int64(), TransactionDate: d.Date.String()}
	}
	return out
}

type draftDTO struct {
	Items           []itemDTO    `json:"items"`
	CategoryID      *string      `json:"category_id"`
	TransactionDate string       `json:"transaction_date"`
	Description     *string      `json:"description"`
	StatedTotal     *int64       `json:"stated_total"`
	TotalAmount     int64        `json:"total_amount"`
	Issues          []issueDTO   `json:"issues"`
	Warnings        []warningDTO `json:"warnings"`
	Notes           []noteDTO    `json:"notes"`
	Receipt         bool         `json:"receipt"`
	Mapping         []*string    `json:"mapping"`
}

func i64(v money.IDR) *int64 { x := v.Int64(); return &x }

func notes(ns []parser.Note) []noteDTO {
	out := make([]noteDTO, 0, len(ns))
	for _, n := range ns {
		d := noteDTO{Code: n.Code}
		if n.Amount != 0 {
			d.Amount = i64(n.Amount)
		}
		out = append(out, d)
	}
	return out
}

func toDraft(d parser.Draft) draftDTO {
	out := draftDTO{
		Items: make([]itemDTO, 0, len(d.Items)), TransactionDate: d.Date.String(), TotalAmount: d.Total.Int64(),
		Issues: make([]issueDTO, 0, len(d.Issues)), Warnings: make([]warningDTO, 0, len(d.Warnings)),
		Notes: notes(d.Notes), Receipt: d.Receipt,
	}
	for _, it := range d.Items {
		x := itemDTO{Name: it.Name, Quantity: it.Qty.String(), Unit: it.Unit, PriceBasis: it.Basis, Notes: notes(it.Notes)}
		if it.HasPrice {
			x.Price, x.UnitPrice, x.Subtotal = i64(it.Price), i64(it.UnitPrice), i64(it.Subtotal)
		}
		if pc := it.PriceChange; pc != nil {
			x.PriceChange = &priceChangeDTO{PreviousUnitPrice: pc.Previous.Int64(), PreviousDate: pc.PreviousDate.String(), Change: pc.Change.Int64()}
		}
		out.Items = append(out.Items, x)
	}
	if d.CategoryID != nil {
		s := d.CategoryID.String()
		out.CategoryID = &s
	}
	if d.Description != "" {
		desc := d.Description
		if r := []rune(desc); len(r) > 255 {
			desc = string(r[:255])
		}
		out.Description = &desc
	}
	if d.StatedTotal != nil {
		out.StatedTotal = i64(*d.StatedTotal)
	}
	for _, is := range d.Issues {
		x := issueDTO{Code: is.Code, Field: is.Field, Choices: is.Choices}
		if x.Choices == nil {
			x.Choices = []string{}
		}
		if is.Item >= 0 {
			i := is.Item
			x.ItemIndex = &i
		}
		if is.Text != "" {
			t := is.Text
			x.Text = &t
		}
		if is.Amount != 0 {
			x.Amount = i64(is.Amount)
		}
		out.Issues = append(out.Issues, x)
	}
	for _, w := range d.Warnings {
		out.Warnings = append(out.Warnings, warning(w))
	}
	if d.Mapping != nil {
		out.Mapping = make([]*string, len(d.Mapping))
		for i, m := range d.Mapping {
			if m != "" {
				v := m
				out.Mapping[i] = &v
			}
		}
	}
	return out
}

// parse is parseEntry (SRS-PRS-008): nothing is stored.
func (h *Handlers) parse(w http.ResponseWriter, r *http.Request) {
	a, ok := auth.ActorFrom(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.NotFound())
		return
	}
	var in struct {
		Text string `json:"text"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	drafts, err := h.Parse.Execute(r.Context(), a, in.Text)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	out := make([]draftDTO, 0, len(drafts))
	for _, d := range drafts {
		out = append(out, toDraft(d))
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"drafts": out})
}
