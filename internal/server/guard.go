package server

import (
	"context"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/xpresstoparadise/coop-cli/internal/core"
)

// Server hardening (issue #12): rate limits, metrics, backups.

// ---- rate limits

// limiter is a token bucket per key: burst tokens, refilled one per every.
type limiter struct {
	burst float64
	every time.Duration

	mu      sync.Mutex
	buckets map[string]*bucket
}

type bucket struct {
	tokens float64
	at     time.Time
}

func newLimiter(burst int, every time.Duration) *limiter {
	return &limiter{burst: float64(burst), every: every, buckets: map[string]*bucket{}}
}

// allow takes a token for key, or says how long to wait for one.
func (l *limiter) allow(key string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.buckets[key]
	if b == nil {
		b = &bucket{tokens: l.burst, at: now}
		l.buckets[key] = b
	}
	b.tokens = math.Min(l.burst, b.tokens+float64(now.Sub(b.at))/float64(l.every))
	b.at = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	return false, time.Duration((1 - b.tokens) * float64(l.every))
}

// sweep forgets buckets that are full again.
func (l *limiter) sweep(now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for k, b := range l.buckets {
		if b.tokens+float64(now.Sub(b.at))/float64(l.every) >= l.burst {
			delete(l.buckets, k)
		}
	}
}

// Limits are the request budgets; zero values take the defaults.
type Limits struct {
	JoinBurst   int           // join attempts per client address…
	JoinEvery   time.Duration // …refilled one per this
	CreateBurst int           // rooms per host key…
	CreateEvery time.Duration
	PostBurst   int // messages per room credential…
	PostEvery   time.Duration
}

// DefaultLimits: 10 join attempts a minute per address (invite codes are
// 50 bits), 30 rooms an hour per host key, 60 messages a minute per token.
var DefaultLimits = Limits{
	JoinBurst: 10, JoinEvery: 6 * time.Second,
	CreateBurst: 30, CreateEvery: 2 * time.Minute,
	PostBurst: 60, PostEvery: time.Second,
}

type guards struct {
	join, create, post *limiter
}

func newGuards(l Limits) *guards {
	d := DefaultLimits
	if l.JoinBurst == 0 {
		l.JoinBurst, l.JoinEvery = d.JoinBurst, d.JoinEvery
	}
	if l.CreateBurst == 0 {
		l.CreateBurst, l.CreateEvery = d.CreateBurst, d.CreateEvery
	}
	if l.PostBurst == 0 {
		l.PostBurst, l.PostEvery = d.PostBurst, d.PostEvery
	}
	return &guards{
		join:   newLimiter(l.JoinBurst, l.JoinEvery),
		create: newLimiter(l.CreateBurst, l.CreateEvery),
		post:   newLimiter(l.PostBurst, l.PostEvery),
	}
}

// SetLimits replaces the request budgets.
func (s *Server) SetLimits(l Limits) { s.guards = newGuards(l) }

// limit takes a token or answers 429 and returns false.
func (s *Server) limit(w http.ResponseWriter, l *limiter, route, key string) bool {
	ok, wait := l.allow(key, s.now())
	if ok {
		return true
	}
	s.metrics.limited(route)
	w.Header().Set("Retry-After", fmt.Sprint(int(math.Ceil(wait.Seconds()))))
	fail(w, &core.Error{Code: "rate_limited", Msg: fmt.Sprintf("too many requests; try again in %s", wait.Round(time.Second))})
	return false
}

// clientIP is the caller's address. Behind a reverse proxy on the same
// machine (Caddy), the proxy's X-Forwarded-For names the real client;
// from anywhere else the header is not trusted.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	return host
}

// RunSweep forgets idle rate-limit buckets until ctx ends.
func (s *Server) RunSweep(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			now := s.now()
			g := s.guards
			g.join.sweep(now)
			g.create.sweep(now)
			g.post.sweep(now)
		}
	}
}

// ---- metrics

type metrics struct {
	mu       sync.Mutex
	requests map[string]int64 // "route code" → count
	limits   map[string]int64 // route → count
	waiting  atomic.Int64
}

