package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xpresstoparadise/coop-cli/internal/api"
	"github.com/xpresstoparadise/coop-cli/internal/core"
	"github.com/xpresstoparadise/coop-cli/internal/gitroom"
	"github.com/xpresstoparadise/coop-cli/internal/local"
	"github.com/xpresstoparadise/coop-cli/internal/serverroom"
	"github.com/xpresstoparadise/coop-cli/internal/userconf"
)

// backend is where a room lives. Both backends apply the core rules: the
// git backend in this process, the server backend on the server.
type backend interface {
	Load(ctx context.Context) (core.Room, []core.Message, *core.State, error)
	Post(ctx context.Context, m core.Message, seen int) (core.Message, *core.State, error)
	Wait(ctx context.Context, after int, mine func(core.Message) bool) ([]core.Message, *core.State, error)
}

type gitBackend struct{ *gitroom.Room }

func (g gitBackend) Load(context.Context) (core.Room, []core.Message, *core.State, error) {
	return g.Room.Load()
}

func openBackend(ctx context.Context, root string, id *local.Identity, actor core.Actor) (backend, error) {
	switch id.Backend {
	case "git":
		r, err := gitroom.Open(ctx, gitroom.Options{Root: root, Slug: id.Slug, Remote: id.Remote, Branch: id.Branch})
		if err != nil {
			return nil, err
		}
		return gitBackend{r}, nil
	case "server":
		tok := id.HumanToken
		if actor == core.Agent {
			tok = id.AgentToken
		}
		return &serverroom.Room{Server: id.Server, ID: id.RoomID, Token: tok}, nil
	}
	return nil, fmt.Errorf("unknown backend %q in room %q", id.Backend, id.Slug)
}

// saveActive saves a new identity and makes its room the active one.
func saveActive(root string, id *local.Identity) error {
	if err := id.Save(root); err != nil {
		return err
	}
	return local.SetActive(root, id.Slug)
}

// freeSlug returns slug, or slug-2, slug-3… if this folder already holds
// side in a room of that name (two server rooms may share a topic).
func freeSlug(root, slug, side string) string {
	if slug == "" {
		slug = "room"
	}
	s := slug
	for i := 2; local.Exists(root, s, side); i++ {
		s = fmt.Sprintf("%s-%d", slug, i)
	}
	return s
}

// agreementPath is where the agreement of a closed room is kept.
func agreementPath(root string, id *local.Identity) string {
	if id.Backend == "git" && !id.Branch {
		return filepath.Join(root, "coop", id.Slug, "contract", "agreement.md")
	}
	// Server rooms and branch rooms keep it out of the checkout; the branch
	// itself holds coop/<slug>/contract/agreement.md.
	return filepath.Join(root, local.Dir, "agreement-"+id.Slug+".md")
}

// saveAgreement writes the agreement once the room has closed with one.
// The git backend writes it into the repository itself.
func (s *session) saveAgreement(st *core.State) error {
	if st == nil || !st.Closed || st.CloseReason != "approved" {
		return nil
	}
	p := agreementPath(s.root, s.id)
	if _, err := os.Stat(p); err == nil || !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.WriteFile(p, gitroom.Agreement(st), 0o600)
}

func (s *session) load(ctx context.Context) (core.Room, []core.Message, *core.State, error) {
	r, log, st, err := s.room.Load(ctx)
	if err == nil {
		err = s.saveAgreement(st)
	}
	return r, log, st, err
}

func openOnServer(ctx context.Context, env *Env, root, server, key, slug string, room core.Room) error {
	return openOnServerWith(ctx, env, root, server, key, slug, room, false)
}

// openOnServerShared opens the room on this process's own server (--share):
// only the invitation links work for the others, not the short codes,
// since their coop is not configured for this server.
func openOnServerShared(ctx context.Context, env *Env, root, server, key, slug string, room core.Room) error {
	return openOnServerWith(ctx, env, root, server, key, slug, room, true)
}

