// Package http exposes the household endpoints of contracts/openapi/openapi.yaml
// (/me/households, /households…). Handlers decode, call one use case and map the result.
package http

import (
	"net/http"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/ids"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/modules/household/internal/app"
	"lumbung/services/api/internal/modules/household/internal/domain"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/httpserver"
)

// Handlers wires HTTP to the household use cases.
type Handlers struct {
	Create     app.CreateHousehold
	ListMine   app.ListMyHouseholds
	Get        app.GetHousehold
	Update     app.UpdateHousehold
	Members    app.ListMembers
	ChangeRole app.ChangeMemberRole
	Remove     app.RemoveMember

	CreateInvitation app.CreateInvitation
	ListInvitations  app.ListInvitations
	RevokeInvitation app.RevokeInvitation
	Preview          app.PreviewInvitation
	Accept           app.AcceptInvitation
	ResendInvitation app.ResendInvitation
	TrustedProxyHops int
	RequireAuth      func(http.Handler) http.Handler
	RequireMember    func(http.Handler) http.Handler
}

// Routes mounts the endpoints on the /api/v1 router (backend architecture §6).
func (h *Handlers) Routes(r chi.Router) {
	r.With(h.RequireAuth).Get("/me/households", h.listMine)
	r.With(h.RequireAuth).Post("/households", h.create)
	r.Route("/households/{householdId}", func(r chi.Router) {
		r.Use(h.RequireAuth, h.RequireMember)
		r.Get("/", h.get)
		r.Patch("/", h.update)
		r.Get("/members", h.members)
		r.Patch("/members/{memberId}", h.changeRole)
		r.Delete("/members/{memberId}", h.remove)
		r.Get("/invitations", h.listInvitations)
		r.Post("/invitations", h.createInvitation)
		r.Delete("/invitations/{invitationId}", h.revokeInvitation)
		r.Post("/invitations/{invitationId}/resend", h.resendInvitation)
	})
	r.Post("/invitations/preview", h.preview)
	r.With(h.RequireAuth).Post("/invitations/accept", h.accept)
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
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	m, err := h.Get.Execute(r.Context(), a)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toDTO(m))
}

func actorOf(w http.ResponseWriter, r *http.Request) (actor.Actor, bool) {
	a, ok := auth.ActorFrom(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.NotFound())
	}
	return a, ok
}

// memberID parses {memberId}; a malformed ID is a member that does not exist.
func memberID(w http.ResponseWriter, r *http.Request) (ids.ID, bool) {
	id, err := ids.Parse(chi.URLParam(r, "memberId"))
	if err != nil {
		httpserver.WriteError(w, r, apperr.NotFound())
		return ids.ID{}, false
	}
	return id, true
}

func (h *Handlers) update(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	var in struct {
		Name     *string `json:"name"`
		Timezone *string `json:"timezone"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	m, err := h.Update.Execute(r.Context(), a, app.UpdateCmd{Name: in.Name, Timezone: in.Timezone})
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toDTO(m))
}

type memberDTO struct {
	ID        string  `json:"id"`
	UserID    string  `json:"user_id"`
	FullName  string  `json:"full_name"`
	Email     string  `json:"email"`
	Role      string  `json:"role"`
	AvatarURL *string `json:"avatar_url"`
	JoinedAt  string  `json:"joined_at"`
}

func toMember(v app.MemberView) memberDTO {
	return memberDTO{
		ID: v.ID.String(), UserID: v.UserID.String(), FullName: v.User.FullName, Email: v.User.Email,
		Role: string(v.Role), AvatarURL: v.User.AvatarURL, JoinedAt: v.JoinedAt.UTC().Format(time.RFC3339),
	}
}

func (h *Handlers) members(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	list, err := h.Members.Execute(r.Context(), a)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	out := make([]memberDTO, 0, len(list))
	for _, v := range list {
		out = append(out, toMember(v))
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": out})
}

func (h *Handlers) changeRole(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	id, ok := memberID(w, r)
	if !ok {
		return
	}
	var in struct {
		Role string `json:"role"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	v, err := h.ChangeRole.Execute(r.Context(), a, app.ChangeRoleCmd{MemberID: id, Role: in.Role})
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toMember(v))
}

