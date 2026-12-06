// Package http exposes the ledger endpoints of contracts/openapi/openapi.yaml under
// /households/{householdId}/… Handlers decode, call one use case and map the result.
package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/ledger/internal/app"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/httpserver"
)

// Handlers wires HTTP to the ledger use cases.
type Handlers struct {
	ListCategories  app.ListCategories
	CreateCategory  app.CreateCategory
	UpdateCategory  app.UpdateCategory
	ArchiveCategory app.ArchiveCategory
	Record          app.RecordTransaction
	RecordIncome    app.RecordIncome
	List            app.ListTransactions
	Get             app.GetTransaction
	Update          app.UpdateTransaction
	Delete          app.DeleteTransaction
	Suggest         app.ListSuggestions
	RequireAuth     func(http.Handler) http.Handler
	// RequireMember resolves the actor; non-members get 404 (SRS-HH-013).
	RequireMember func(http.Handler) http.Handler
}

// Routes mounts the endpoints on the /api/v1 router.
func (h *Handlers) Routes(r chi.Router) {
	r.Route("/households/{householdId}/categories", func(r chi.Router) {
		r.Use(h.RequireAuth, h.RequireMember)
		r.Get("/", h.list)
		r.Post("/", h.create)
		r.Patch("/{categoryId}", h.update)
		r.Delete("/{categoryId}", h.archive)
	})
	r.With(h.RequireAuth, h.RequireMember).Get("/households/{householdId}/item-suggestions", h.suggestions)
	r.Route("/households/{householdId}/transactions", func(r chi.Router) {
		r.Use(h.RequireAuth, h.RequireMember)
		r.Get("/", h.listTx)
		r.Post("/", h.record)
		r.Get("/{transactionId}", h.getTx)
		r.Patch("/{transactionId}", h.updateTx)
		r.Delete("/{transactionId}", h.deleteTx)
	})
	r.With(h.RequireAuth, h.RequireMember).Post("/households/{householdId}/incomes", h.recordIncome)
}

type categoryDTO struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Icon       *string `json:"icon"`
	Color      *string `json:"color"`
	SortOrder  int     `json:"sort_order"`
	IsDefault  bool    `json:"is_default"`
	ArchivedAt *string `json:"archived_at"`
	Kind       string  `json:"kind"`
}

func toCategory(c domain.Category) categoryDTO {
	var archived *string
	if c.ArchivedAt != nil {
		v := c.ArchivedAt.UTC().Format(time.RFC3339)
		archived = &v
	}
	return categoryDTO{ID: c.ID.String(), Name: c.Name, Icon: c.Icon, Color: c.Color, SortOrder: c.SortOrder, IsDefault: c.IsDefault, ArchivedAt: archived, Kind: kindOf(c.Kind)}
}

func kindOf(k string) string {
	if k == "" {
		return domain.KindExpense
	}
	return k
}

func actorOf(w http.ResponseWriter, r *http.Request) (actor.Actor, bool) {
	a, ok := auth.ActorFrom(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.NotFound())
	}
	return a, ok
}

func categoryID(w http.ResponseWriter, r *http.Request) (ids.ID, bool) {
	id, err := ids.Parse(chi.URLParam(r, "categoryId"))
	if err != nil {
		httpserver.WriteError(w, r, apperr.NotFound())
		return ids.ID{}, false
	}
	return id, true
}

func (h *Handlers) list(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	include := false
	if v := r.URL.Query().Get("include_archived"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			httpserver.WriteError(w, r, apperr.Validation(apperr.FieldError{Field: "include_archived", Code: "invalid_format"}))
			return
		}
		include = b
	}
	kind := r.URL.Query().Get("kind") // default expense (contract); "all" lists both kinds
	switch kind {
	case "":
		kind = domain.KindExpense
	case "all":
		kind = ""
	}
	list, err := h.ListCategories.Execute(r.Context(), a, include, kind)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	out := make([]categoryDTO, 0, len(list))
	for _, c := range list {
		out = append(out, toCategory(c))
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": out})
}

// decodeInput reads a category body and remembers which nullable fields were sent.
func decodeInput(r *http.Request) (app.CategoryInput, error) {
	var raw map[string]json.RawMessage
	if err := httpserver.DecodeJSON(r, &raw); err != nil {
		return app.CategoryInput{}, err
	}
	var in app.CategoryInput
	bad := func(field string) error {
		return apperr.Validation(apperr.FieldError{Field: field, Code: "invalid_format"})
	}
	if v, ok := raw["name"]; ok {
		if err := json.Unmarshal(v, &in.Name); err != nil || in.Name == nil {
			return in, bad("name")
		}
	}
	if v, ok := raw["icon"]; ok {
		in.IconSet = true
		if err := json.Unmarshal(v, &in.Icon); err != nil {
			return in, bad("icon")
		}
	}
	if v, ok := raw["color"]; ok {
		in.ColorSet = true
		if err := json.Unmarshal(v, &in.Color); err != nil {
			return in, bad("color")
		}
	}
	if v, ok := raw["sort_order"]; ok {
		if err := json.Unmarshal(v, &in.SortOrder); err != nil || in.SortOrder == nil {
			return in, bad("sort_order")
		}
	}
	if v, ok := raw["kind"]; ok { // create only (SRS-INC-002)
		if err := json.Unmarshal(v, &in.Kind); err != nil {
			return in, bad("kind")
		}
	}
	return in, nil
}

func (h *Handlers) create(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	in, err := decodeInput(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	c, err := h.CreateCategory.Execute(r.Context(), a, in)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, toCategory(c))
}

func (h *Handlers) update(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	id, ok := categoryID(w, r)
	if !ok {
		return
	}
	in, err := decodeInput(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	c, err := h.UpdateCategory.Execute(r.Context(), a, id, in)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toCategory(c))
}

func (h *Handlers) archive(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	id, ok := categoryID(w, r)
	if !ok {
		return
	}
	if err := h.ArchiveCategory.Execute(r.Context(), a, id); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
