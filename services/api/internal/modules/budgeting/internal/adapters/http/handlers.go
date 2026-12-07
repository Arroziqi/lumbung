// Package http exposes the budgeting endpoints of contracts/openapi/openapi.yaml under
// /households/{householdId}/budgets and /households/{householdId}/budget-period. Handlers decode, call one use case and map the result.
package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/modules/budgeting/internal/app"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/httpserver"
)

// Handlers wires HTTP to the budgeting use cases.
type Handlers struct {
	Put           app.PutBudget
	Get           app.GetBudget
	List          app.ListBudgets
	Revisions     app.ListRevisions
	Settings      app.GetPeriodSettings
	Change        app.ChangeStartDay
	Cancel        app.CancelPeriodChange
	Periods       app.ListPeriods
	RequireAuth   func(http.Handler) http.Handler
	RequireMember func(http.Handler) http.Handler
}

// Routes mounts the endpoints on the /api/v1 router.
func (h *Handlers) Routes(r chi.Router) {
	r.Route("/households/{householdId}/budgets", func(r chi.Router) {
		r.Use(h.RequireAuth, h.RequireMember)
		r.Get("/", h.list)
		r.Get("/{period}", h.get)
		r.Put("/{period}", h.put)
		r.Get("/{period}/revisions", h.revisions)
	})
	r.Route("/households/{householdId}/budget-period", func(r chi.Router) {
		r.Use(h.RequireAuth, h.RequireMember)
		r.Get("/", h.settings)
		r.Put("/", h.changeStartDay)
		r.Delete("/pending-change", h.cancelChange)
	})
	r.Route("/households/{householdId}/budget-periods", func(r chi.Router) {
		r.Use(h.RequireAuth, h.RequireMember)
		r.Get("/", h.listPeriods)
	})
}

func actorOf(w http.ResponseWriter, r *http.Request) (actor.Actor, bool) {
	a, ok := auth.ActorFrom(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.NotFound())
	}
	return a, ok
}

func rfc3339(t time.Time) string { return t.UTC().Format(time.RFC3339) }

type budgetDTO struct {
	ID              string `json:"id"`
	Period          string `json:"period"`
	PeriodStart     string `json:"period_start"`
	PeriodEnd       string `json:"period_end"`
	Amount          int64  `json:"amount"`
	Currency        string `json:"currency"`
	CurrentRevision int    `json:"current_revision"`
	UpdatedAt       string `json:"updated_at"`
}

func toBudget(s app.Stored) budgetDTO {
	p := s.Budget.Period
	return budgetDTO{ID: s.ID.String(), Period: p.String(), PeriodStart: p.Start.String(), PeriodEnd: p.End.String(), Amount: int64(s.Budget.Amount), Currency: "IDR", CurrentRevision: s.Revision, UpdatedAt: rfc3339(s.UpdatedAt)}
}

type segmentDTO struct {
	Period       string `json:"period"`
	SegmentStart string `json:"segment_start"`
	SegmentEnd   string `json:"segment_end"`
	DayCount     int    `json:"day_count"`
	TargetAmount *int64 `json:"target_amount"`
	ActualAmount int64  `json:"actual_amount"`
	Status       string `json:"status"`
}

func toDetail(d app.Detail) map[string]any {
	segs := make([]segmentDTO, 0, len(d.Budget.Segments))
	for i, s := range d.Budget.Segments {
		var t *int64
		if s.Target != nil {
			v := int64(*s.Target)
			t = &v
		}
		segs = append(segs, segmentDTO{
			Period: d.Budget.Period.String(), SegmentStart: s.Start.String(), SegmentEnd: s.End.String(), DayCount: s.Days,
			TargetAmount: t, ActualAmount: int64(d.SegmentActual[i]), Status: string(s.Status),
		})
	}
	var util any // a percent with one decimal, written from integer tenths (no float math)
	if d.UtilizationTenths != nil {
		util = json.Number(fmt.Sprintf("%d.%d", *d.UtilizationTenths/10, *d.UtilizationTenths%10))
	}
	return map[string]any{
		"budget": toBudget(d.Stored), "actual_amount": int64(d.Actual), "remaining_amount": int64(d.Remaining),
		"utilization_percent": util, "segments": segs,
	}
}

