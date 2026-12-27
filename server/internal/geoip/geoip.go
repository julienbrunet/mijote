// Package geoip resolves the origin (country, organisation/ASN) of an IP
// address for the admin journal, from the DB-IP Lite databases embedded in
// the binary by CI (.github/scripts/fetch-geoip.sh, CC BY 4.0, attribution
// in the journal page). Resolution is fully local — no outbound call —
// cached, and degrades to "unknown" when the databases are absent (local
// development) instead of failing the page.
package geoip

import (
	"embed"
	"fmt"
	"log/slog"
	"net/netip"
	"sync"

	"github.com/oschwald/maxminddb-golang/v2"
)

//go:embed all:geoip
var databases embed.FS

// Resolver looks up address origins in the embedded databases.
type Resolver struct {
	country *maxminddb.Reader
	asn     *maxminddb.Reader

	mu    sync.Mutex
	cache map[string]string
}

// New opens the embedded databases; missing or unreadable ones are logged
// and simply leave origins unresolved.
func New() *Resolver {
	return &Resolver{
		country: open("geoip/dbip-country-lite.mmdb"),
		asn:     open("geoip/dbip-asn-lite.mmdb"),
		cache:   map[string]string{},
	}
}

func open(name string) *maxminddb.Reader {
	data, err := databases.ReadFile(name)
	if err != nil {
		slog.Info("geoip database absent, address origins unresolved", "file", name)
		return nil
	}
	r, err := maxminddb.OpenBytes(data)
	if err != nil {
		slog.Warn("geoip database unreadable, address origins unresolved", "file", name, "err", err)
		return nil
	}
	return r
}

// Available reports whether at least one database is embedded.
func (r *Resolver) Available() bool { return r.country != nil || r.asn != nil }

// Origin returns e.g. "États-Unis · AS396982 Google LLC", "Réseau local",
// or "" when the origin is unknown.
func (r *Resolver) Origin(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ""
	}
	addr = addr.Unmap()
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsUnspecified() {
		return "Réseau local"
	}
	r.mu.Lock()
	if cached, ok := r.cache[ip]; ok {
		r.mu.Unlock()
		return cached
	}
	r.mu.Unlock()

	origin := r.lookup(addr)

	r.mu.Lock()
	if len(r.cache) > 4096 {
		r.cache = map[string]string{}
	}
	r.cache[ip] = origin
	r.mu.Unlock()
	return origin
}

func (r *Resolver) lookup(addr netip.Addr) string {
	var country, org string
	if r.country != nil {
		var rec struct {
			Country struct {
				Names map[string]string `maxminddb:"names"`
			} `maxminddb:"country"`
		}
		if err := r.country.Lookup(addr).Decode(&rec); err == nil {
			country = rec.Country.Names["fr"]
			if country == "" {
				country = rec.Country.Names["en"]
			}
		}
	}
	if r.asn != nil {
		var rec struct {
			Number       uint   `maxminddb:"autonomous_system_number"`
			Organization string `maxminddb:"autonomous_system_organization"`
		}
		if err := r.asn.Lookup(addr).Decode(&rec); err == nil && rec.Number > 0 {
			org = fmt.Sprintf("AS%d %s", rec.Number, rec.Organization)
		}
	}
	switch {
	case country != "" && org != "":
		return country + " · " + org
	case country != "":
		return country
	default:
		return org
	}
}
