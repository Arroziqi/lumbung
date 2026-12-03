package http

import (
	"net/http"
	"time"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/httpserver"
)

type telegramLinkDTO struct {
	Name     string  `json:"name"`
	Username *string `json:"username"`
	LinkedAt string  `json:"linked_at"`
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
	out := telegramStatusDTO{Available: st.Available, BotUsername: strPtr(st.BotUsername)}
	if l := st.Link; l != nil {
		out.Link = &telegramLinkDTO{Name: l.Name, Username: strPtr(l.Username), LinkedAt: l.LinkedAt.UTC().Format(time.RFC3339)}
	}
	httpserver.WriteJSON(w, http.StatusOK, out)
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
