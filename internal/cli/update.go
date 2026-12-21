package cli

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/xpresstoparadise/coop-cli/internal/core"
)

// updater replaces the running coop with a release from GitHub. Tests
// replace its fields.
type updater struct {
	base   string // https://github.com/OWNER/REPO
	exe    string // the binary to replace
	goos   string
	goarch string
	client *http.Client
	// version runs a downloaded binary and returns what `coop version` prints.
	version func(ctx context.Context, path string) (string, error)
}

func newUpdater() (*updater, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	return &updater{
		base: "https://github.com/xpresstoparadise/coop-cli",
		exe:  exe, goos: runtime.GOOS, goarch: runtime.GOARCH,
		client: &http.Client{Timeout: 2 * time.Minute},
		version: func(ctx context.Context, path string) (string, error) {
			out, err := exec.CommandContext(ctx, path, "version").Output()
			return strings.TrimSpace(string(out)), err
		},
	}, nil
}

func cmdUpdate(ctx context.Context, env *Env, args []string) error {
	fs := flag.NewFlagSet("coop update", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	check := fs.Bool("check", false, "only say whether a newer release exists")
	want := fs.String("version", "", "install this release (for example v0.4.3) instead of the latest")
	if err := fs.Parse(args); err != nil {
		return err
	}
	u, err := newUpdater()
	if err != nil {
		return err
	}
	return u.run(ctx, env, *want, *check)
}

func (u *updater) run(ctx context.Context, env *Env, want string, check bool) error {
	o := newOut(env, core.Human)
	if pm := packageManager(u.exe); pm != "" {
		return fmt.Errorf("this coop (%s) was installed by %s; update it there", u.exe, pm)
	}
	tag := want
	if tag == "" {
		var err error
		if err = o.spin("looking for the latest release", func() error { tag, err = u.latest(ctx); return err }); err != nil {
			return fmt.Errorf("could not find the latest release: %w", err)
		}
	} else if !strings.HasPrefix(tag, "v") {
		tag = "v" + tag
	}
	if want == "" && !newer(tag, Version) {
		o.say("coop "+Version+" is up to date", o.u.OK("coop "+o.u.Bold(Version)+" is up to date"))
		return nil
	}
	if check {
		o.say(fmt.Sprintf("coop %s is out (you have %s); run coop update", tag, Version),
			o.u.Warn(fmt.Sprintf("coop %s is out (you have %s)", o.u.Bold(tag), Version))+"\n"+o.u.Hint("run coop update"))
		return nil
	}

	var bin []byte
	err := o.spin("downloading coop "+tag, func() error {
		var err error
		bin, err = u.download(ctx, tag)
		return err
	})
	if err != nil {
		return err
	}
	if err := u.replace(ctx, bin, tag); err != nil {
		return err
	}
	o.say(fmt.Sprintf("updated %s: %s -> %s", u.exe, Version, tag),
		o.u.OK(fmt.Sprintf("updated coop %s → %s", Version, o.u.Bold(tag)))+"  "+o.u.Dim(u.exe))
	o.say("restart your agents (Claude Code, Cursor, …) so they use the new coop",
		o.u.Hint("restart your agents (Claude Code, Cursor, …) so they use the new coop"))
	return nil
}

// latest is the tag of the latest release, read from the redirect of
// /releases/latest (no API token or rate limit involved).
func (u *updater) latest(ctx context.Context) (string, error) {
	c := *u.client
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.base+"/releases/latest", nil)
	if err != nil {
		return "", err
	}
	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}
	resp.Body.Close()
	loc := resp.Header.Get("Location")
	_, tag, ok := strings.Cut(loc, "/releases/tag/")
	if !ok || tag == "" {
		return "", fmt.Errorf("unexpected answer %s %q", resp.Status, loc)
	}
	return tag, nil
}

func (u *updater) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := u.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 200<<20))
}

