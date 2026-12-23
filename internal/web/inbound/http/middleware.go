package http

import (
	"crypto/sha256"
	"crypto/subtle"
	"mime"
	"net/http"
	"net/url"
	"strings"

	"github.com/JLugagne/tropis/internal/pkg/httpjson"
	"github.com/JLugagne/tropis/internal/web/domain"
)

const defaultCSP = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

// withSecurity applies security headers and checks in order: Host, Origin on
// mutations, JSON Content-Type on API mutations and Bearer authentication.
// @implements(WEB-SEC-002#41a69bf6, WEB-SEC-003#4ee6892b)
func withSecurity(next http.Handler, cfg domain.SecurityConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", defaultCSP)
		if !cfg.AllowedHost(r.Host) {
			httpjson.Error(w, r, http.StatusForbidden, "FORBIDDEN", "host is not allowed")
			return
		}
		if cfg.DisableReviewAuth && cfg.Loopback && !cfg.RequireAllAuth {
			w.Header().Set("X-Tropis-Review-Auth", "none")
		} else {
			w.Header().Set("X-Tropis-Review-Auth", "required")
		}
		if isMutation(r.Method) {
			if origin := r.Header.Get("Origin"); origin != "" && !originAllowed(origin, r.Host) {
				httpjson.Error(w, r, http.StatusForbidden, "FORBIDDEN", "cross-origin request is not allowed")
				return
			}
		}
		if requiresJSONContentType(r) && !isJSONContentType(r.Header.Get("Content-Type")) {
			httpjson.Error(w, r, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Content-Type must be application/json")
			return
		}
		if authRequired(r, cfg) && !bearerValid(r.Header.Get("Authorization"), cfg.ReviewToken) {
			httpjson.Error(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isMutation(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func requiresJSONContentType(r *http.Request) bool {
	switch r.Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
		return strings.HasPrefix(r.URL.Path, "/api/")
	default:
		return false
	}
}

func isJSONContentType(raw string) bool {
	if strings.TrimSpace(raw) == "" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(raw)
	if err != nil {
		return false
	}
	return strings.EqualFold(mediaType, "application/json")
}

func originAllowed(origin, host string) bool {
	trimmed := strings.TrimSpace(origin)
	if trimmed == "" || strings.EqualFold(trimmed, "null") {
		return false
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" {
		return false
	}
	if !strings.EqualFold(parsed.Scheme, "http") && !strings.EqualFold(parsed.Scheme, "https") {
		return false
	}
	if parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return false
	}
	return strings.EqualFold(parsed.Host, host)
}

func authRequired(r *http.Request, cfg domain.SecurityConfig) bool {
	if cfg.RequireAllAuth {
		return strings.HasPrefix(r.URL.Path, "/api/") || isMutation(r.Method)
	}
	if !isMutation(r.Method) {
		return false
	}
	if cfg.DisableReviewAuth && cfg.Loopback {
		return false
	}
	return true
}

func bearerValid(header, expected string) bool {
	if expected == "" {
		return false
	}
	scheme, value, ok := strings.Cut(strings.TrimSpace(header), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return false
	}
	provided := strings.TrimSpace(value)
	if provided == "" {
		return false
	}
	expectedSum := sha256.Sum256([]byte(expected))
	providedSum := sha256.Sum256([]byte(provided))
	return subtle.ConstantTimeCompare(expectedSum[:], providedSum[:]) == 1
}
