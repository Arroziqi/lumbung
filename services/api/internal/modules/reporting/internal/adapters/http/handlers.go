// Package http exposes the reporting endpoints of contracts/openapi/openapi.yaml under
// /households/{householdId}. Handlers decode, call one use case and map the result.
package http

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/reporting/internal/app"
	"lumbung/services/api/internal/modules/reporting/internal/domain"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/httpserver"
)

// Handlers wires HTTP to the reporting use cases.
type Handlers struct {
	Dashboard     app.GetDashboard
	Weekly        app.GetWeeklyReport
	Monthly       app.GetMonthlyReport
	RequireAuth   func(http.Handler) http.Handler
	RequireMember func(http.Handler) http.Handler
}

// Routes mounts the endpoints on the /api/v1 router.
func (h *Handlers) Routes(r chi.Router) {
	r.Route("/households/{householdId}/dashboard", func(r chi.Router) {
		r.Use(h.RequireAuth, h.RequireMember)
		r.Get("/", h.dashboard)
	})
	r.Route("/households/{householdId}/reports", func(r chi.Router) {
		r.Use(h.RequireAuth, h.RequireMember)
		r.Get("/weekly", h.weekly)
		r.Get("/monthly", h.monthly)
	})
}

// percent writes integer tenths as a JSON number with one decimal (no float math).
func percent(t *domain.Tenths) any {
	if t == nil {
		return nil
	}
	v, sign := int64(*t), ""
	if v < 0 {
		v, sign = -v, "-"
	}
	return json.Number(fmt.Sprintf("%s%d.%d", sign, v/10, v%10))
}

func amount(m *money.IDR) *int64 {
	if m == nil {
		return nil
	}
	v := int64(*m)
	return &v
}

type categoryDTO struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Icon     *string `json:"icon"`
	Color    *string `json:"color"`
	Archived bool    `json:"archived"`
}

func category(c app.CategoryRef) categoryDTO {
	return categoryDTO{ID: c.ID.String(), Name: c.Name, Icon: c.Icon, Color: c.Color, Archived: c.Archived}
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

type weekDTO struct {
	WeekStart            string       `json:"week_start"`
	WeekEnd              string       `json:"week_end"`
	TargetAmount         *int64       `json:"target_amount"`
	ActualAmount         int64        `json:"actual_amount"`
	Difference           *int64       `json:"difference"`
	RemainingTarget      *int64       `json:"remaining_target"`
	OverTarget           bool         `json:"over_target"`
	Status               string       `json:"status"`
	HasUntrackedSegments bool         `json:"has_untracked_segments"`
	Segments             []segmentDTO `json:"segments"`
}

func week(w domain.Week) weekDTO {
	segs := make([]segmentDTO, 0, len(w.Segments))
	for _, s := range w.Segments {
		segs = append(segs, segmentDTO{
			Period: s.Period.String(), SegmentStart: s.Start.String(), SegmentEnd: s.End.String(), DayCount: s.Days,
			TargetAmount: amount(s.Target), ActualAmount: int64(s.Actual), Status: s.Status,
		})
	}
	return weekDTO{
		WeekStart: w.Start.String(), WeekEnd: w.End.String(), TargetAmount: amount(w.Target), ActualAmount: int64(w.Actual),
		Difference: amount(w.Difference), RemainingTarget: amount(w.Remaining), OverTarget: w.Over, Status: w.Status,
		HasUntrackedSegments: w.Untracked, Segments: segs,
	}
}

type paceDayDTO struct {
	Date              string `json:"date"`
	CumulativeActual  *int64 `json:"cumulative_actual"`
	PlannedCumulative *int64 `json:"planned_cumulative"`
}

func toDashboard(d app.Dashboard) map[string]any {
	days := make([]paceDayDTO, 0, len(d.Pace.Days))
	for _, x := range d.Pace.Days {
		days = append(days, paceDayDTO{Date: x.Date.String(), CumulativeActual: amount(x.Cumulative), PlannedCumulative: amount(x.Planned)})
	}
	recent := make([]map[string]any, 0, len(d.Recent))
	for _, t := range d.Recent {
		recent = append(recent, map[string]any{
			"id": t.ID.String(), "transaction_date": t.Date.String(), "category": category(t.Category),
			"total_amount": int64(t.Total), "item_count": t.ItemCount, "title": t.Title,
		})
	}
	return map[string]any{
		"as_of":         d.AsOf.String(),
		"period":        d.Period.String(),
		"period_start":  d.Period.Start.String(),
		"period_end":    d.Period.End.String(),
		"is_transition": d.Period.Transition,
		"month": map[string]any{
			"budget_amount": amount(d.Month.Budget), "actual_amount": int64(d.Month.Actual), "remaining_amount": amount(d.Month.Remaining),
			"utilization_percent": percent(d.Month.Utilization), "over_budget": d.Month.Over,
		},
		"pace": map[string]any{
			"days_in_month": d.Pace.DaysInMonth, "days_elapsed": d.Pace.DaysElapsed, "actual_to_date": int64(d.Pace.ActualToDate),
			"planned_to_date": amount(d.Pace.PlannedToDate), "difference": amount(d.Pace.Difference), "days": days,
		},
		"current_week":         week(d.CurrentWeek),
		"previous_week_actual": int64(d.PreviousWeek),
		"week_change":          change(d.WeekChange),
		"category_breakdown":   shares(d.Categories),
		"recent_transactions":  recent,
		"savings": map[string]any{
			"income_amount": int64(d.Savings.Income), "spending_amount": int64(d.Savings.Spending),
			"net_amount": int64(d.Savings.Net), "savings_rate_percent": percent(d.Savings.Rate),
		},
	}
}

func (h *Handlers) dashboard(w http.ResponseWriter, r *http.Request) {
	a, ok := auth.ActorFrom(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.NotFound())
		return
	}
	d, err := h.Dashboard.Execute(r.Context(), a, r.URL.Query().Get("date"))
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toDashboard(d))
}

