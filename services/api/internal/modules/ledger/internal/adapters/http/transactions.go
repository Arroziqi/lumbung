package http

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/ledger/internal/app"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
	"lumbung/services/api/internal/platform/httpserver"
)

type itemInput struct {
	Name      string  `json:"name"`
	Quantity  string  `json:"quantity"`
	Unit      *string `json:"unit"`
	UnitPrice *int64  `json:"unit_price"`
	LineTotal *int64  `json:"line_total"`
}

type categoryRef struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Icon     *string `json:"icon"`
	Color    *string `json:"color"`
	Archived bool    `json:"archived"`
}

type userRef struct {
	ID        string  `json:"id"`
	FullName  string  `json:"full_name"`
	AvatarURL *string `json:"avatar_url"`
}

type itemDTO struct {
	ID          string          `json:"id"`
	Position    int             `json:"position"`
	Name        string          `json:"name"`
	Quantity    string          `json:"quantity"`
	Unit        string          `json:"unit"`
	PriceBasis  string          `json:"price_basis"`
	UnitPrice   int64           `json:"unit_price"`
	Subtotal    int64           `json:"subtotal"`
	PriceChange *priceChangeDTO `json:"price_change"`
}

type transactionDTO struct {
	ID              string      `json:"id"`
	Type            string      `json:"type"`
	Source          string      `json:"source"`
	Category        categoryRef `json:"category"`
	TransactionDate string      `json:"transaction_date"`
	Description     *string     `json:"description"`
	Notes           *string     `json:"notes"`
	TotalAmount     int64       `json:"total_amount"`
	Items           []itemDTO   `json:"items"`
	Version         int         `json:"version"`
	CreatedBy       userRef     `json:"created_by"`
	UpdatedBy       userRef     `json:"updated_by"`
	CanModify       bool        `json:"can_modify"`
	CreatedAt       string      `json:"created_at"`
	UpdatedAt       string      `json:"updated_at"`
}

func toCategoryRef(c domain.Category) categoryRef {
	return categoryRef{ID: c.ID.String(), Name: c.Name, Icon: c.Icon, Color: c.Color, Archived: c.Archived()}
}

