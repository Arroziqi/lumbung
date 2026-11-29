package httpserver

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"strings"

	"lumbung/services/api/internal/kernel/apperr"
)

// DecodeJSON decodes the request body into v. Malformed JSON becomes a 422
// `validation_failed` with field `body` (API guidelines §4.1); unknown fields are ignored.
func DecodeJSON(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return apperr.Validation(apperr.FieldError{Field: "body", Code: "too_long"})
		}
		return apperr.Validation(apperr.FieldError{Field: "body", Code: "invalid_format"})
	}
	return nil
}

// ClientIP returns the client address. With hops = 0 it is the TCP peer; with hops = n it
// is the address n entries from the right of X-Forwarded-For, i.e. the one recorded by
// the outermost of n trusted proxies (cross-cutting concerns §8). Invalid → zero Addr.
func ClientIP(r *http.Request, hops int) netip.Addr {
	if hops > 0 {
		var parts []string
		for _, h := range r.Header.Values("X-Forwarded-For") {
			for _, p := range strings.Split(h, ",") {
				if p = strings.TrimSpace(p); p != "" {
					parts = append(parts, p)
				}
			}
		}
		if i := len(parts) - hops; i >= 0 && i < len(parts) {
			if a, err := netip.ParseAddr(parts[i]); err == nil {
				return a.Unmap()
			}
		}
		return netip.Addr{}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	a, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}
	}
	return a.Unmap()
}
