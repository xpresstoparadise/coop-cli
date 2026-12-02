package gitroom

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xpresstoparadise/coop-cli/internal/core"
)

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}

func TestBranchMode(t *testing.T) {
	ctx := context.Background()
	dirA, dirB := clones(t)
	// A has local work in progress: a dirty file and an unpushed commit.
	os.WriteFile(filepath.Join(dirA, "wip.txt"), []byte("draft"), 0o644)
	git(t, dirA, "commit", "--quiet", "--allow-empty", "-m", "local, unpushed")
	headA := gitOut(t, dirA, "rev-parse", "HEAD")

	optA := Options{Root: dirA, Slug: "orders", Branch: true, Poll: 20 * time.Millisecond, Sync: 20 * time.Millisecond}
	optB := optA
	optB.Root = dirB

	ra, err := Create(ctx, optA, core.NewRoom("Orders", 0))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Create(ctx, optB, core.NewRoom("Orders", 0)); err == nil {
		t.Fatal("a second room on the same branch must be refused")
	}
	rb, err := Open(ctx, optB)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := ra.Post(ctx, msg("A", core.Propose, "p1"), 0); err != nil {
		t.Fatal(err)
	}
	out, _, err := rb.Post(ctx, msg("B", core.Answer, "a2"), 0)
	if err != nil || out.Seq != 2 {
		t.Fatalf("B posts #%d, %v", out.Seq, err)
	}
	// Both post without syncing; one is renumbered.
	if _, _, err := ra.Post(ctx, msg("A", core.Note, "nA"), 2); err != nil {
		t.Fatal(err)
	}
	if _, _, err := rb.Post(ctx, msg("B", core.Note, "nB"), 2); err != nil {
		t.Fatal(err)
	}
	wctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	fresh, st, err := ra.Wait(wctx, 3, func(m core.Message) bool { return m.Side == "A" })
	if err != nil || len(fresh) != 1 || fresh[0].Body != "nB" || st.LastSeq != 4 {
		t.Fatalf("A sees %+v (%v)", fresh, err)
	}
	if _, _, err := rb.Post(ctx, msg("B", core.Ask, "again"), 4); !errors.Is(err, core.ErrNotYourTurn) {
		t.Fatalf("got %v, want not_your_turn", err)
	}

	// The user's checkout is untouched: same HEAD, same branch, the dirty
	// file still dirty, no coop/ folder in the working tree.
	if h := gitOut(t, dirA, "rev-parse", "HEAD"); h != headA {
		t.Fatal("HEAD moved")
	}
	if b := gitOut(t, dirA, "branch", "--show-current"); b != "main" {
		t.Fatalf("branch changed to %s", b)
	}
	if _, err := os.Stat(filepath.Join(dirA, "coop")); !os.IsNotExist(err) {
		t.Fatal("room files in the working tree")
	}
	if s := gitOut(t, dirA, "status", "--porcelain"); !strings.Contains(s, "wip.txt") {
		t.Fatalf("status: %q", s)
	}
	// The branch holds the thread under coop/orders/.
	files := gitOut(t, dirB, "ls-tree", "-r", "--name-only", "origin/coop/orders")
	if !strings.Contains(files, "coop/orders/thread/0004-") || !strings.Contains(files, "coop/orders/room.json") {
		t.Fatalf("branch tree:\n%s", files)
	}
	rooms, err := BranchRooms(ctx, dirB)
	if err != nil || len(rooms) != 1 || rooms[0] != "orders" {
		t.Fatalf("branch rooms: %v %v", rooms, err)
	}
}