func (h *Handlers) remove(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	id, ok := memberID(w, r)
	if !ok {
		return
	}
	if err := h.Remove.Execute(r.Context(), a, id); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type invitationDTO struct {
	ID         string  `json:"id"`
	Kind       string  `json:"kind"`
	Email      *string `json:"email"`
	Status     string  `json:"status"`
	InvitedBy  string  `json:"invited_by"`
	ExpiresAt  string  `json:"expires_at"`
	LastSentAt *string `json:"last_sent_at"`
	CreatedAt  string  `json:"created_at"`
}

func rfc3339(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func toInvitation(i domain.Invitation) invitationDTO {
	var sent *string
	if i.LastSentAt != nil {
		v := rfc3339(*i.LastSentAt)
		sent = &v
	}
	return invitationDTO{
		ID: i.ID.String(), Kind: i.Kind, Email: i.Email, Status: i.Status, InvitedBy: i.InvitedBy.String(),
		ExpiresAt: rfc3339(i.ExpiresAt), LastSentAt: sent, CreatedAt: rfc3339(i.CreatedAt),
	}
}

func (h *Handlers) listInvitations(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	list, err := h.ListInvitations.Execute(r.Context(), a, r.URL.Query().Get("status"))
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	out := make([]invitationDTO, 0, len(list))
	for _, i := range list {
		out = append(out, toInvitation(i))
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": out})
}

func (h *Handlers) createInvitation(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	var in struct {
		Email          *string `json:"email"`
		ExpiresInHours *int    `json:"expires_in_hours"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	c, err := h.CreateInvitation.Execute(r.Context(), a, app.CreateInvitationCmd{Email: in.Email, ExpiresInHours: in.ExpiresInHours})
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	writeCreated(w, http.StatusCreated, c)
}

func writeCreated(w http.ResponseWriter, status int, c app.CreatedInvitation) {
	w.Header().Set("Cache-Control", "no-store") // the link is a secret shown once
	httpserver.WriteJSON(w, status, struct {
		invitationDTO
		URL           string `json:"invitation_url"`
		EmailDelivery string `json:"email_delivery"`
	}{toInvitation(c.Invitation), c.URL, c.Delivery})
}

func (h *Handlers) resendInvitation(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	id, err := ids.Parse(chi.URLParam(r, "invitationId"))
	if err != nil {
		httpserver.WriteError(w, r, apperr.NotFound())
		return
	}
	c, err := h.ResendInvitation.Execute(r.Context(), a, id)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	writeCreated(w, http.StatusOK, c)
}

func (h *Handlers) revokeInvitation(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	id, err := ids.Parse(chi.URLParam(r, "invitationId"))
	if err != nil {
		httpserver.WriteError(w, r, apperr.NotFound())
		return
	}
	if err := h.RevokeInvitation.Execute(r.Context(), a, id); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// token decodes InvitationTokenRequest; a missing or malformed token is invalid (BR-012).
func token(w http.ResponseWriter, r *http.Request) (string, bool) {
	var in struct {
		Token string `json:"token"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return "", false
	}
	if n := len(in.Token); n < 20 || n > 100 {
		httpserver.WriteError(w, r, domain.InvitationInvalid())
		return "", false
	}
	return in.Token, true
}

func (h *Handlers) preview(w http.ResponseWriter, r *http.Request) {
	t, ok := token(w, r)
	if !ok {
		return
	}
	p, err := h.Preview.Execute(r.Context(), t, httpserver.ClientIP(r, h.TrustedProxyHops))
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"household_name": p.HouseholdName, "inviter_name": p.InviterName, "kind": p.Kind,
		"email_hint": p.EmailHint, "expires_at": rfc3339(p.ExpiresAt),
	})
}

func (h *Handlers) accept(w http.ResponseWriter, r *http.Request) {
	t, ok := token(w, r)
	if !ok {
		return
	}
	uid, _ := auth.UserID(r.Context())
	m, err := h.Accept.Execute(r.Context(), uid, t, httpserver.ClientIP(r, h.TrustedProxyHops))
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toDTO(m))
}
