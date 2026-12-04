package http

import (
	"net/http"
	"time"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/modules/capture/internal/app"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/httpserver"
)

type telegramLinkDTO struct {
	Name         string  `json:"name"`
	Username     *string `json:"username"`
	LinkedAt     string  `json:"linked_at"`
	RecapEnabled bool    `json:"recap_enabled"`
}

type telegramStatusDTO struct {
	Available   bool             `json:"available"`
	BotUsername *string          `json:"bot_username"`
	Link        *telegramLinkDTO `json:"link"`
}

// getTelegramLink is getTelegramLink (SRS-CHN-010, 011).
func (h *Handlers) getTelegramLink(w http.ResponseWriter, r *http.Request) {
	uid, ok := auth.UserID(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.Unauthenticated(""))
		return
	}
	st, err := h.TelegramStatus.Execute(r.Context(), uid)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, statusDTO(st))
}

func statusDTO(st app.TelegramStatus) telegramStatusDTO {
	out := telegramStatusDTO{Available: st.Available, BotUsername: strPtr(st.BotUsername)}
	if l := st.Link; l != nil {
		out.Link = &telegramLinkDTO{Name: l.Name, Username: strPtr(l.Username), LinkedAt: l.LinkedAt.UTC().Format(time.RFC3339), RecapEnabled: l.RecapEnabled}
	}
	return out
}

// updateTelegramLink is updateTelegramLink (SRS-RCP-004).
func (h *Handlers) updateTelegramLink(w http.ResponseWriter, r *http.Request) {
	uid, ok := auth.UserID(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.Unauthenticated(""))
		return
	}
	var in struct {
		RecapEnabled *bool `json:"recap_enabled"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if in.RecapEnabled == nil {
		httpserver.WriteError(w, r, apperr.Validation(apperr.FieldError{Field: "recap_enabled", Code: "required"}))
		return
	}
	st, err := h.SetRecap.Execute(r.Context(), uid, *in.RecapEnabled)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, statusDTO(st))
}

// createTelegramLinkCode is createTelegramLinkCode (SRS-CHN-001..003).
func (h *Handlers) createTelegramLinkCode(w http.ResponseWriter, r *http.Request) {
	uid, ok := auth.UserID(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.Unauthenticated(""))
		return
	}
	c, err := h.CreateLinkCode.Execute(r.Context(), uid)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, map[string]string{
		"code": c.Code, "deep_link": c.DeepLink, "expires_at": c.ExpiresAt.UTC().Format(time.RFC3339),
	})
}

// unlinkTelegram is unlinkTelegram (SRS-CHN-006).
func (h *Handlers) unlinkTelegram(w http.ResponseWriter, r *http.Request) {
	uid, ok := auth.UserID(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.Unauthenticated(""))
		return
	}
	if err := h.Unlink.Execute(r.Context(), uid); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
