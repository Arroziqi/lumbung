// Package http exposes the identity endpoints of contracts/openapi/openapi.yaml
// (/auth/*, /me). Handlers decode, call one use case and map the result.
package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/modules/identity/internal/app"
	"lumbung/services/api/internal/modules/identity/internal/domain"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/httpserver"
)

const (
	// CookieName is the refresh cookie (cross-cutting concerns §1).
	CookieName = "pfa_refresh"
	cookiePath = "/api/v1/auth"
	csrfHeader = "X-Requested-With"
	csrfValue  = "pfa-web"
)

// Handlers wires HTTP to the identity use cases.
type Handlers struct {
	Register      app.Register
	Login         app.Login
	Refresh       app.Refresh
	Logout        app.Logout
	RequestReset  app.RequestPasswordReset
	ResetPassword app.ResetPassword
	GetMe         app.GetMe
	UpdateProfile app.UpdateProfile
	Avatar        AvatarHandlers
	RequireAuth   func(http.Handler) http.Handler
	// CookieSecure sets the Secure attribute (always true outside local development).
	CookieSecure bool
	// TrustedProxyHops selects the client IP from X-Forwarded-For.
	TrustedProxyHops int
}

// Routes mounts the endpoints on the /api/v1 router.
func (h *Handlers) Routes(r chi.Router) {
	r.Post("/auth/register", h.register)
	r.Post("/auth/login", h.login)
	r.Post("/auth/refresh", h.refresh)
	r.Post("/auth/logout", h.logout)
	r.Post("/auth/password/forgot", h.forgot)
	r.Post("/auth/password/reset", h.reset)
	r.With(h.RequireAuth).Get("/me", h.me)
	r.With(h.RequireAuth).Patch("/me", h.updateMe)
	h.avatarRoutes(r)
}

type userDTO struct {
	ID        string  `json:"id"`
	Email     string  `json:"email"`
	FullName  string  `json:"full_name"`
	Locale    string  `json:"locale"`
	AvatarURL *string `json:"avatar_url"`
}

type authResponse struct {
	User        userDTO `json:"user"`
	AccessToken string  `json:"access_token"`
	TokenType   string  `json:"token_type"`
	ExpiresIn   int     `json:"expires_in"`
}

func toUser(u domain.User) userDTO {
	return userDTO{ID: u.ID.String(), Email: u.Email, FullName: u.FullName, Locale: u.Locale, AvatarURL: u.AvatarURL()}
}

func (h *Handlers) client(r *http.Request) app.Client {
	return app.Client{IP: httpserver.ClientIP(r, h.TrustedProxyHops), UserAgent: r.UserAgent()}
}

func (h *Handlers) writeSession(w http.ResponseWriter, status int, res app.SessionResult) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure comes from config; false is allowed only in APP_ENV=dev
		Name: CookieName, Value: res.RefreshToken, Path: cookiePath,
		MaxAge: int(res.RefreshExpiresIn.Seconds()), HttpOnly: true, Secure: h.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
	w.Header().Set("Cache-Control", "no-store")
	httpserver.WriteJSON(w, status, authResponse{
		User: toUser(res.User), AccessToken: res.AccessToken, TokenType: "Bearer", ExpiresIn: int(res.ExpiresIn.Seconds()),
	})
}

func (h *Handlers) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure from config, see writeSession
		Name: CookieName, Value: "", Path: cookiePath, MaxAge: -1, HttpOnly: true, Secure: h.CookieSecure, SameSite: http.SameSiteLaxMode})
}

func refreshToken(r *http.Request) string {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

// csrfOK enforces the X-Requested-With guard on cookie endpoints (API guidelines §8).
func csrfOK(w http.ResponseWriter, r *http.Request) bool {
	if r.Header.Get(csrfHeader) != csrfValue {
		httpserver.WriteError(w, r, apperr.Forbidden())
		return false
	}
	return true
}

func (h *Handlers) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		FullName string `json:"full_name"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	res, err := h.Register.Execute(r.Context(), app.RegisterCmd{Email: in.Email, Password: in.Password, FullName: in.FullName, Client: h.client(r)})
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeSession(w, http.StatusCreated, res)
}

func (h *Handlers) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	res, err := h.Login.Execute(r.Context(), app.LoginCmd{Email: in.Email, Password: in.Password, Client: h.client(r)})
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeSession(w, http.StatusOK, res)
}

func (h *Handlers) refresh(w http.ResponseWriter, r *http.Request) {
	if !csrfOK(w, r) {
		return
	}
	res, err := h.Refresh.Execute(r.Context(), refreshToken(r), h.client(r))
	if err != nil {
		if e, ok := apperr.As(err); ok && e.Kind == apperr.KindUnauthenticated {
			h.clearCookie(w)
		}
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeSession(w, http.StatusOK, res)
}

func (h *Handlers) logout(w http.ResponseWriter, r *http.Request) {
	if !csrfOK(w, r) {
		return
	}
	if err := h.Logout.Execute(r.Context(), refreshToken(r)); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) forgot(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email string `json:"email"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.RequestReset.Execute(r.Context(), in.Email, httpserver.ClientIP(r, h.TrustedProxyHops)); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (h *Handlers) reset(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.ResetPassword.Execute(r.Context(), in.Token, in.NewPassword); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) me(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.UserID(r.Context())
	u, err := h.GetMe.Execute(r.Context(), uid)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toUser(u))
}

// updateMe changes the caller's full name (SRS-PRF-001).
func (h *Handlers) updateMe(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.UserID(r.Context())
	var in struct {
		FullName string `json:"full_name"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	u, err := h.UpdateProfile.Execute(r.Context(), app.UpdateProfileCmd{UserID: uid, FullName: in.FullName})
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toUser(u))
}
