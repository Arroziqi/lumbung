// Package http exposes the household endpoints of contracts/openapi/openapi.yaml
// (/me/households, /households…). Handlers decode, call one use case and map the result.
package http

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/modules/household/internal/app"
	"lumbung/services/api/internal/modules/household/internal/domain"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/httpserver"
)

// Handlers wires HTTP to the household use cases.
type Handlers struct {
	Create        app.CreateHousehold
	ListMine      app.ListMyHouseholds
	Get           app.GetHousehold
	RequireAuth   func(http.Handler) http.Handler
	RequireMember func(http.Handler) http.Handler
}

// Routes mounts the endpoints on the /api/v1 router (backend architecture §6).
func (h *Handlers) Routes(r chi.Router) {
	r.With(h.RequireAuth).Get("/me/households", h.listMine)
	r.With(h.RequireAuth).Post("/households", h.create)
	r.With(h.RequireAuth, h.RequireMember).Get("/households/{householdId}", h.get)
}

type householdDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Timezone  string `json:"timezone"`
	Currency  string `json:"currency"`
	MyRole    string `json:"my_role"`
	CreatedAt string `json:"created_at"`
}

func toDTO(m domain.Membership) householdDTO {
	return householdDTO{
		ID: m.Household.ID.String(), Name: m.Household.Name, Timezone: m.Household.Timezone, Currency: m.Household.Currency,
		MyRole: string(m.Role), CreatedAt: m.Household.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func (h *Handlers) listMine(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.UserID(r.Context())
	list, err := h.ListMine.Execute(r.Context(), uid)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	out := make([]householdDTO, 0, len(list))
	for _, m := range list {
		out = append(out, toDTO(m))
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": out})
}

func (h *Handlers) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name     string  `json:"name"`
		Timezone *string `json:"timezone"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	uid, _ := auth.UserID(r.Context())
	m, err := h.Create.Execute(r.Context(), app.CreateCmd{UserID: uid, Name: in.Name, Timezone: in.Timezone})
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/v1/households/"+m.Household.ID.String())
	httpserver.WriteJSON(w, http.StatusCreated, toDTO(m))
}

func (h *Handlers) get(w http.ResponseWriter, r *http.Request) {
	a, ok := auth.ActorFrom(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.NotFound())
		return
	}
	m, err := h.Get.Execute(r.Context(), a)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toDTO(m))
}
