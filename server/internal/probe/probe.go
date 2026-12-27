// Package probe detects automated scans for sensitive files (.env, .git,
// wp-admin, config dumps…) and temporarily blocks the anonymous addresses
// that insist. State lives in memory and resets on restart, like the login
// rate limiter; the journal (auth_event) keeps the trace.
package probe

import (
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Config holds the blocking thresholds (environment-tunable, see config).
type Config struct {
	Threshold int           // probes within Window that trigger a block
	Window    time.Duration // sliding probe-counting window
	Block     time.Duration // first block duration, doubled per offense
	MaxBlock  time.Duration // block duration cap
}

// DefaultConfig: 3 probes in 10 minutes block for 1 hour, doubling to 24 h.
func DefaultConfig() Config {
	return Config{Threshold: 3, Window: 10 * time.Minute, Block: time.Hour, MaxBlock: 24 * time.Hour}
}

// Journal records a security event (probe, block) for the admin journal.
// detail is a short human-readable note; implementations must not fail the
// request.
type Journal func(event, detail, ip, userAgent string)

// Authenticated reports whether the request carries a valid session or token.
// It is only called for probe paths and blocked addresses, never on the hot
// path, so it may hit the database.
type Authenticated func(r *http.Request) bool

type entry struct {
	probes       []time.Time
	blockedUntil time.Time
	offenses     int
	journalDay   string
	journalCount int
}

// Guard is the probe-blocking middleware state.
type Guard struct {
	cfg     Config
	journal Journal
	now     func() time.Time

	mu      sync.Mutex
	entries map[string]*entry
}

// New builds a Guard; a nil journal only logs nothing.
func New(cfg Config, journal Journal) *Guard {
	if cfg.Threshold <= 0 {
		cfg = DefaultConfig()
	}
	if journal == nil {
		journal = func(string, string, string, string) {}
	}
	return &Guard{cfg: cfg, journal: journal, now: time.Now, entries: map[string]*entry{}}
}

// Middleware wraps next. clientIP resolves the real client address (trusted
// proxies already applied); authenticated lets valid sessions and tokens
// through even from a blocked address, so the family is never locked out by
// a shared or reassigned address. Loopback and private-network clients are
// never blocked nor journaled.
func (g *Guard) Middleware(clientIP func(*http.Request) string, authenticated Authenticated, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if isLocal(ip) {
			next.ServeHTTP(w, r)
			return
		}
		probe := IsProbePath(r.URL.Path)
		if wait := g.blockedFor(ip); wait > 0 {
			if authenticated(r) {
				next.ServeHTTP(w, r)
				return
			}
			w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, `{"error":"too_many_requests","message":"adresse temporairement bloquée"}`+"\n")
			return
		}
		if probe {
			if authenticated(r) {
				next.ServeHTTP(w, r)
				return
			}
			g.record(ip, r)
			// Uniform 404, indistinguishable from an unknown route.
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (g *Guard) blockedFor(ip string) time.Duration {
	g.mu.Lock()
	defer g.mu.Unlock()
	e := g.entries[ip]
	if e == nil {
		return 0
	}
	if wait := e.blockedUntil.Sub(g.now()); wait > 0 {
		return wait
	}
	return 0
}

// record counts one probe, journals it (capped per address and day so a scan
// cannot flood the journal) and starts a block at the threshold.
func (g *Guard) record(ip string, r *http.Request) {
	now := g.now()
	g.mu.Lock()
	e := g.entries[ip]
	if e == nil {
		if len(g.entries) > 10000 { // memory guard: drop expired entries
			for k, v := range g.entries {
				if now.After(v.blockedUntil) && (len(v.probes) == 0 || now.Sub(v.probes[len(v.probes)-1]) > g.cfg.Window) {
					delete(g.entries, k)
				}
			}
		}
		e = &entry{}
		g.entries[ip] = e
	}
	cutoff := now.Add(-g.cfg.Window)
	kept := e.probes[:0]
	for _, t := range e.probes {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	e.probes = append(kept, now)
	count := len(e.probes)
	day := now.Format("2006-01-02")
	if e.journalDay != day {
		e.journalDay, e.journalCount = day, 0
	}
	journalProbe := e.journalCount < 5
	if journalProbe {
		e.journalCount++
	}
	blocked := false
	var blockFor time.Duration
	if count >= g.cfg.Threshold && now.After(e.blockedUntil) {
		e.offenses++
		blockFor = g.cfg.Block << (e.offenses - 1)
		if blockFor > g.cfg.MaxBlock || blockFor <= 0 {
			blockFor = g.cfg.MaxBlock
		}
		e.blockedUntil = now.Add(blockFor)
		e.probes = nil
		blocked = true
	}
	g.mu.Unlock()

	if journalProbe {
		g.journal("probe_detected", fmt.Sprintf("%s %s (%d sondage(s) en %s)", r.Method, truncate(r.URL.Path, 120), count, g.cfg.Window), ip, r.UserAgent())
	}
	if blocked {
		g.journal("probe_blocked", fmt.Sprintf("adresse bloquée %s après %d sondages (récidive n°%d)", blockFor.Round(time.Minute), count, e.offenses), ip, r.UserAgent())
	}
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}

// isLocal reports loopback, private and link-local addresses, which are
// never blocked: the family on its own network cannot lock itself out.
func isLocal(ip string) bool {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	return addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsUnspecified()
}

// sensitiveSegments are path segments that only scanners ask for: secret
// files, VCS metadata, other software's admin consoles and debug endpoints.
// None of them exists in Mijote, so an anonymous request for one is a probe.
var sensitiveSegments = map[string]bool{
	".env": true, ".git": true, ".svn": true, ".hg": true, ".aws": true,
	".ssh": true, ".htaccess": true, ".htpasswd": true, ".DS_Store": true,
	"wp-admin": true, "wp-login.php": true, "wp-content": true, "wp-includes": true,
	"phpmyadmin": true, "pma": true, "adminer": true, "actuator": true,
	"cgi-bin": true, "xmlrpc.php": true, "server-status": true,
	"config.json": true, "config.js": true, "env.js": true, "credentials": true,
	"id_rsa": true, "id_ed25519": true, "backup.sql": true, "dump.sql": true,
	"swagger": true, "swagger-ui": true, "openapi.json": true, "api-docs": true,
	"graphql": true, "metrics": true, "pprof": true, "debug": true,
	"vendor": true, "node_modules": true, ".well-known": false,
}

// IsProbePath reports whether a path looks like a scan for sensitive files
// or foreign admin consoles. Matching is case-insensitive and sees through
// percent-encoding and dot segments.
func IsProbePath(p string) bool {
	for range 3 {
		u, err := url.PathUnescape(p)
		if err != nil || u == p {
			break
		}
		p = u
	}
	p = path.Clean("/" + strings.ReplaceAll(p, "\\", "/"))
	lower := strings.ToLower(p)
	if strings.HasSuffix(lower, ".php") || strings.HasSuffix(lower, ".sql") ||
		strings.HasSuffix(lower, ".bak") || strings.HasSuffix(lower, ".old") ||
		strings.HasSuffix(lower, ".swp") || strings.HasSuffix(lower, "~") {
		return true
	}
	for _, seg := range strings.Split(lower, "/") {
		if seg == "" {
			continue
		}
		if sensitiveSegments[seg] {
			return true
		}
		// .env.local, .env.production, config.php.bak…
		if strings.HasPrefix(seg, ".env.") || strings.HasPrefix(seg, ".git") && seg != ".github" {
			return true
		}
	}
	return false
}