func toTransaction(v app.TransactionView) transactionDTO {
	items := make([]itemDTO, 0, len(v.Items))
	for _, it := range v.Items {
		items = append(items, itemDTO{
			ID: it.ID.String(), Position: it.Position, Name: it.Name, Quantity: it.Quantity.String(), Unit: it.Unit,
			PriceBasis: it.PriceBasis, UnitPrice: it.UnitPrice.Int64(), Subtotal: it.Subtotal.Int64(),
			PriceChange: toPriceChange(v.PriceChanges, it.ID),
		})
	}
	return transactionDTO{
		ID: v.ID.String(), Type: typeOf(v.Type), Source: sourceOf(v.Source), Category: toCategoryRef(v.Category), TransactionDate: v.Date.String(),
		Description: v.Description, Notes: v.Notes, TotalAmount: v.Total.Int64(), Items: items, Version: v.Version,
		CreatedBy: userRef{ID: v.Transaction.CreatedBy.String(), FullName: v.CreatedBy.FullName, AvatarURL: v.CreatedBy.AvatarURL},
		UpdatedBy: userRef{ID: v.Transaction.UpdatedBy.String(), FullName: v.UpdatedBy.FullName, AvatarURL: v.UpdatedBy.AvatarURL},
		CanModify: v.CanModify,
		CreatedAt: v.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: v.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toItems(in []itemInput) []domain.ItemInput {
	out := make([]domain.ItemInput, 0, len(in))
	for _, x := range in {
		out = append(out, domain.ItemInput{Name: x.Name, Quantity: x.Quantity, Unit: x.Unit, UnitPrice: x.UnitPrice, LineTotal: x.LineTotal})
	}
	return out
}

// record is recordTransaction. Client-sent subtotal/total_amount are not decoded at all
// (SRS-TRX-005): the server computes every amount.
func (h *Handlers) record(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	var in struct {
		CategoryID      string      `json:"category_id"`
		TransactionDate string      `json:"transaction_date"`
		Description     *string     `json:"description"`
		Notes           *string     `json:"notes"`
		Items           []itemInput `json:"items"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	v, err := h.Record.Execute(r.Context(), a, app.RecordCmd{
		CategoryID: in.CategoryID, Items: toItems(in.Items),
		Header: domain.HeaderInput{Date: in.TransactionDate, Description: in.Description, Notes: in.Notes},
	})
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/v1/households/"+a.HouseholdID.String()+"/transactions/"+v.ID.String())
	httpserver.WriteJSON(w, http.StatusCreated, toTransaction(v))
}

func typeOf(t string) string {
	if t == "" {
		return domain.TypeExpense
	}
	return t
}

// recordIncome is recordIncome (SRS-INC-001).
func (h *Handlers) recordIncome(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	var in struct {
		CategoryID      string  `json:"category_id"`
		TransactionDate string  `json:"transaction_date"`
		Amount          int64   `json:"amount"`
		Description     *string `json:"description"`
		Notes           *string `json:"notes"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	v, err := h.RecordIncome.Execute(r.Context(), a, app.IncomeCmd{
		CategoryID: in.CategoryID, Amount: in.Amount,
		Header: domain.HeaderInput{Date: in.TransactionDate, Description: in.Description, Notes: in.Notes},
	})
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/v1/households/"+a.HouseholdID.String()+"/transactions/"+v.ID.String())
	httpserver.WriteJSON(w, http.StatusCreated, toTransaction(v))
}

func transactionID(w http.ResponseWriter, r *http.Request) (ids.ID, bool) {
	id, err := ids.Parse(chi.URLParam(r, "transactionId"))
	if err != nil {
		httpserver.WriteError(w, r, apperr.NotFound())
		return ids.ID{}, false
	}
	return id, true
}

type groupDTO struct {
	Date        string `json:"date,omitempty"`
	Period      string `json:"period,omitempty"`
	TotalAmount int64  `json:"total_amount"`
	Count       int    `json:"count"`
}

func (h *Handlers) listTx(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	p, err := h.List.Execute(r.Context(), a, domain.FilterInput{
		From: q.Get("from"), To: q.Get("to"), CategoryID: q.Get("category_id"), Q: q.Get("q"), Page: q.Get("page"), PageSize: q.Get("page_size"),
		Type: q.Get("type"),
	})
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	data := make([]transactionDTO, 0, len(p.Items))
	for _, v := range p.Items {
		data = append(data, toTransaction(v))
	}
	days := make([]groupDTO, 0, len(p.Days))
	for _, d := range p.Days {
		days = append(days, groupDTO{Date: d.Key, TotalAmount: d.Total.Int64(), Count: d.Count})
	}
	months := make([]groupDTO, 0, len(p.Months))
	for _, m := range p.Months {
		months = append(months, groupDTO{Period: m.Key, TotalAmount: m.Total.Int64(), Count: m.Count})
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"data":    data,
		"meta":    map[string]int{"page": p.Page, "page_size": p.PageSize, "total_items": p.TotalItems, "total_pages": p.TotalPages},
		"summary": map[string]any{"total_amount": p.Total.Int64(), "income_amount": p.Income.Int64(), "days": days, "months": months},
	})
}

func (h *Handlers) getTx(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	id, ok := transactionID(w, r)
	if !ok {
		return
	}
	v, err := h.Get.Execute(r.Context(), a, id)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toTransaction(v))
}

// updateTx is updateTransaction: absent fields are kept; "description": null clears it.
func (h *Handlers) updateTx(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	id, ok := transactionID(w, r)
	if !ok {
		return
	}
	var raw map[string]json.RawMessage
	if err := httpserver.DecodeJSON(r, &raw); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	var cmd app.UpdateCmd
	var items []itemInput
	fields := []struct {
		name string
		dst  any
		set  *bool
	}{
		{"version", &cmd.Version, nil}, {"category_id", &cmd.CategoryID, nil}, {"transaction_date", &cmd.Date, nil},
		{"description", &cmd.Description, &cmd.DescriptionSet}, {"notes", &cmd.Notes, &cmd.NotesSet}, {"items", &items, &cmd.ItemsSet},
		{"amount", &cmd.Amount, nil},
	}
	for _, f := range fields {
		v, present := raw[f.name]
		if !present {
			continue
		}
		if f.set != nil {
			*f.set = true
		}
		if err := json.Unmarshal(v, f.dst); err != nil {
			httpserver.WriteError(w, r, apperr.Validation(apperr.FieldError{Field: f.name, Code: "invalid_format"}))
			return
		}
	}
	cmd.Items = toItems(items)
	v, err := h.Update.Execute(r.Context(), a, id, cmd)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toTransaction(v))
}

func (h *Handlers) deleteTx(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	id, ok := transactionID(w, r)
	if !ok {
		return
	}
	if err := h.Delete.Execute(r.Context(), a, id); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) suggestions(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	s, err := h.Suggest.Execute(r.Context(), a, r.URL.Query().Get("q"), r.URL.Query().Get("limit"))
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	type suggestionDTO struct {
		Name             string       `json:"name"`
		TimesUsed        int          `json:"times_used"`
		Category         *categoryRef `json:"category"`
		CommonLineTotals []int64      `json:"common_line_totals"`
	}
	amounts := func(in []money.IDR) []int64 {
		out := make([]int64, 0, len(in))
		for _, a := range in {
			out = append(out, a.Int64())
		}
		return out
	}
	data := make([]suggestionDTO, 0, len(s.Items))
	for _, x := range s.Items {
		d := suggestionDTO{Name: x.Name, TimesUsed: x.TimesUsed, CommonLineTotals: amounts(x.LineTotals)}
		if x.Category != nil {
			ref := toCategoryRef(*x.Category)
			d.Category = &ref
		}
		data = append(data, d)
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": data, "common_line_totals": amounts(s.CommonLineTotals)})
}

type priceChangeDTO struct {
	PreviousUnitPrice int64  `json:"previous_unit_price"`
	PreviousDate      string `json:"previous_date"`
	Change            int64  `json:"change"`
}

func toPriceChange(m map[ids.ID]app.PriceChange, itemID ids.ID) *priceChangeDTO {
	pc, ok := m[itemID]
	if !ok {
		return nil
	}
	return &priceChangeDTO{PreviousUnitPrice: pc.Previous.Int64(), PreviousDate: pc.PreviousDate.String(), Change: pc.Change.Int64()}
}

func sourceOf(s string) string {
	if s == "" {
		return "web"
	}
	return s
}
