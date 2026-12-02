package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xpresstoparadise/coop-cli/internal/api"
)

func TestLimiter(t *testing.T) {
	l := newLimiter(2, time.Second)
	now := time.Unix(0, 0)
	for i := 0; i < 2; i++ {
		if ok, _ := l.allow("a", now); !ok {
			t.Fatal("burst refused")
		}
	}
	if ok, wait := l.allow("a", now); ok || wait != time.Second {
		t.Fatalf("third: ok=%v wait=%v", ok, wait)
	}
	if ok, _ := l.allow("b", now); !ok {
		t.Fatal("keys must not share a bucket")
	}
	if ok, _ := l.allow("a", now.Add(time.Second)); !ok {
		t.Fatal("not refilled")
	}
	l.sweep(now.Add(time.Hour))
	if len(l.buckets) != 0 {
		t.Fatal("sweep kept full buckets")
	}
}

func TestRateLimitsAndMetrics(t *testing.T) {
	f := setup(t)
	f.srv.SetLimits(Limits{JoinBurst: 3, JoinEvery: time.Hour, CreateBurst: 2, CreateEvery: time.Hour})

	for i := 0; i < 3; i++ {
		if code := f.req("POST", "/v1/join", "", api.JoinRequest{Code: "AAAAA-AAAAA"}, nil); code != http.StatusNotFound {
			t.Fatalf("join %d: %d", i, code)
		}
	}
	var e api.ErrorResponse
	if code := f.req("POST", "/v1/join", "", api.JoinRequest{Code: "AAAAA-AAAAA"}, &e); code != http.StatusTooManyRequests || e.Error != "rate_limited" {
		t.Fatalf("join over the limit: %d %+v", code, e)
	}

	for i := 0; i < 2; i++ {
		if code := f.req("POST", "/v1/rooms", f.key, api.CreateRequest{Topic: "t"}, nil); code != http.StatusCreated {
			t.Fatalf("create %d: %d", i, code)
		}
	}
	if code := f.req("POST", "/v1/rooms", f.key, api.CreateRequest{Topic: "t"}, nil); code != http.StatusTooManyRequests {
		t.Fatalf("create over the limit: %d", code)
	}

	rec := httptest.NewRecorder()
	f.srv.MetricsHandler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	m := rec.Body.String()
	for _, want := range []string{
		`coop_rooms{state="open"} 2`,
		`coop_http_requests_total{route="join",code="404"} 3`,
		`coop_http_requests_total{route="create",code="201"} 2`,
		`coop_rate_limited_total{route="join"} 1`,
		`coop_rate_limited_total{route="create"} 1`,
	} {
		if !strings.Contains(m, want) {
			t.Fatalf("metrics miss %s:\n%s", want, m)
		}
	}
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "127.0.0.1:5000"
	r.Header.Set("X-Forwarded-For", "6.6.6.6, 1.2.3.4")
	if ip := clientIP(r); ip != "1.2.3.4" {
		t.Fatalf("behind a local proxy: %s", ip)
	}
	r.RemoteAddr = "9.9.9.9:5000"
	if ip := clientIP(r); ip != "9.9.9.9" {
		t.Fatalf("a remote client must not choose its address: %s", ip)
	}
}

func TestBackupRotate(t *testing.T) {
	f := setup(t)
	dir := t.TempDir()
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 3; i++ {
		f.srv.now = func() time.Time { return at.Add(time.Duration(i) * time.Minute) }
		if _, err := f.srv.BackupRotate(context.Background(), dir, 2); err != nil {
			t.Fatal(err)
		}
	}
	files, _ := filepath.Glob(filepath.Join(dir, "coop-*.db"))
	if len(files) != 2 || !strings.HasSuffix(files[0], "20260101-000100.db") {
		t.Fatalf("rotation: %v", files)
	}
	// The copy is a working database with the host key.
	cp, err := Open(files[1], "")
	if err != nil {
		t.Fatal(err)
	}
	defer cp.Close()
	if keys, _ := cp.Keys(); len(keys) != 1 {
		t.Fatalf("backup keys: %v", keys)
	}
	if _, err := os.Stat(files[1]); err != nil {
		t.Fatal(err)
	}
}
