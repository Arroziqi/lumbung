package httpserver

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/platform/logging"
)

// Problem is an RFC 9457 problem document with Lumbung extensions (API guidelines §4).
type Problem struct {
	Type      string              `json:"type"`
	Title     string              `json:"title"`
	Status    int                 `json:"status"`
	Detail    string              `json:"detail,omitempty"`
	Code      string              `json:"code"`
	RequestID string              `json:"request_id"`
	Errors    []apperr.FieldError `json:"errors,omitempty"`
}

var statusOf = map[apperr.Kind]int{
	apperr.KindValidation:      http.StatusUnprocessableEntity,
	apperr.KindUnauthenticated: http.StatusUnauthorized,
	apperr.KindForbidden:       http.StatusForbidden,
	apperr.KindNotFound:        http.StatusNotFound,
	apperr.KindConflict:        http.StatusConflict,
	apperr.KindBadRequest:      http.StatusBadRequest,
	apperr.KindRateLimited:     http.StatusTooManyRequests,
	apperr.KindUnavailable:     http.StatusServiceUnavailable,
	apperr.KindInternal:        http.StatusInternalServerError,
}

// WriteError writes err as problem+json. Non-apperr errors become internal_error and
// are logged with their cause; clients never see internal details.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	e, ok := apperr.As(err)
	if !ok {
		e = apperr.Internal(err)
	}
	status := statusOf[e.Kind]
	if status >= 500 {
		logging.From(r.Context()).Error("request failed", "code", e.Code, "err", err)
	}
	p := Problem{
		Type:      "https://errors.pfa.app/" + e.Code,
		Title:     http.StatusText(status),
		Status:    status,
		Code:      e.Code,
		RequestID: RequestID(r.Context()),
		Errors:    e.Fields,
	}
	if status < 500 {
		p.Detail = e.Message
	}
	if e.RetryAfter > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(e.RetryAfter.Seconds()))))
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(p)
}

// WriteJSON writes v as JSON with the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
