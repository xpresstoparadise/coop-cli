package cli

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// flaky stands for a tunnel in front of the server: up, answering 502
// itself, or cutting connections.
func flaky(t *testing.T, behind http.Handler) (string, *atomic.Int32) {
	var mode, refused atomic.Int32
	hs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch mode.Load() {
		case 0:
			behind.ServeHTTP(w, r)
		case 1:
			refused.Add(1)
			http.Error(w, "bad gateway", http.StatusBadGateway)
		case 2:
			refused.Add(1)
			panic(http.ErrAbortHandler)
		case 3:
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte(`{"error":"forbidden","message":"not your room"}`))
		}
	}))
	t.Cleanup(hs.Close)
	t.Cleanup(func() {
		if mode.Load() == 0 && refused.Load() == 0 {
			t.Error("the connection was never down: the test proves nothing")
		}
	})
	return hs.URL, &mode
}

func TestWaitReconnects(t *testing.T) {
	defer func(d time.Duration) { reconnectPause = d }(reconnectPause)
	reconnectPause = 20 * time.Millisecond
	for name, down := range map[string]int32{"502": 1, "cut": 2} {
		t.Run(name, func(t *testing.T) {
			hs, key := startServer(t)
			url, mode := flaky(t, hs.Config.Handler)
			a, b := &term{t: t, dir: t.TempDir()}, &term{t: t, dir: t.TempDir()}
			m := inviteRe.FindStringSubmatch(a.run(0, "open", "--topic", "t", "--server", hs.URL, "--key", key))
			b.run(0, "join", url+m[1][strings.Index(m[1], "/r/"):])

			a.run(0, "say", "--agent", "--kind", "propose", "early")
			b.run(0, "read", "--agent")
			done := make(chan string)
			go func() { done <- b.run(0, "wait", "--agent", "--timeout", "20s") }()
			// The long poll in flight survives; its successor meets the outage.
			time.Sleep(100 * time.Millisecond)
			mode.Store(down)
			a.run(0, "say", "--kind", "note", "a word from the human")
			time.Sleep(200 * time.Millisecond)
			mode.Store(0)
			select {
			case out := <-done:
				mustContain(t, out, "a word from the human")
			case <-time.After(10 * time.Second):
				t.Fatal("wait did not come back")
			}
		})
	}
}

func TestWaitGivesUp(t *testing.T) {
	defer func(d, p time.Duration) { reconnectPause, reconnectPatience = d, p }(reconnectPause, reconnectPatience)
	reconnectPause, reconnectPatience = 10*time.Millisecond, 100*time.Millisecond
	hs, key := startServer(t)
	url, mode := flaky(t, hs.Config.Handler)
	a := &term{t: t, dir: t.TempDir()}
	a.run(0, "open", "--topic", "t", "--server", url, "--key", key)
	start := time.Now()
	mode.Store(1)
	mustContain(t, a.run(1, "wait", "--agent", "--timeout", "20s"), "lost the connection")
	mode.Store(3) // a refusal by the server is final
	mustContain(t, a.run(1, "wait", "--agent", "--timeout", "20s"), "not your room")
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("took %s", d)
	}
}