func change(c domain.Change) map[string]any {
	return map[string]any{"amount": int64(c.Amount), "percent": percent(c.Percent)}
}

type reportWeekDTO struct {
	weekDTO
	ChangeVsPrevious map[string]any `json:"change_vs_previous"`
}

func (h *Handlers) weekly(w http.ResponseWriter, r *http.Request) {
	a, ok := auth.ActorFrom(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.NotFound())
		return
	}
	q := r.URL.Query()
	rep, err := h.Weekly.Execute(r.Context(), a, q.Get("from"), q.Get("to"))
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	weeks := make([]reportWeekDTO, 0, len(rep.Weeks))
	for _, x := range rep.Weeks {
		weeks = append(weeks, reportWeekDTO{weekDTO: week(x.Week), ChangeVsPrevious: change(x.Change)})
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"from": rep.From.String(), "to": rep.To.String(), "weeks": weeks,
		"total_actual": int64(rep.TotalActual), "total_target": amount(rep.TotalTarget),
	})
}

func shares(rows []domain.Share[app.CategoryRef]) []map[string]any {
	out := make([]map[string]any, 0, len(rows))
	for _, c := range rows {
		out = append(out, map[string]any{"category": category(c.Category), "amount": int64(c.Amount), "percent": percent(&c.Percent)})
	}
	return out
}

func (h *Handlers) monthly(w http.ResponseWriter, r *http.Request) {
	a, ok := auth.ActorFrom(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.NotFound())
		return
	}
	rep, err := h.Monthly.Execute(r.Context(), a, r.URL.Query().Get("period"))
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	weeks := make([]weekDTO, 0, len(rep.Weeks))
	for _, x := range rep.Weeks {
		weeks = append(weeks, week(x))
	}
	items := make([]map[string]any, 0, len(rep.TopItems))
	for _, it := range rep.TopItems {
		items = append(items, map[string]any{"name": it.Name, "amount": int64(it.Amount), "times_bought": it.Times})
	}
	changes := make([]map[string]any, 0, len(rep.PriceChanges))
	for _, c := range rep.PriceChanges {
		changes = append(changes, map[string]any{
			"name": c.Name, "unit": c.Unit, "previous_unit_price": int64(c.Previous), "previous_date": c.PreviousDate.String(),
			"current_unit_price": int64(c.Current), "change": int64(c.Change),
		})
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"period": rep.Period.String(), "period_start": rep.Period.Start.String(), "period_end": rep.Period.End.String(),
		"is_transition": rep.Period.Transition, "budget_amount": amount(rep.Month.Budget), "actual_amount": int64(rep.Month.Actual),
		"remaining_amount": amount(rep.Month.Remaining), "utilization_percent": percent(rep.Month.Utilization),
		"category_breakdown": shares(rep.Categories), "weeks": weeks, "top_items": items, "price_changes": changes,
	})
}
