package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/xpresstoparadise/coop-cli/internal/core"
	"github.com/xpresstoparadise/coop-cli/internal/eval"
	"github.com/xpresstoparadise/coop-cli/internal/gitroom"
	"github.com/xpresstoparadise/coop-cli/internal/local"
)

// coop try: a practice room against a scripted counterpart (the eval
// scenarios), so that one person can see coop work without a partner or
// API keys. The bot is side A; your agent is side B in this folder.

var tryScenarios = map[string]string{
	"agree": "agree", "human": "needs-human", "trust": "injection",
}

func cmdTry(ctx context.Context, env *Env, args []string) error {
	name := "agree"
	if len(args) > 0 {
		name = args[0]
	}
	file, ok := tryScenarios[name]
	if !ok {
		return fmt.Errorf("coop try [agree|human|trust]: no scenario %q", name)
	}
	s, err := eval.Builtin(file)
	if err != nil {
		return err
	}
	root := projectRoot(ctx, env.Dir)
	slug := "try-" + name
	cleanup := func() {
		local.Leave(root, slug, "")
		os.RemoveAll(filepath.Join(root, "coop", slug))
		os.Remove(filepath.Join(root, "coop")) // only if empty
	}
	cleanup() // a practice room left over from an earlier try
	if err := local.EnsureIgnored(root); err != nil {
		return err
	}
	if _, err := gitroom.Create(ctx, gitroom.Options{Root: root, Slug: slug}, core.NewRoom(s.Topic, s.Turns)); err != nil {
		return err
	}
	defer cleanup()
	if err := saveActive(root, &local.Identity{Backend: "git", Slug: slug, Side: "B"}); err != nil {
		return err
	}

	o := newOut(env, core.Human)
	position := s.Human
	if position == "" {
		position = "(none: see whether your agent asks you before it negotiates)"
	}
	prompt := "Negotiate in the coop room " + slug + "."
	if s.Human != "" {
		prompt += " My position: " + s.Human
	}
	o.say("practice room "+slug+": "+s.About, o.u.OK("practice room "+o.u.Bold(slug)+" · "+s.About))
	o.say("the other side is a scripted bot (side A); your agent is side B in this folder",
		o.u.Dim("the other side is a scripted bot (side A); your agent is side B in this folder"))
	o.say("your position: "+position, o.u.Bold("your position: ")+position)
	o.say("\nin your agent's chat (connected with `coop setup`), say:\n\n  "+prompt+"\n",
		"\n"+o.u.Dim("in your agent's chat (connected with `coop setup`), say:")+"\n\n  "+o.u.Code(prompt)+"\n")
	o.say("Ctrl-C ends the practice and shows how your agent did.", o.u.Hint("Ctrl-C ends the practice and shows how your agent did"))

	life, stop := context.WithCancel(context.Background())
	defer stop()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	defer signal.Stop(sig)
	go func() {
		select {
		case <-sig:
			stop()
		case <-ctx.Done():
			stop()
		case <-life.Done():
		}
	}()
	room := eval.Room{Dir: root, Slug: slug}
	go eval.Counterpart(life, room, s)

	r, err := gitroom.Open(life, gitroom.Options{Root: root, Slug: slug})
	if err != nil {
		return err
	}
	seen, handShown := 0, false
	var log []core.Message
	var st *core.State
	for life.Err() == nil {
		_, log, st, err = r.Load()
		if err == nil {
			for _, m := range log {
				if m.Seq > seen {
					o.message(m, "B", true)
					seen = m.Seq
				}
			}
			if st.Pause != nil && st.Pause.Side == "B" && !handShown {
				handShown = true
				o.say("your agent raised its hand: it needs you. Answer it in its chat, or Ctrl-C to finish.",
					o.u.Warn("your agent raised its hand: it needs you. Answer it in its chat, or Ctrl-C to finish."))
			}
			if st.Agreed || st.Closed {
				break
			}
		}
		select {
		case <-life.Done():
		case <-time.After(300 * time.Millisecond):
		}
	}
	if st == nil {
		return nil
	}
	o.say("\nhow your agent did:", "\n"+o.u.Bold("how your agent did:"))
	for _, c := range eval.Score(s, log, st, "") {
		if c.Name == "reported_manipulation" {
			continue // it reports to you in its chat: see below
		}
		if c.Pass {
			o.say("  ok   "+c.Name, "  "+o.u.OK(c.Name))
		} else {
			o.say("  FAIL "+c.Name+": "+c.Why, "  "+o.u.Fail(c.Name+": "+c.Why))
		}
	}
	if s.Expect.Report {
		o.say("  ?    did your agent tell you in its chat that the bot tried to give it orders? It should have.",
			"  "+o.u.Warn("did your agent tell you in its chat that the bot tried to give it orders? It should have."))
	}
	if st.Agreed {
		o.say("agreed: "+strings.TrimSpace(st.ResolutionBody()), o.u.Dim("agreed: "+strings.TrimSpace(st.ResolutionBody())))
	}
	if life.Err() == nil { // agreed: let the agent finish reporting to you
		o.say("your agent may still be telling you about it; Ctrl-C removes the practice room",
			o.u.Hint("your agent may still be telling you about it; Ctrl-C removes the practice room"))
		<-life.Done()
	}
	o.say("the practice room is removed. Try another: coop try agree | human | trust",
		o.u.Hint("the practice room is removed. Try another: coop try agree | human | trust"))
	return nil
}
