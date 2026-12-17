package cli

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestTunnelURL(t *testing.T) {
	for line, want := range map[string]string{
		"To set up and manage custom domains go to https://admin.localhost.run/":                         "",
		"f77d3279ae32a1.app.lhr.life tunneled with tls termination, https://f77d3279ae32a1.app.lhr.life": "https://f77d3279ae32a1.app.lhr.life",
		"|  https://wild-river-1234.trycloudflare.com                                       |":           "https://wild-river-1234.trycloudflare.com",
		`failed to request quick Tunnel: Post "https://api.trycloudflare.com/tunnel": timeout`:           "",
	} {
		if got := findTunnelURL(line); got != want {
			t.Errorf("%q: got %q, want %q", line, got, want)
		}
	}
}

func TestShare(t *testing.T) {
	t.Setenv("COOP_CONFIG", filepath.Join(t.TempDir(), "config.json"))
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	t.Setenv("COOP_SHARE_ADDR", addr)

	a := &term{t: t, dir: t.TempDir()}
	var out syncBuf
	done := make(chan int)
	go func() {
		env := Env{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &out, Dir: a.dir, IsTTY: func() bool { return false }}
		done <- Run(context.Background(), env, []string{"open", "--share", "--topic", "Shared", "--public-url", "http://" + addr})
	}()
	re := regexp.MustCompile(`coop join '([^']+)'`)
	var link string
	for i := 0; i < 100 && link == ""; i++ {
		if m := re.FindStringSubmatch(out.String()); m != nil {
			link = m[1]
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !strings.HasPrefix(link, "http://"+addr+"/r/") {
		t.Fatalf("no invitation through the public URL:\n%s", out.String())
	}
	if strings.Contains(out.String(), "with the same server configured") {
		t.Fatal("a shared room must not offer the short code")
	}
	b := &term{t: t, dir: t.TempDir()}
	mustContain(t, b.run(0, "join", link), "as side B")
	a.run(0, "say", "--agent", "--kind", "propose", "REST")
	b.run(0, "close")
	select {
	case code := <-done: // the room closed: a non-interactive share ends
		if code != 0 {
			t.Fatalf("exit %d:\n%s", code, out.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("share did not end after the room closed:\n%s", out.String())
	}
	mustContain(t, out.String(), "REST")
}

// A stranger's server answering at the tunnel's address (a wildcard DNS
// record, for example) is not our room.
func TestReachableChecksToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok") }))
	defer srv.Close()
	if err := reachable(context.Background(), srv.URL, "ok", time.Second); err != nil {
		t.Fatal(err)
	}
	if err := reachable(context.Background(), srv.URL, "token", time.Millisecond); err == nil {
		t.Fatal("accepted an answer without the token")
	}
}
