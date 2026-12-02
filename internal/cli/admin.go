package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/xpresstoparadise/coop-cli/internal/server"
	"github.com/xpresstoparadise/coop-cli/internal/userconf"
)

func dbFlag(fs *flag.FlagSet) *string {
	def := os.Getenv("COOP_DB")
	if def == "" {
		def = "coop.db"
	}
	return fs.String("db", def, "SQLite database ($COOP_DB)")
}

func cmdServe(ctx context.Context, env *Env, args []string) error {
	fs := flag.NewFlagSet("coop serve", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	db := dbFlag(fs)
	addr := fs.String("addr", "127.0.0.1:8470", "listen address")
	base := fs.String("base-url", os.Getenv("COOP_BASE_URL"), "public URL used in invitations, e.g. https://coop.example.org ($COOP_BASE_URL)")
	metricsAddr := fs.String("metrics-addr", os.Getenv("COOP_METRICS_ADDR"), "serve Prometheus metrics on this private address, e.g. 127.0.0.1:9470 ($COOP_METRICS_ADDR)")
	if err := parse(fs, args); err != nil {
		return err
	}
	if *base == "" {
		*base = "http://" + *addr
	}
	srv, err := server.Open(*db, *base)
	if err != nil {
		return err
	}
	defer srv.Close()
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go srv.RunPurge(ctx, time.Hour)
	go srv.RunSweep(ctx, 10*time.Minute)
	if *metricsAddr != "" {
		mln, err := net.Listen("tcp", *metricsAddr)
		if err != nil {
			return err
		}
		mux := http.NewServeMux()
		mux.Handle("GET /metrics", srv.MetricsHandler())
		ms := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
		go ms.Serve(mln)
		defer ms.Close()
		log.Printf("metrics on http://%s/metrics", mln.Addr())
	}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		hs.Shutdown(sctx)
	}()
	log.Printf("coop %s serving on %s (public %s, db %s)", Version, ln.Addr(), *base, *db)
	if err := hs.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func cmdKey(ctx context.Context, env *Env, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: coop key add --name NAME | coop key list | coop key revoke ID")
	}
	fs := flag.NewFlagSet("coop key "+args[0], flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	db := dbFlag(fs)
	name := fs.String("name", "", "who the key is for")
	if err := parse(fs, args[1:]); err != nil {
		return err
	}
	srv, err := server.Open(*db, "")
	if err != nil {
		return err
	}
	defer srv.Close()
	switch args[0] {
	case "add":
		if *name == "" {
			return errors.New("key add needs --name")
		}
		id, key, err := srv.AddKey(*name)
		if err != nil {
			return err
		}
		fmt.Fprintf(env.Stdout, "host key %d for %q (shown once):\n%s\n", id, *name, key)
	case "list":
		tw := tabwriter.NewWriter(env.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "ID\tNAME\tCREATED\tREVOKED")
		keys, err := srv.Keys()
		if err != nil {
			return err
		}
		for _, k := range keys {
			fmt.Fprintf(tw, "%d\t%s\t%s\t%s\n", k.ID, k.Name, k.CreatedAt, k.RevokedAt)
		}
		return tw.Flush()
	case "revoke":
		id, err := strconv.ParseInt(fs.Arg(0), 10, 64)
		if err != nil {
			return errors.New("usage: coop key revoke ID")
		}
		if err := srv.RevokeKey(id); err != nil {
			return err
		}
		fmt.Fprintf(env.Stdout, "revoked host key %d\n", id)
	default:
		return fmt.Errorf("unknown key command %q", args[0])
	}
	return nil
}

func cmdPurge(ctx context.Context, env *Env, args []string) error {
	fs := flag.NewFlagSet("coop purge", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	db := dbFlag(fs)
	if err := parse(fs, args); err != nil {
		return err
	}
	srv, err := server.Open(*db, "")
	if err != nil {
		return err
	}
	defer srv.Close()
	n, err := srv.Purge()
	if err != nil {
		return err
	}
	fmt.Fprintf(env.Stdout, "deleted %d rooms\n", n)
	return nil
}

// cmdBackup writes a consistent copy of the server database while it runs.
func cmdBackup(ctx context.Context, env *Env, args []string) error {
	fs := flag.NewFlagSet("coop backup", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	db := dbFlag(fs)
	to := fs.String("to", "", "write the copy to this file")
	dir := fs.String("dir", "", "write coop-<time>.db into this folder and rotate")
	keep := fs.Int("keep", 14, "with --dir: copies to keep")
	if err := parse(fs, args); err != nil {
		return err
	}
	if (*to == "") == (*dir == "") {
		return errors.New("say where: coop backup --to FILE, or --dir FOLDER [--keep N]")
	}
	srv, err := server.Open(*db, "")
	if err != nil {
		return err
	}
	defer srv.Close()
	p := *to
	if *dir != "" {
		p, err = srv.BackupRotate(ctx, *dir, *keep)
	} else {
		err = srv.Backup(ctx, p)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(env.Stdout, "backup written to %s\n", p)
	return nil
}

func cmdLogin(ctx context.Context, env *Env, args []string) error {
	fs := flag.NewFlagSet("coop login", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	srv := fs.String("server", "", "coop server URL, e.g. https://coop.example.org")
	key := fs.String("key", "", "host key (lets you open rooms on that server)")
	if err := parse(fs, args); err != nil {
		return err
	}
	if *srv == "" {
		return errors.New("login needs --server URL")
	}
	u, err := url.Parse(*srv)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return fmt.Errorf("--server must be an http(s) URL, got %q", *srv)
	}
	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(cctx, "GET", strings.TrimRight(*srv, "/")+"/healthz", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("cannot reach %s: %v", *srv, err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("%s does not look like a coop server (healthz: %s)", *srv, resp.Status)
	}
	p, err := userconf.Save(userconf.Config{Server: strings.TrimRight(*srv, "/"), HostKey: *key})
	if err != nil {
		return err
	}
	o := newOut(env, "human")
	what := "server"
	if *key != "" {
		what = "server and host key"
	}
	o.say(fmt.Sprintf("saved %s to %s", what, p), o.u.OK(fmt.Sprintf("saved %s to %s", what, o.u.Code(p))))
	return nil
}
