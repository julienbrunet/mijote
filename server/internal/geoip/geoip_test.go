package geoip

import "testing"

func TestOriginLocalAndUnknown(t *testing.T) {
	r := New()
	if got := r.Origin("192.168.1.20"); got != "Réseau local" {
		t.Fatalf("local origin = %q", got)
	}
	if got := r.Origin("not-an-ip"); got != "" {
		t.Fatalf("invalid origin = %q", got)
	}
	// With the CI-embedded databases, a well-known address resolves; without
	// them (local dev) it degrades to unknown. Either way it must not fail.
	t.Logf("8.8.8.8 origin: %q (available=%v)", r.Origin("8.8.8.8"), r.Available())
	if r.Available() && r.Origin("8.8.8.8") == "" {
		t.Fatal("databases embedded but 8.8.8.8 unresolved")
	}
}
