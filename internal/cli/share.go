package cli

import (
	"bufio"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/xpresstoparadise/coop-cli/internal/core"
	"github.com/xpresstoparadise/coop-cli/internal/server"
)

// Shared rooms: `coop open --share` runs a coop server inside this process,
// makes it reachable through a tunnel and opens the room on it. No account,
// host key or hosting: the room lives as long as this terminal. Tunnels:
// a Cloudflare quick tunnel if cloudflared is installed, otherwise
// `ssh -R` to localhost.run; --public-url for a tunnel of your own.

var tunnelURL = regexp.MustCompile(`https://[a-z0-9-]+(\.[a-z0-9-]+)*\.(trycloudflare\.com|lhr\.life)`) // not admin.localhost.run from the banner

// findTunnelURL finds the tunnel's address in a line of its output. The
// address of Cloudflare's own API appears in error messages.
func findTunnelURL(line string) string {
	for _, u := range tunnelURL.FindAllString(line, -1) {
		if u != "https://api.trycloudflare.com" {
			return u
		}
	}
	return ""
}

// tunnel starts a tunnel to the local port and returns its public URL.
func tunnel(ctx context.Context, port int, which string) (string, error) {
	local := fmt.Sprintf("http://127.0.0.1:%d", port)
	var cmd *exec.Cmd
	switch which {
	case "cloudflared":
		cmd = exec.CommandContext(ctx, "cloudflared", "tunnel", "--no-autoupdate", "--url", local)
	case "ssh":
		cmd = exec.CommandContext(ctx, "ssh", "-o", "StrictHostKeyChecking=accept-new", "-o", "ServerAliveInterval=30",
			"-o", "ExitOnForwardFailure=yes", "-R", fmt.Sprintf("80:127.0.0.1:%d", port), "nokey@localhost.run")
	default:
		return "", fmt.Errorf("--tunnel must be cloudflared or ssh, not %q", which)
	}
	detach(cmd) // Ctrl-C must not cut the tunnel while coop asks whether to stop
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	cmd.Stdin = nil
	if err := cmd.Start(); err != nil {
		return "", err
	}
	go func() { cmd.Wait(); pw.Close() }()
	found := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(pr)
		sent := false
		for sc.Scan() { // keep draining so the tunnel never blocks on output
			if u := findTunnelURL(sc.Text()); u != "" && !sent {
				found <- u
				sent = true
			}
		}
		if !sent {
			close(found)
		}
	}()
	select {
	case u, ok := <-found:
		if !ok {
			return "", fmt.Errorf("%s stopped before giving a public address", cmd.Path)
		}
		return u, nil
	case <-time.After(45 * time.Second):
		return "", fmt.Errorf("%s gave no public address in 45 s", cmd.Path)
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func have(name string) bool { _, err := exec.LookPath(name); return err == nil }

// reachable waits until url leads to this process: /healthz answers with
// token. A new tunnel's name takes a few seconds to resolve, sometimes
// minutes, and until then a wildcard DNS record may answer instead.
func reachable(ctx context.Context, url, token string, patience time.Duration) error {
	deadline := time.Now().Add(patience)
	client := &http.Client{Timeout: 10 * time.Second}
	for {
		req, err := http.NewRequestWithContext(ctx, "GET", url+"/healthz", nil)
		if err != nil {
			return err
		}
		if resp, err := client.Do(req); err == nil {
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK && string(body) == token {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s did not become reachable in %s", url, patience)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

// How long a new tunnel may take to become reachable: short when there is
// another kind to try, long when it is the only one (Cloudflare sometimes
// publishes the names of quick tunnels minutes late).
const (
	tunnelPatience     = 30 * time.Second
	lastTunnelPatience = 10 * time.Minute
)

// openTunnel returns the public URL of a tunnel to port that works, trying
// each kind in turn; the tunnel lives until life ends.
func openTunnel(ctx, life context.Context, o *out, port int, token string, kinds []string) (string, error) {
	for i, kind := range kinds {
		patience, last := tunnelPatience, i == len(kinds)-1
		if last {
			patience = lastTunnelPatience
		}
		tctx, cancel := context.WithCancel(life)
		context.AfterFunc(life, cancel)
		var url string
		err := o.spin("opening a tunnel ("+kind+")…", func() (err error) {
			url, err = tunnel(tctx, port, kind)
			return err
		})
		if err == nil {
			wait := "waiting for " + url + "…"
			if last && kind == "cloudflared" {
				wait = "waiting for " + url + " (Cloudflare may need several minutes)…"
			}
			err = o.spin(wait, func() error { return reachable(ctx, url, token, patience) })
		}
		if err == nil {
			return url, nil // the tunnel is stopped with life
		}
		cancel()
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if last {
			return "", fmt.Errorf("%w; try again later, another --tunnel, or --public-url with a tunnel of your own", err)
		}
		msg := fmt.Sprintf("%v; trying %s", err, kinds[i+1])
		o.say(msg, o.u.Warn(msg))
	}
	return "", errors.New("--share needs a tunnel: install cloudflared (https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/downloads/) or ssh, or pass --public-url of a tunnel of your own")
}

// tunnelKinds lists the tunnels to try: the one asked for, or all installed.
func tunnelKinds(which string) []string {
	if which != "" {
		return []string{which}
	}
	var kinds []string
	for _, k := range []string{"cloudflared", "ssh"} {
		if have(k) {
			kinds = append(kinds, k)
		}
	}
	return kinds
}

// shareRoom opens room on a server of its own and serves it until the
// human stops it.
func shareRoom(ctx context.Context, env *Env, root, slug string, room core.Room, publicURL, which string) error {
	o := newOut(env, core.Human)
	life, stop := context.WithCancel(context.Background()) // outlives the first Ctrl-C
	defer stop()
	// Ctrl-C asks first; a kill or a closed terminal ends the share at once.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM)
	if !signal.Ignored(syscall.SIGHUP) { // not under nohup
		signal.Notify(quit, syscall.SIGHUP)
	}
	defer signal.Stop(quit)
	ctx, cancelOpening := context.WithCancel(ctx)
	defer cancelOpening()
	go func() {
		select {
		case <-quit:
			cancelOpening()
			stop()
		case <-life.Done():
		}
	}()

	addr := os.Getenv("COOP_SHARE_ADDR") // a fixed port, e.g. for a tunnel of your own
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	local := fmt.Sprintf("http://127.0.0.1:%d", port)

	// Until the public address is known, answer only the reachability check.
	token := rand.Text()
	var handler atomic.Pointer[http.Handler]
	var probe http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, token)
	})
	handler.Store(&probe)
	hs := &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		(*handler.Load()).ServeHTTP(w, r)
	})}
	go hs.Serve(ln)
	defer hs.Close()

	if publicURL == "" {
		if publicURL, err = openTunnel(ctx, life, o, port, token, tunnelKinds(which)); err != nil {
			return err
		}
	} else {
		publicURL = strings.TrimRight(publicURL, "/")
		if err := o.spin("waiting for "+publicURL+"…", func() error { return reachable(ctx, publicURL, token, time.Minute) }); err != nil {
			return err
		}
	}

	dir, err := os.MkdirTemp("", "coop-share-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	srv, err := server.Open(filepath.Join(dir, "coop.db"), publicURL)
	if err != nil {
		return err
	}
	defer srv.Close()
	rooms := srv.Handler()
	handler.Store(&rooms)
	go srv.RunSweep(life, 10*time.Minute)

	_, key, err := srv.AddKey("share")
	if err != nil {
		return err
	}
	// The opener talks to the server directly; the others through the tunnel.
	if err := openOnServerShared(ctx, env, root, local, key, slug, room); err != nil {
		return err
	}
	o.say("this terminal is the room's server: keep it open until every side has its copy",
		o.u.Warn("this terminal is the room's server: keep it open until every side has its copy"))

	for {
		wctx, cancel := context.WithCancel(life)
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt)
		go func() {
			select {
			case <-sig:
				cancel()
			case <-wctx.Done():
			}
		}()
		watchErr := followShared(wctx, env, slug)
		signal.Stop(sig)
		cancel()
		if watchErr != nil {
			fmt.Fprintln(env.Stderr, "coop:", watchErr)
		}
		if !env.IsTTY() || life.Err() != nil {
			return nil
		}
		closed := roomClosed(env, slug)
		q := "stop sharing? the room disappears for the other sides [y/N] "
		if closed {
			q = "the room is closed; the others save their copy when they next look at it. stop sharing? [Y/n] "
		}
		fmt.Fprint(env.Stdout, q)
		var line string
		var err error
		answered := make(chan struct{})
		go func() {
			line, err = bufio.NewReader(env.Stdin).ReadString('\n')
			close(answered)
		}()
		select {
		case <-answered:
		case <-life.Done():
			return nil
		}
		a := strings.ToLower(strings.TrimSpace(line))
		if err != nil || a == "y" || a == "yes" || closed && a == "" {
			return nil
		}
	}
}

// followShared prints the room as it goes until ctx ends, without reading
// the keyboard (the terminal stays free for the stop question).
func followShared(ctx context.Context, env *Env, slug string) error {
	plain := *env
	plain.IsTTY = func() bool { return false }
	return cmdWatch(ctx, &plain, []string{"--room", slug, "--last", "0"})
}

func roomClosed(env *Env, slug string) bool {
	side, agent, room := "", false, slug
	s, err := openSession(context.Background(), env, sessionFlags{side: &side, agent: &agent, room: &room})
	if err != nil {
		return false
	}
	_, _, st, err := s.load(context.Background())
	return err == nil && st.Closed
}
