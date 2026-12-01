package http

import (
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity/internal/app"
	"lumbung/services/api/internal/modules/identity/internal/domain"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/httpserver"
)

// AvatarHandlers serves profile photos (ADR-0016, ADR-0023, SRS-PRF-002..004).
type AvatarHandlers struct {
	Put    app.PutAvatar
	Delete app.DeleteAvatar
	Get    app.GetAvatar
}

func (h *Handlers) avatarRoutes(r chi.Router) {
	r.With(h.RequireAuth).Put("/me/avatar", h.putAvatar)
	r.With(h.RequireAuth).Delete("/me/avatar", h.deleteAvatar)
	r.With(h.RequireAuth).Get("/users/{userId}/avatar", h.getAvatar)
}

func bodyError(code string) error {
	return apperr.Validation(apperr.FieldError{Field: "body", Code: code})
}

// putAvatar takes the raw image/webp body (≤ 200 KB) prepared by the client.
func (h *Handlers) putAvatar(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.UserID(r.Context())
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "image/webp" {
		httpserver.WriteError(w, r, bodyError("invalid_format"))
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, domain.AvatarMaxBytes+1))
	if err != nil {
		httpserver.WriteError(w, r, bodyError("too_long")) // the global body limit was hit
		return
	}
	u, err := h.Avatar.Put.Execute(r.Context(), uid, body)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toUser(u))
}

func (h *Handlers) deleteAvatar(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.UserID(r.Context())
	if err := h.Avatar.Delete.Execute(r.Context(), uid); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// getAvatar answers 404 to anyone who does not share a household with the user
// (SRS-PRF-004) and 304 when the caller already holds this version.
func (h *Handlers) getAvatar(w http.ResponseWriter, r *http.Request) {
	caller, _ := auth.UserID(r.Context())
	userID, err := ids.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		httpserver.WriteError(w, r, apperr.NotFound())
		return
	}
	a, err := h.Avatar.Get.Execute(r.Context(), caller, userID)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	etag := `"` + a.ETag + `"`
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	if matchesETag(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Content-Length", strconv.Itoa(len(a.Bytes)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(a.Bytes)
}

func matchesETag(header, etag string) bool {
	for _, v := range strings.Split(header, ",") {
		v = strings.TrimPrefix(strings.TrimSpace(v), "W/")
		if v == etag || v == "*" {
			return true
		}
	}
	return false
}
