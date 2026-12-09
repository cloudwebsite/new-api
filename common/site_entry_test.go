package common

import (
	"strings"
	"testing"
)

func TestNormalizeLoginPath(t *testing.T) {
	t.Parallel()

	normalized, err := NormalizeLoginPath("")
	if err != nil {
		t.Fatalf("empty path: %v", err)
	}
	if normalized != DefaultLoginPath {
		t.Fatalf("got %q, want %q", normalized, DefaultLoginPath)
	}

	normalized, err = NormalizeLoginPath("/manage-login")
	if err != nil {
		t.Fatalf("manage-login: %v", err)
	}
	if normalized != "/manage-login" {
		t.Fatalf("got %q", normalized)
	}

	normalized, err = NormalizeLoginPath("/admin/login")
	if err != nil {
		t.Fatalf("admin/login: %v", err)
	}
	if normalized != "/admin/login" {
		t.Fatalf("got %q", normalized)
	}

	if _, err = NormalizeLoginPath("/api/secret"); err == nil {
		t.Fatal("expected reserved path error")
	}
	if _, err = NormalizeLoginPath("../x"); err == nil {
		t.Fatal("expected .. error")
	}
	if _, err = NormalizeLoginPath("manage-login"); err == nil {
		t.Fatal("expected missing slash error")
	}
}

func TestInjectLoginPageMarker(t *testing.T) {
	t.Parallel()

	html := []byte("<html><head><title>x</title></head><body></body></html>")
	out := string(InjectLoginPageMarker(html))
	if !strings.Contains(out, "__NEW_API_LOGIN_PAGE__") {
		t.Fatal("missing login page marker")
	}
	if strings.Contains(out, "/manage-login") {
		t.Fatal("marker must not include login path")
	}
}