func newMetrics() *metrics {
	return &metrics{requests: map[string]int64{}, limits: map[string]int64{}}
}

func (m *metrics) request(route string, code int) {
	m.mu.Lock()
	m.requests[fmt.Sprintf("%s\x00%d", route, code)]++
	m.mu.Unlock()
}

func (m *metrics) limited(route string) {
	m.mu.Lock()
	m.limits[route]++
	m.mu.Unlock()
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(code int) {
	w.code = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// count wraps a handler so its responses are counted under route.
func (s *Server) count(route string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, code: http.StatusOK}
		h(sw, r)
		s.metrics.request(route, sw.code)
	}
}

// MetricsHandler serves Prometheus text metrics. Serve it on a private
// address only (coop serve --metrics-addr).
func (s *Server) MetricsHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		s.writeMetrics(r.Context(), w)
	})
}

func (s *Server) writeMetrics(ctx context.Context, w io.Writer) {
	var open, closed, messages, keys int64
	s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM rooms WHERE closed_at IS NULL`).Scan(&open)
	s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM rooms WHERE closed_at IS NOT NULL`).Scan(&closed)
	s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages`).Scan(&messages)
	s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM host_keys WHERE revoked_at IS NULL`).Scan(&keys)

	fmt.Fprintln(w, "# HELP coop_rooms Rooms in the database.\n# TYPE coop_rooms gauge")
	fmt.Fprintf(w, "coop_rooms{state=\"open\"} %d\ncoop_rooms{state=\"closed\"} %d\n", open, closed)
	fmt.Fprintf(w, "# HELP coop_messages Messages in the database.\n# TYPE coop_messages gauge\ncoop_messages %d\n", messages)
	fmt.Fprintf(w, "# HELP coop_host_keys Active host keys.\n# TYPE coop_host_keys gauge\ncoop_host_keys %d\n", keys)
	fmt.Fprintf(w, "# HELP coop_waits Long-poll waits in progress.\n# TYPE coop_waits gauge\ncoop_waits %d\n", s.metrics.waiting.Load())

	s.metrics.mu.Lock()
	defer s.metrics.mu.Unlock()
	fmt.Fprintln(w, "# HELP coop_http_requests_total HTTP responses by route and status.\n# TYPE coop_http_requests_total counter")
	var keysR []string
	for k := range s.metrics.requests {
		keysR = append(keysR, k)
	}
	sort.Strings(keysR)
	for _, k := range keysR {
		route, code, _ := strings.Cut(k, "\x00")
		fmt.Fprintf(w, "coop_http_requests_total{route=%q,code=%q} %d\n", route, code, s.metrics.requests[k])
	}
	fmt.Fprintln(w, "# HELP coop_rate_limited_total Requests refused by a rate limit.\n# TYPE coop_rate_limited_total counter")
	var keysL []string
	for k := range s.metrics.limits {
		keysL = append(keysL, k)
	}
	sort.Strings(keysL)
	for _, k := range keysL {
		fmt.Fprintf(w, "coop_rate_limited_total{route=%q} %d\n", k, s.metrics.limits[k])
	}
}

// ---- backups

// Backup writes a consistent copy of the database to path (VACUUM INTO),
// safe while the server runs.
func (s *Server) Backup(ctx context.Context, path string) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s exists", path)
	}
	_, err := s.db.ExecContext(ctx, `VACUUM INTO ?`, path)
	return err
}

// BackupRotate writes dir/coop-<time>.db and keeps the newest keep copies.
func (s *Server) BackupRotate(ctx context.Context, dir string, keep int) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	p := filepath.Join(dir, "coop-"+s.now().Format("20060102-150405")+".db")
	if err := s.Backup(ctx, p); err != nil {
		return "", err
	}
	old, _ := filepath.Glob(filepath.Join(dir, "coop-*.db"))
	sort.Strings(old)
	for keep > 0 && len(old) > keep {
		os.Remove(old[0])
		old = old[1:]
	}
	return p, nil
}
