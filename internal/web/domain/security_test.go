package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/web/domain"
)

func TestResolveSecurityDefaultLoopbackGeneratesToken(t *testing.T) {
	cfg, err := domain.ResolveSecurity("", "")
	if err != nil {
		t.Fatalf("ResolveSecurity: %v", err)
	}
	if cfg.Addr != "127.0.0.1:8080" {
		t.Fatalf("Addr = %q, want 127.0.0.1:8080", cfg.Addr)
	}
	if !cfg.Loopback {
		t.Fatal("Loopback = false, want true")
	}
	if cfg.RequireAllAuth {
		t.Fatal("RequireAllAuth = true, want false on loopback")
	}
	if len(cfg.ReviewToken) != 64 {
		t.Fatalf("ReviewToken length = %d, want 64 hex characters", len(cfg.ReviewToken))
	}
	if strings.Trim(cfg.ReviewToken, "0123456789abcdef") != "" {
		t.Fatalf("ReviewToken = %q, want lowercase hex", cfg.ReviewToken)
	}
	for _, host := range []string{"localhost", "localhost:8080", "127.0.0.1:9090", "[::1]:8080", "127.0.0.2:1234"} {
		if !cfg.AllowedHost(host) {
			t.Errorf("AllowedHost(%q) = false, want true", host)
		}
	}
	for _, host := range []string{"", "evil.example", "evil.example:8080", "0.0.0.0:8080", "192.168.1.1"} {
		if cfg.AllowedHost(host) {
			t.Errorf("AllowedHost(%q) = true, want false", host)
		}
	}
}

func TestResolveSecurityNonLoopbackRequiresToken(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:8080", "192.168.1.5:9000", ":8080"} {
		if _, err := domain.ResolveSecurity(addr, ""); !errors.Is(err, domain.ErrTokenRequired) {
			t.Errorf("ResolveSecurity(%q, \"\") error = %v, want ErrTokenRequired", addr, err)
		}
	}
}

func TestResolveSecurityNonLoopbackWithToken(t *testing.T) {
	cfg, err := domain.ResolveSecurity("192.168.1.5:9000", "secret")
	if err != nil {
		t.Fatalf("ResolveSecurity: %v", err)
	}
	if cfg.Loopback {
		t.Fatal("Loopback = true, want false")
	}
	if !cfg.RequireAllAuth {
		t.Fatal("RequireAllAuth = false, want true")
	}
	if cfg.ReviewToken != "secret" {
		t.Fatalf("ReviewToken = %q, want secret", cfg.ReviewToken)
	}
	if !cfg.AllowedHost("192.168.1.5:9000") {
		t.Error("AllowedHost(configured address) = false, want true")
	}
	if !cfg.AllowedHost("192.168.1.5") {
		t.Error("AllowedHost(configured host) = false, want true")
	}
	if !cfg.AllowedHost("localhost:9000") {
		t.Error("AllowedHost(loopback) = false, want true")
	}
	if cfg.AllowedHost("evil.example") {
		t.Error("AllowedHost(evil.example) = true, want false")
	}
	if cfg.AllowedHost("192.168.1.6:9000") {
		t.Error("AllowedHost(other host) = true, want false")
	}
}

func TestResolveSecurityLoopbackWithExplicitToken(t *testing.T) {
	cfg, err := domain.ResolveSecurity("localhost:9090", "custom")
	if err != nil {
		t.Fatalf("ResolveSecurity: %v", err)
	}
	if !cfg.Loopback {
		t.Fatal("Loopback = false, want true")
	}
	if cfg.RequireAllAuth {
		t.Fatal("RequireAllAuth = true, want false")
	}
	if cfg.ReviewToken != "custom" {
		t.Fatalf("ReviewToken = %q, want custom", cfg.ReviewToken)
	}
}

func TestResolveSecurityBadAddress(t *testing.T) {
	if _, err := domain.ResolveSecurity("not-an-address", "token"); err == nil {
		t.Fatal("ResolveSecurity bad address error = nil, want error")
	}
}

func TestIsLoopbackHost(t *testing.T) {
	cases := map[string]bool{
		"localhost":    true,
		"LOCALHOST":    true,
		"127.0.0.1":    true,
		"127.10.0.1":   true,
		"::1":          true,
		"[::1]":        true,
		"":             false,
		"0.0.0.0":      false,
		"::":           false,
		"192.168.1.5":  false,
		"evil.example": false,
	}
	for host, want := range cases {
		if got := domain.IsLoopbackHost(host); got != want {
			t.Errorf("IsLoopbackHost(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestValidationErrorCategories(t *testing.T) {
	err := domain.NewValidationError("CHECK_FAILED", "specification check failed", "a", "b")
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatal("errors.Is(err, ErrValidation) = false, want true")
	}
	var derr *domain.Error
	if !errors.As(err, &derr) {
		t.Fatal("errors.As(*domain.Error) = false, want true")
	}
	if derr.Code != "CHECK_FAILED" || derr.Message != "specification check failed" {
		t.Fatalf("concrete error = %s: %s", derr.Code, derr.Message)
	}
	var verr *domain.ValidationError
	if !errors.As(err, &verr) || len(verr.Details) != 2 {
		t.Fatalf("ValidationError details = %v, want 2 entries", verr)
	}
}