func (h *Handlers) list(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil {
		httpserver.WriteError(w, r, apperr.Validation(apperr.FieldError{Field: "year", Code: "required"}))
		return
	}
	list, err := h.List.Execute(r.Context(), a, year)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	out := make([]budgetDTO, 0, len(list))
	for _, s := range list {
		out = append(out, toBudget(s))
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": out})
}

func (h *Handlers) get(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	d, err := h.Get.Execute(r.Context(), a, chi.URLParam(r, "period"))
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toDetail(d))
}

func (h *Handlers) put(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	var in struct {
		Amount *int64  `json:"amount"`
		Reason *string `json:"reason"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	d, err := h.Put.Execute(r.Context(), a, app.PutCmd{Period: chi.URLParam(r, "period"), Amount: in.Amount, Reason: in.Reason})
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	status := http.StatusOK
	if d.Created {
		status = http.StatusCreated
	}
	httpserver.WriteJSON(w, status, toDetail(d))
}

func (h *Handlers) revisions(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	list, err := h.Revisions.Execute(r.Context(), a, chi.URLParam(r, "period"))
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	type userRef struct {
		ID        string  `json:"id"`
		FullName  string  `json:"full_name"`
		AvatarURL *string `json:"avatar_url"`
	}
	type revisionDTO struct {
		RevisionNumber int     `json:"revision_number"`
		Amount         int64   `json:"amount"`
		Reason         *string `json:"reason"`
		ChangedBy      userRef `json:"changed_by"`
		CreatedAt      string  `json:"created_at"`
	}
	out := make([]revisionDTO, 0, len(list))
	for _, v := range list {
		out = append(out, revisionDTO{
			RevisionNumber: v.Number, Amount: int64(v.Amount), Reason: v.Reason, CreatedAt: rfc3339(v.CreatedAt),
			ChangedBy: userRef{ID: v.ChangedBy.String(), FullName: v.ChangedByUser.FullName, AvatarURL: v.ChangedByUser.AvatarURL},
		})
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": out})
}

type periodDTO struct {
	Period       string `json:"period"`
	Start        string `json:"start"`
	End          string `json:"end"`
	DayCount     int    `json:"day_count"`
	IsTransition bool   `json:"is_transition"`
}

func toPeriod(p calendar.Period, transition bool) periodDTO {
	return periodDTO{Period: p.String(), Start: p.Start.String(), End: p.End.String(), DayCount: p.Days(), IsTransition: transition}
}

func toSettings(s app.PeriodSettings) map[string]any {
	var pending any
	if c := s.Pending; c != nil {
		var tp any
		if c.Transition != nil {
			tp = toPeriod(*c.Transition, true)
		}
		var sug *int64
		if c.Suggested != nil {
			v := int64(*c.Suggested)
			sug = &v
		}
		pending = map[string]any{"start_day": c.StartDay, "effective_from": c.EffectiveFrom.String(), "transition_period": tp, "suggested_amount": sug}
	}
	return map[string]any{"start_day": s.StartDay, "current_period": toPeriod(s.Current, s.CurrentIsTransition), "pending_change": pending}
}

func (h *Handlers) settings(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	s, err := h.Settings.Execute(r.Context(), a)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toSettings(s))
}

func (h *Handlers) changeStartDay(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	var in struct {
		StartDay *int `json:"start_day"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	s, err := h.Change.Execute(r.Context(), a, in.StartDay)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toSettings(s))
}

func (h *Handlers) cancelChange(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	s, err := h.Cancel.Execute(r.Context(), a)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toSettings(s))
}

func (h *Handlers) listPeriods(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	list, err := h.Periods.Execute(r.Context(), a, q.Get("from"), q.Get("to"))
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	out := make([]periodDTO, 0, len(list))
	for _, p := range list {
		out = append(out, toPeriod(p.Period, p.Transition))
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": out})
}