// download fetches the release archive for this platform, checks it
// against checksums.txt and returns the coop binary inside.
func (u *updater) download(ctx context.Context, tag string) ([]byte, error) {
	name := fmt.Sprintf("coop_%s_%s_%s", strings.TrimPrefix(tag, "v"), u.goos, u.goarch)
	file := name + ".tar.gz"
	if u.goos == "windows" {
		file = name + ".zip"
	}
	dl := u.base + "/releases/download/" + tag + "/"
	sums, err := u.get(ctx, dl+"checksums.txt")
	if err != nil {
		return nil, fmt.Errorf("no release %s? %w", tag, err)
	}
	wantSum := ""
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		if f := strings.Fields(sc.Text()); len(f) == 2 && f[1] == file {
			wantSum = f[0]
		}
	}
	if wantSum == "" {
		return nil, fmt.Errorf("release %s has no build for %s/%s", tag, u.goos, u.goarch)
	}
	arch, err := u.get(ctx, dl+file)
	if err != nil {
		return nil, err
	}
	if sum := sha256.Sum256(arch); hex.EncodeToString(sum[:]) != wantSum {
		return nil, fmt.Errorf("%s does not match checksums.txt; nothing changed", file)
	}
	if u.goos == "windows" {
		return fromZip(arch, name+"/coop.exe")
	}
	return fromTarGz(arch, name+"/coop")
}

func fromTarGz(data []byte, path string) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err != nil {
			return nil, fmt.Errorf("%s not in the archive: %w", path, err)
		}
		if h.Name == path {
			return io.ReadAll(tr)
		}
	}
}

func fromZip(data []byte, path string) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	f, err := zr.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%s not in the archive: %w", path, err)
	}
	defer f.Close()
	return io.ReadAll(f)
}

// replace writes bin next to the current binary, checks that it runs and
// reports tag, then swaps it in. Windows cannot overwrite a running .exe
// but can rename it, so there the old one is moved aside to coop.exe.old
// (removed by the next update).
func (u *updater) replace(ctx context.Context, bin []byte, tag string) error {
	dir := filepath.Dir(u.exe)
	old := u.exe + ".old"
	os.Remove(old) // left by the previous update on Windows

	tmp, err := os.CreateTemp(dir, ".coop-update-*")
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return fmt.Errorf("cannot write to %s; run coop update as the owner of that folder (sudo coop update, or an administrator terminal)", dir)
		}
		return err
	}
	name := tmp.Name()
	if u.goos == "windows" {
		tmp.Close()
		os.Remove(name)
		name += ".exe"
		tmp, err = os.Create(name)
		if err != nil {
			return err
		}
	}
	defer os.Remove(name)
	_, err = tmp.Write(bin)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err := os.Chmod(name, 0o755); err != nil {
		return err
	}
	if got, err := u.version(ctx, name); err != nil || got != tag {
		return fmt.Errorf("the downloaded coop does not run here (%q, %v); nothing changed", got, err)
	}

	if u.goos != "windows" {
		return os.Rename(name, u.exe)
	}
	if err := os.Rename(u.exe, old); err != nil {
		return err
	}
	if err := os.Rename(name, u.exe); err != nil {
		os.Rename(old, u.exe)
		return err
	}
	return nil
}

// packageManager names the package manager that owns exe, if any.
func packageManager(exe string) string {
	p := strings.ToLower(filepath.ToSlash(exe))
	switch {
	case strings.Contains(p, "/cellar/") || strings.Contains(p, "/homebrew/") || strings.Contains(p, "/linuxbrew/"):
		return "Homebrew (brew upgrade coop)"
	case strings.Contains(p, "/scoop/"):
		return "Scoop (scoop update coop)"
	case strings.Contains(p, "/winget/"):
		return "winget (winget upgrade coop)"
	}
	return ""
}

// newer reports whether tag is a later release than cur. A build that is
// not a release ("dev") is older than any release; a build from source
// between releases (v0.4.5-0.2026…, +dirty) sits just below the release it
// leads up to.
func newer(tag, cur string) bool {
	t, pre, ok := semver(tag)
	if !ok || pre {
		return false
	}
	c, cpre, ok := semver(cur)
	if !ok {
		return true
	}
	for i := range t {
		if t[i] != c[i] {
			return t[i] > c[i]
		}
	}
	return cpre
}

// semver parses vX.Y.Z; pre is set for a pre-release or build suffix.
func semver(v string) (r [3]int, pre bool, ok bool) {
	v = strings.TrimPrefix(v, "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v, pre = v[:i], true
	}
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return r, false, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return r, false, false
		}
		r[i] = n
	}
	return r, pre, true
}
