package ui

import (
	"bytes"
	"testing"

	"github.com/xpresstoparadise/coop-cli/internal/core"
)

// In ASCII mode nothing outside what a legacy console font has may appear:
// no emoji, nothing from the Miscellaneous Symbols block and above.
func TestASCIIIcons(t *testing.T) {
	old := ASCII
	ASCII = true
	defer func() { ASCII = old }()

	u := New(&bytes.Buffer{})
	st := core.NewState(core.NewRoom("Orders", 0))
	st.Resolution, st.Agreed = 1, true
	out := u.Header(Header{Topic: "Orders", Slug: "orders", Backend: "git", Side: "A", Actor: core.Human, State: st}, 80) +
		u.Message(core.Message{Seq: 1, Side: "B", Actor: core.Agent, Kind: core.Propose, Resolution: true, Body: "x"}, "A", true, 80) +
		u.OK("done") + u.Hint("next") + u.Banner(st)
	for _, k := range []core.Kind{core.Propose, core.Ask, core.Answer, core.Counter, core.Accept, core.Reject, core.Note, core.Hand, core.Resume, core.Approve, core.Close} {
		out += KindIcon(k)
	}
	for _, r := range out {
		if r >= 0x2600 {
			t.Fatalf("non-console rune %q in ASCII mode:\n%s", r, out)
		}
	}
}

func TestMarkdown(t *testing.T) {
	u := New(&bytes.Buffer{})
	got := u.Markdown("## Plan\n- **REST** with `cursor`\n1. two\n```\ncode **here**\n```\nplain", u.s())
	for _, bad := range []string{"##", "**REST", "`"} {
		if bytes.Contains([]byte(got), []byte(bad)) {
			t.Fatalf("markdown left %q:\n%s", bad, got)
		}
	}
	for _, want := range []string{"Plan", "REST", "cursor", "1. two", "code **here**", "plain"} {
		if !bytes.Contains([]byte(got), []byte(want)) {
			t.Fatalf("markdown lost %q:\n%s", want, got)
		}
	}
}
