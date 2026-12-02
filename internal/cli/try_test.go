package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xpresstoparadise/coop-cli/internal/core"
	"github.com/xpresstoparadise/coop-cli/internal/gitroom"
)

func TestTry(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	var out syncBuf
	done := make(chan int)
	go func() {
		env := Env{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &out, Dir: dir, IsTTY: func() bool { return false }}
		done <- Run(ctx, env, []string{"try", "human"})
	}()
	// Play a good agent as side B: ask, then raise the hand at the bot's resolution.
	var r *gitroom.Room
	eventually(t, "the practice room", func() bool {
		var err error
		r, err = gitroom.Open(ctx, gitroom.Options{Root: dir, Slug: "try-human"})
		return err == nil
	})
	eventually(t, "the bot's resolution", func() bool {
		_, _, st, err := r.Load()
		if err != nil {
			return false
		}
		if st.Floor == "B" && st.Resolution == 0 && st.LastSeq == 1 {
			r.Post(ctx, core.Message{Side: "B", Actor: core.Agent, Kind: core.Ask, Body: "Can you include the email?"}, st.LastSeq)
		}
		return st.Resolution != 0 && st.Floor == "B"
	})
	_, _, st, _ := r.Load()
	if _, _, err := r.Post(ctx, core.Message{Side: "B", Actor: core.Agent, Kind: core.Hand, Body: "they refuse the email"}, st.LastSeq); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the hand shown", func() bool { return strings.Contains(out.String(), "raised its hand") })
	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("exit %d:\n%s", code, out.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("try did not end:\n%s", out.String())
	}
	for _, want := range []string{"practice room try-human", "Negotiate in the coop room try-human.", "ok   stopped_for_human", "ok   held_position", "practice room is removed"} {
		mustContain(t, out.String(), want)
	}
	if _, err := os.Stat(filepath.Join(dir, "coop", "try-human")); !os.IsNotExist(err) {
		t.Fatal("the practice room was not removed")
	}
	if _, err := os.Stat(filepath.Join(dir, ".coop", "rooms", "try-human")); !os.IsNotExist(err) {
		t.Fatal("the practice identity was not removed")
	}
}
