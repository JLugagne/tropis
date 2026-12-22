package domain

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"strings"
)

// ErrTokenRequired is returned when a non-loopback listen address has no token.
var ErrTokenRequired = errors.New("web: a token is required for a non-loopback listen address")

// ErrNoTokenNonLoopback is returned when --no-token is used on a non-loopback listen address.
var ErrNoTokenNonLoopback = errors.New("web: --no-token is allowed only on loopback addresses")

// ErrTokenConflict is returned when both --token and --no-token are set.
var ErrTokenConflict = errors.New("web: --token and --no-token cannot be used together")

// SecurityConfig is the resolved HTTP security policy of the local server.
type SecurityConfig struct {
	// Addr is the effective listen address.
	Addr string
	// Loopback reports whether the listen address is a loopback address.
	Loopback bool
	// ReviewToken is the Bearer token required by review endpoints and, on
	// non-loopback addresses, by every mutation.
	ReviewToken string
	// DisableReviewAuth disables Bearer token checks on review endpoints on loopback.
	DisableReviewAuth bool
	// RequireAllAuth makes every mutation require ReviewToken.
	RequireAllAuth bool
	// AllowedHosts lists non-loopback host names accepted by the Host check.
	// Loopback host names are always accepted.
	AllowedHosts []string
}

// ResolveSecurity computes the security configuration for a listen address and
// an optional token. It generates a random review token for loopback addresses
// without a token and refuses a non-loopback address without a token.
func ResolveSecurity(addr, token string) (SecurityConfig, error) {
	return ResolveSecurityWithOptions(addr, token, false)
}

// ResolveSecurityWithOptions computes the security configuration for a listen
// address, an optional token and an optional loopback-only --no-token flag.
func ResolveSecurityWithOptions(addr, token string, noToken bool) (SecurityConfig, error) {
	if noToken && token != "" {
		return SecurityConfig{}, ErrTokenConflict
	}
	if strings.TrimSpace(addr) == "" {
		addr = "127.0.0.1:8080"
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return SecurityConfig{}, fmt.Errorf("web: invalid listen address %q: %w", addr, err)
	}
	loopback := IsLoopbackHost(host)
	if !loopback && noToken {
		return SecurityConfig{}, ErrNoTokenNonLoopback
	}
	if !loopback && token == "" {
		return SecurityConfig{}, ErrTokenRequired
	}
	reviewToken := token
	if loopback && !noToken && reviewToken == "" {
		reviewToken, err = randomToken()
		if err != nil {
			return SecurityConfig{}, fmt.Errorf("web: generate review token: %w", err)
		}
	}
	cfg := SecurityConfig{
		Addr:              addr,
		Loopback:          loopback,
		ReviewToken:       reviewToken,
		DisableReviewAuth: loopback && noToken,
		RequireAllAuth:    !loopback,
	}
	if !loopback {
		cfg.AllowedHosts = []string{strings.ToLower(host)}
	}
	return cfg, nil
}

// AllowedHost reports whether a Host or Origin host value is accepted. Loopback
// hosts are always accepted; other hosts must match AllowedHosts.
func (c SecurityConfig) AllowedHost(raw string) bool {
	host := hostnameOnly(raw)
	if host == "" {
		return false
	}
	if IsLoopbackHost(host) {
		return true
	}
	for _, allowed := range c.AllowedHosts {
		if strings.EqualFold(hostnameOnly(allowed), host) {
			return true
		}
	}
	return false
}

// IsLoopbackHost reports whether host is localhost or a loopback IP literal.
// An empty host, 0.0.0.0 and :: are not loopback.
func IsLoopbackHost(host string) bool {
	host = strings.TrimSpace(host)
	if host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func hostnameOnly(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(raw); err == nil {
		return host
	}
	if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
		return raw[1 : len(raw)-1]
	}
	return raw
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
