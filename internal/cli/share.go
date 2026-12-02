package cli

import (
	"bufio"
	"context"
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

// tunnel starts a tunnel to the local port and returns its public URL.
func tunnel(ctx context.Context, port int, which string) (string, error) {
	local := fmt.Sprintf("http://127.0.0.1:%d", port)
	var cmd *exec.Cmd
	switch {
	case which == "cloudflared" || which == "" && have("cloudflared"):
		cmd = exec.CommandContext(ctx, "cloudflared", "tunnel", "--no-autoupdate", "--url", local)
	case which == "ssh" || which == "" && have("ssh"):
		cmd = exec.CommandContext(ctx, "ssh", "-o", "StrictHostKeyChecking=accept-new", "-o", "ServerAliveInterval=30",
			"-o", "ExitOnForwardFailure=yes", "-R", fmt.Sprintf("80:127.0.0.1:%d", port), "nokey@localhost.run")
	default:
		return "", errors.New("--share needs a tunnel: install cloudflared (https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/downloads/) or ssh, or pass --public-url of a tunnel of your own")
	}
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
			if u := tunnelURL.FindString(sc.Text()); u != "" && !sent {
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

// reachable waits until url answers /healthz: a new tunnel's name takes a
// few seconds to resolve.
func reachable(ctx context.Context, url string) error {
	deadline := time.Now().Add(60 * time.Second)
	for {
		req, _ := http.NewRequestWithContext(ctx, "GET", url+"/healthz", nil)
		if resp, err := http.DefaultClient.Do(req); err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s is not reachable yet; try again, or use --public-url", url)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

// shareRoom opens room on a server of its own and serves it until the
// human stops it.
func shareRoom(ctx context.Context, env *Env, root, slug string, room core.Room, publicURL, which string) error {
	o := newOut(env, core.Human)
	life, stop := context.WithCancel(context.Background()) // outlives the first Ctrl-C
	defer stop()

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
	if publicURL == "" {
		err = o.spin("opening a tunnel…", func() error {
			publicURL, err = tunnel(life, port, which)
			return err
		})
		if err != nil {
			ln.Close()
			return err
		}
	}
	publicURL = strings.TrimRight(publicURL, "/")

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
	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go hs.Serve(ln)
	defer hs.Close()
	go srv.RunSweep(life, 10*time.Minute)

	if err := o.spin("waiting for "+publicURL+"…", func() error { return reachable(ctx, publicURL) }); err != nil {
		return err
	}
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
		if !env.IsTTY() {
			return nil
		}
		closed := roomClosed(env, slug)
		q := "stop sharing? the room disappears for the other sides [y/N] "
		if closed {
			q = "the room is closed; the others save their copy when they next look at it. stop sharing? [Y/n] "
		}
		fmt.Fprint(env.Stdout, q)
		line, err := bufio.NewReader(env.Stdin).ReadString('\n')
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