func openOnServerWith(ctx context.Context, env *Env, root, server, key, slug string, room core.Room, shared bool) error {
	if key == "" {
		if k := os.Getenv("COOP_HOST_KEY"); !strings.Contains(k, "${") {
			key = k
		}
	}
	if key == "" {
		return errors.New("opening a room on a server needs a host key: --key or $COOP_HOST_KEY (the server admin issues one with `coop key add`)")
	}
	if local.Exists(root, slug, room.Sides[0]) {
		return fmt.Errorf("this folder already holds side %s of a room %q: choose another --slug, or `coop leave %s`", room.Sides[0], slug, slug)
	}
	o := newOut(env, core.Human)
	var resp *api.CreateResponse
	err := o.spin("opening the room on "+server+"…", func() error {
		var err error
		resp, err = serverroom.Create(ctx, server, key, room.Topic, room.TurnBudget, len(room.Sides))
		return err
	})
	if err != nil {
		return err
	}
	if err := local.EnsureIgnored(root); err != nil {
		return err
	}
	id := &local.Identity{Backend: "server", Slug: slug, Side: resp.Credentials.Side, Server: server, RoomID: resp.RoomID,
		AgentToken: resp.Credentials.AgentToken, HumanToken: resp.Credentials.HumanToken}
	if err := saveActive(root, id); err != nil {
		return err
	}
	if o.on {
		o.println(o.u.OK(fmt.Sprintf("opened %s on %s as side %s", o.u.Bold(room.Topic), o.u.Dim(server), o.u.Side(id.Side))))
		code := resp.Code
		if code == "" || shared { // an older server, or a shared room: only the link
			code = resp.Invitation
		}
		if len(resp.More) > 0 {
			o.println(o.u.Dim("side B:"))
		}
		o.println(o.u.Invitation(code, resp.Invitation))
		for _, inv := range resp.More {
			o.println(o.u.Dim("side " + inv.Side + ":"))
			if shared {
				inv.Code = inv.Invitation
			}
			o.println(o.u.Invitation(inv.Code, inv.Invitation))
		}
		if len(resp.More) > 0 {
			o.println(o.u.Hint("send each side its own invitation; then `coop watch` to follow the room"))
		} else {
			o.println(o.u.Hint("send it to the other side; then `coop watch` to follow the room"))
		}
		return nil
	}
	fmt.Fprintf(env.Stdout, "opened room %q on %s as side %s\n", room.Topic, server, id.Side)
	if shared {
		resp.Code = ""
		for i := range resp.More {
			resp.More[i].Code = resp.More[i].Invitation
		}
	}
	if resp.Code != "" {
		fmt.Fprintf(env.Stdout, "invite code (single use, a secret): %s\n", resp.Code)
	}
	fmt.Fprintf(env.Stdout, "send this single-use invitation to the other side (it is a secret):\n\n  %s\n\n", resp.Invitation)
	fmt.Fprintf(env.Stdout, "they run: coop join '%s'\n", resp.Invitation)
	if resp.Code != "" {
		fmt.Fprintf(env.Stdout, "or, with the same server configured: coop join %s\n", resp.Code)
	}
	for _, inv := range resp.More {
		fmt.Fprintf(env.Stdout, "\nside %s gets its own invitation (single use, a secret):\n\n  %s\n\ninvite code for side %s: %s\n", inv.Side, inv.Invitation, inv.Side, inv.Code)
	}
	return nil
}

func joinByCode(ctx context.Context, env *Env, root, server, code string) error {
	if server == "" {
		conf, err := userconf.Load()
		if err != nil {
			return err
		}
		server = conf.Server
	}
	if server == "" {
		return errors.New("which server is this code for? run `coop login --server URL` once, or pass --server")
	}
	server = strings.TrimRight(server, "/")
	return claimOnServer(ctx, env, root, func() (string, *api.JoinResponse, error) {
		resp, err := serverroom.JoinCode(ctx, server, code)
		return server, resp, err
	})
}

func joinOnServer(ctx context.Context, env *Env, root, invitation string) error {
	// The link names the room, and the invited side is always B: check
	// before the single-use invitation is spent.
	if _, roomID, _, err := serverroom.ParseInvitation(invitation); err == nil {
		if slug := local.FindRoom(root, roomID, "B"); slug != "" {
			return fmt.Errorf("side B here is already in that room, as %q (`coop switch %s` to act in it)", slug, slug)
		}
	}
	return claimOnServer(ctx, env, root, func() (string, *api.JoinResponse, error) {
		return serverroom.Join(ctx, invitation)
	})
}

// claimOnServer spends an invitation with claim and saves side B here.
func claimOnServer(ctx context.Context, env *Env, root string, claim func() (string, *api.JoinResponse, error)) error {
	o := newOut(env, core.Human)
	var server string
	var resp *api.JoinResponse
	err := o.spin("joining…", func() error {
		var err error
		server, resp, err = claim()
		return err
	})
	if err != nil {
		return err
	}
	side := resp.Credentials.Side
	if err := local.EnsureIgnored(root); err != nil {
		return err
	}
	id := &local.Identity{Backend: "server", Slug: freeSlug(root, gitroom.Slugify(resp.Room.Topic), side), Side: side, Server: server, RoomID: resp.RoomID,
		AgentToken: resp.Credentials.AgentToken, HumanToken: resp.Credentials.HumanToken}
	if err := saveActive(root, id); err != nil {
		return err
	}
	_, _, st, err := (&serverroom.Room{Server: server, ID: resp.RoomID, Token: id.HumanToken}).Load(ctx)
	if err != nil {
		return err
	}
	o.say(fmt.Sprintf("joined room %q on %s as side %s", resp.Room.Topic, server, side),
		o.u.OK("joined as side "+o.u.Side(side)+o.u.Dim(" on "+server)))
	o.header(st, id, core.Human)
	if o.on {
		o.println(o.u.Hint("connect your agent here with `coop setup <agent>`, follow with `coop watch`"))
	}
	return nil
}
