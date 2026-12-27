package probe

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIsProbePath(t *testing.T) {
	probes := []string{
		"/.env", "/api/.env", "/api/config.json", "/api/config.js", "/api/env.js",
		"/.git/config", "/wp-admin/", "/wp-login.php", "/phpmyadmin/index.php",
		"/actuator/env", "/.env.local", "/backup.sql", "/index.php",
		"/%2eenv", "/%252eenv", "/API/CONFIG.JSON", "/a/../.env", "/.aws/credentials",
		"/swagger-ui/index.html", "/debug/pprof/", "/.htpasswd",
	}
	for _, p := range probes {
		if !IsProbePath(p) {
			t.Errorf("IsProbePath(%q) = false, want true", p)
		}
	}
	legit := []string{
		"/", "/app/", "/app/admin/journal", "/api/v1/menu", "/api/versions",
		"/healthz", "/invite/abc", "/app/planner.js", "/api/v1/recipes/123/image",
		"/.well-known/security.txt",
	}
	for _, p := range legit {
		if IsProbePath(p) {
			t.Errorf("IsProbePath(%q) = true, want false", p)
		}
	}
}

type harness struct {
	guard  *Guard
	events []string
	now    time.Time
	auth   bool
}

func newHarness() *harness {
	h := &harness{now: time.Date(2026, 12, 27, 8, 0, 0, 0, time.UTC)}
	h.guard = New(DefaultConfig(), func(event, detail, ip, ua string) {
		h.events = append(h.events, event)
	})
	h.guard.now = func() time.Time { return h.now }
	return h
}

func (h *harness) get(ip, path string) *httptest.ResponseRecorder {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	handler := h.guard.Middleware(
		func(r *http.Request) string { return ip },
		func(r *http.Request) bool { return h.auth },
		next)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestProbeBlocking(t *testing.T) {
	h := newHarness()
	ip := "203.0.113.7"
	for i := range 3 {
		if rec := h.get(ip, "/.env"); rec.Code != http.StatusNotFound {
			t.Fatalf("probe %d: status %d, want 404", i, rec.Code)
		}
	}
	// Blocked now: even a legit anonymous path gets 429 + Retry-After.
	rec := h.get(ip, "/api/v1/menu")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("blocked: status %d retry-after %q", rec.Code, rec.Header().Get("Retry-After"))
	}
	// Authenticated traffic always passes, even from a blocked address.
	h.auth = true
	if rec := h.get(ip, "/api/v1/menu"); rec.Code != http.StatusOK {
		t.Fatalf("authenticated from blocked ip: status %d", rec.Code)
	}
	h.auth = false
	// After the block expires, legit traffic passes again; a new probe burst
	// doubles the block.
	h.now = h.now.Add(61 * time.Minute)
	if rec := h.get(ip, "/api/v1/menu"); rec.Code != http.StatusOK {
		t.Fatalf("after block expiry: status %d", rec.Code)
	}
	for range 3 {
		h.get(ip, "/.git/config")
	}
	h.now = h.now.Add(61 * time.Minute)
	if rec := h.get(ip, "/api/v1/menu"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second offense should block 2h, still blocked after 61m: status %d", rec.Code)
	}
	blocks := 0
	for _, e := range h.events {
		if e == "probe_blocked" {
			blocks++
		}
	}
	if blocks != 2 {
		t.Fatalf("probe_blocked events = %d, want 2 (%v)", blocks, h.events)
	}
}

func TestLocalNeverBlocked(t *testing.T) {
	h := newHarness()
	for _, ip := range []string{"127.0.0.1", "192.168.1.20", "10.0.0.5", "::1", "fd00::1"} {
		for range 5 {
			if rec := h.get(ip, "/.env"); rec.Code != http.StatusOK {
				t.Fatalf("local %s probe: status %d, want pass-through", ip, rec.Code)
			}
		}
	}
	if len(h.events) != 0 {
		t.Fatalf("local probes journaled: %v", h.events)
	}
}

func TestJournalCap(t *testing.T) {
	h := newHarness()
	h.guard.cfg.Threshold = 100 // never block: journal cap only
	for range 12 {
		h.get("198.51.100.9", "/.env")
	}
	if len(h.events) != 5 {
		t.Fatalf("journaled probes = %d, want cap 5", len(h.events))
	}
}
