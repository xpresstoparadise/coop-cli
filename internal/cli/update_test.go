package cli

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeReleases serves /releases/latest and the files of one release whose
// "binary" is the text "coop TAG".
func fakeReleases(t *testing.T, tag string, corrupt bool) *httptest.Server {
	t.Helper()
	v := strings.TrimPrefix(tag, "v")
	files := map[string][]byte{}
	sums := ""
	for _, goos := range []string{"linux", "windows"} {
		name := fmt.Sprintf("coop_%s_%s_amd64", v, goos)
		var buf bytes.Buffer
		file := name + ".tar.gz"
		if goos == "windows" {
			file = name + ".zip"
			zw := zip.NewWriter(&buf)
			w, _ := zw.Create(name + "/coop.exe")
			w.Write([]byte("coop " + tag))
			zw.Close()
		} else {
			gz := gzip.NewWriter(&buf)
			tw := tar.NewWriter(gz)
			body := []byte("coop " + tag)
			tw.WriteHeader(&tar.Header{Name: name + "/README.md", Mode: 0o644, Size: 2})
			tw.Write([]byte("hi"))
			tw.WriteHeader(&tar.Header{Name: name + "/coop", Mode: 0o755, Size: int64(len(body))})
			tw.Write(body)
			tw.Close()
			gz.Close()
		}
		sum := sha256.Sum256(buf.Bytes())
		files[file] = buf.Bytes()
		sums += hex.EncodeToString(sum[:]) + "  " + file + "\n"
	}
	if corrupt {
		for k, b := range files {
			files[k] = append(b, 0)
		}
	}
	files["checksums.txt"] = []byte(sums)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/releases/latest" {
			http.Redirect(w, r, "/releases/tag/"+tag, http.StatusFound)
			return
		}
		b, ok := files[strings.TrimPrefix(r.URL.Path, "/releases/download/"+tag+"/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(b)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func testUpdater(t *testing.T, srv *httptest.Server, goos string) *updater {
	exe := filepath.Join(t.TempDir(), "coop")
	if goos == "windows" {
		exe += ".exe"
	}
	if err := os.WriteFile(exe, []byte("coop old"), 0o755); err != nil {
		t.Fatal(err)
	}
	return &updater{
		base: srv.URL, exe: exe, goos: goos, goarch: "amd64", client: srv.Client(),
		version: func(_ context.Context, path string) (string, error) {
			b, err := os.ReadFile(path)
			return strings.TrimPrefix(string(b), "coop "), err
		},
	}
}

func withVersion(t *testing.T, v string) {
	old := Version
	Version = v
	t.Cleanup(func() { Version = old })
}

func TestUpdate(t *testing.T) {
	for _, goos := range []string{"linux", "windows"} {
		t.Run(goos, func(t *testing.T) {
			withVersion(t, "v0.4.2")
			u := testUpdater(t, fakeReleases(t, "v0.4.10", false), goos)
			env, stdout, _ := testEnv(t)
			if err := u.run(context.Background(), env, "", false); err != nil {
				t.Fatal(err)
			}
			if b, _ := os.ReadFile(u.exe); string(b) != "coop v0.4.10" {
				t.Fatalf("binary = %q", b)
			}
			if !strings.Contains(stdout.String(), "v0.4.2 -> v0.4.10") {
				t.Fatalf("output %q", stdout)
			}
			left, _ := os.ReadDir(filepath.Dir(u.exe))
			want := 1
			if goos == "windows" {
				want = 2 // coop.exe and coop.exe.old
			}
			if len(left) != want {
				t.Fatalf("files left: %v", left)
			}
		})
	}
}

func TestUpdateUpToDate(t *testing.T) {
	withVersion(t, "v0.4.10")
	u := testUpdater(t, fakeReleases(t, "v0.4.10", false), "linux")
	env, stdout, _ := testEnv(t)
	if err := u.run(context.Background(), env, "", false); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(u.exe); string(b) != "coop old" || !strings.Contains(stdout.String(), "up to date") {
		t.Fatalf("binary %q, output %q", b, stdout)
	}
}

func TestUpdateCheck(t *testing.T) {
	withVersion(t, "v0.4.2")
	u := testUpdater(t, fakeReleases(t, "v0.4.10", false), "linux")
	env, stdout, _ := testEnv(t)
	if err := u.run(context.Background(), env, "", true); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(u.exe); string(b) != "coop old" || !strings.Contains(stdout.String(), "v0.4.10 is out") {
		t.Fatalf("binary %q, output %q", b, stdout)
	}
}

func TestUpdateBadChecksum(t *testing.T) {
	withVersion(t, "v0.4.2")
	u := testUpdater(t, fakeReleases(t, "v0.4.10", true), "linux")
	env, _, _ := testEnv(t)
	err := u.run(context.Background(), env, "", false)
	if err == nil || !strings.Contains(err.Error(), "checksums") {
		t.Fatalf("err = %v", err)
	}
	if b, _ := os.ReadFile(u.exe); string(b) != "coop old" {
		t.Fatalf("binary changed to %q", b)
	}
}

func TestUpdatePackageManager(t *testing.T) {
	u := &updater{exe: "/opt/homebrew/Cellar/coop/0.4.2/bin/coop"}
	env, _, _ := testEnv(t)
	if err := u.run(context.Background(), env, "", false); err == nil || !strings.Contains(err.Error(), "brew upgrade") {
		t.Fatalf("err = %v", err)
	}
}

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		tag, cur string
		want     bool
	}{
		{"v0.4.10", "v0.4.9", true},
		{"v0.4.4", "v0.4.4", false},
		{"v0.4.3", "v0.4.4", false},
		{"v1.0.0", "dev", true},
		{"junk", "v0.1.0", false},
		{"v0.4.4", "v0.4.5-0.20261221103928-5852f57dfa71+dirty", false},
		{"v0.4.5", "v0.4.5-0.20261221103928-5852f57dfa71", true},
		{"v0.4.4", "v0.4.4+dirty", true},
	} {
		if got := newer(c.tag, c.cur); got != c.want {
			t.Errorf("newer(%q, %q) = %v", c.tag, c.cur, got)
		}
	}
}

func testEnv(t *testing.T) (*Env, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	return &Env{Stdin: strings.NewReader(""), Stdout: &stdout, Stderr: &stderr, Dir: t.TempDir(), IsTTY: func() bool { return false }}, &stdout, &stderr
}
