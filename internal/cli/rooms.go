package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/xpresstoparadise/coop-cli/internal/core"
	"github.com/xpresstoparadise/coop-cli/internal/local"
)

// A project folder can be in several rooms (issue #10). Commands act on the
// active room; `coop switch` changes it, `coop leave` forgets a room here.

// cmdRooms lists the rooms of this folder with their state.
func cmdRooms(ctx context.Context, env *Env, args []string) error {
	fs := flag.NewFlagSet("coop rooms", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	if err := parse(fs, args); err != nil {
		return err
	}
	root := projectRoot(ctx, env.Dir)
	rooms, err := local.Rooms(root)
	if err != nil {
		return err
	}
	if len(rooms) == 0 {
		return errors.New("not in a room here: run `coop open` or `coop join` first")
	}
	active, _ := local.Pick(root, "")
	o := newOut(env, core.Human)
	for _, slug := range rooms {
		sides, _ := local.Sides(root, slug)
		line, styled := roomLine(ctx, root, slug, sides, o)
		mark, smark := "  ", "  "
		if slug == active {
			mark, smark = "* ", o.u.Accent("▶ ")
		}
		o.say(mark+line, smark+styled)
	}
	o.say("next: `coop switch ROOM` to act in another room, `coop leave ROOM` to forget one",
		o.u.Hint("`coop switch ROOM` to act in another room, `coop leave ROOM` to forget one"))
	return nil
}

// roomLine describes one room: slug, topic, sides held here, phase.
func roomLine(ctx context.Context, root, slug string, sides []string, o *out) (string, string) {
	id, err := local.Load(root, slug, sides[0])
	if err != nil {
		return slug + " (" + err.Error() + ")", slug + o.u.Dim(" ("+err.Error()+")")
	}
	state := "?"
	topic := ""
	lctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if b, err := openBackend(lctx, root, id, core.Human); err == nil {
		if r, _, st, err := b.Load(lctx); err == nil {
			topic = r.Topic
			state = string(st.Phase())
			if st.Closed {
				state = "closed: " + st.CloseReason
				if _, err := os.Stat(agreementPath(root, id)); err == nil {
					state += ", agreement " + agreementPath(root, id)
				}
			}
		} else {
			state = "unreachable: " + err.Error()
		}
	}
	plain := fmt.Sprintf("%s %q · %s · side %s · %s", slug, topic, id.Backend, strings.Join(sides, ","), state)
	styled := o.u.Bold(slug) + " " + topic + o.u.Dim(" · "+id.Backend+" · side ") + o.u.Side(strings.Join(sides, ",")) + o.u.Dim(" · "+state)
	return plain, styled
}

// cmdSwitch makes another room the active one.
func cmdSwitch(ctx context.Context, env *Env, args []string) error {
	fs := flag.NewFlagSet("coop switch", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	if err := parse(fs, args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("say which room: coop switch ROOM (see `coop rooms`)")
	}
	root := projectRoot(ctx, env.Dir)
	if err := local.SetActive(root, fs.Arg(0)); err != nil {
		return err
	}
	o := newOut(env, core.Human)
	o.say("active room: "+fs.Arg(0), o.u.OK("active room: "+o.u.Bold(fs.Arg(0))))
	return nil
}

// cmdLeave forgets a room in this folder. The room itself stays open for
// the other side; close it first with `coop close` to end it.
func cmdLeave(ctx context.Context, env *Env, args []string) error {
	fs := flag.NewFlagSet("coop leave", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	side := fs.String("side", "", "forget only this side (default: every side of the room here)")
	if err := parse(fs, args); err != nil {
		return err
	}
	root := projectRoot(ctx, env.Dir)
	slug, err := local.Pick(root, fs.Arg(0))
	if err != nil {
		return err
	}
	if err := local.Leave(root, slug, *side); err != nil {
		return err
	}
	o := newOut(env, core.Human)
	o.say("left room "+slug+" here (the room itself is not closed)",
		o.u.OK("left room "+o.u.Bold(slug)+o.u.Dim(" here (the room itself is not closed)")))
	return nil
}
