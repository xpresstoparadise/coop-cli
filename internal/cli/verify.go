package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/xpresstoparadise/coop-cli/internal/core"
)

// cmdVerify checks the hash chain of a room's log (issue #13): of an
// exported JSON file, or of the current room. Every approval pins the log
// it approved; an edit of any earlier message shows up here.
func cmdVerify(ctx context.Context, env *Env, args []string) error {
	fs, sf := newFlags("verify", env, false)
	if err := parse(fs, args); err != nil {
		return err
	}
	var (
		room   core.Room
		log    []core.Message
		head   string
		hashes []string
		what   string
	)
	if fs.NArg() > 0 {
		data, err := os.ReadFile(fs.Arg(0))
		if err != nil {
			return err
		}
		var exp struct {
			Room   core.Room      `json:"room"`
			Head   string         `json:"head"`
			Hashes []string       `json:"hashes"`
			Log    []core.Message `json:"log"`
		}
		if err := json.Unmarshal(data, &exp); err != nil {
			return fmt.Errorf("%s: not a `coop export --format json` file: %w", fs.Arg(0), err)
		}
		room, log, head, hashes, what = exp.Room, exp.Log, exp.Head, exp.Hashes, fs.Arg(0)
	} else {
		s, err := openSession(ctx, env, sf)
		if err != nil {
			return err
		}
		r, l, _, err := s.load(ctx)
		if err != nil {
			return err
		}
		room, log, what = r, l, "room "+s.id.Slug
	}

	chain := core.Chain(room, log)
	var problems []string
	if _, err := core.Replay(room, log); err != nil {
		problems = append(problems, "the log breaks the room rules: "+err.Error())
	}
	if hashes != nil {
		for i := range chain {
			if i >= len(hashes) || hashes[i] != chain[i] {
				problems = append(problems, fmt.Sprintf("message #%d does not match its listed hash", i+1))
				break
			}
		}
	}
	if head != "" && head != core.Head(room, log) {
		problems = append(problems, "the head hash does not match the log")
	}
	problems = append(problems, core.Verify(room, log)...)

	o := newOut(env, core.Human)
	if len(problems) > 0 {
		for _, p := range problems {
			o.say("problem: "+p, o.u.Fail(p))
		}
		return errors.New(what + ": verification failed")
	}
	h := core.Head(room, log)
	o.say(fmt.Sprintf("%s: %d messages, hash chain and approvals check out\nhead: %s", what, len(log), h),
		o.u.OK(fmt.Sprintf("%s: %d messages, hash chain and approvals check out", what, len(log)))+"\n"+o.u.Dim("head: "+h))
	return nil
}
