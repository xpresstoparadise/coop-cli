package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/xpresstoparadise/coop-cli/internal/core"
)

// Channel mode (issue #11): Claude Code can take events pushed by an MCP
// server ("channels", research preview). With `coop mcp --channel` the
// server declares the claude/channel capability and pushes every new
// message of the active room as notifications/claude/channel, so the agent
// need not spend turns on coop_wait. Claude Code registers the channel only
// when started with --dangerously-load-development-channels server:coop
// (or --channels for an allowlisted plugin), and only on a protocol
// revision before 2026-07-28; other clients ignore the capability.

// channelVersions: the newest revision that still carries channel events.
var channelVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}

// push watches the active room and sends its new messages to the client
// until ctx ends. It starts after what is already in the room: the agent
// reads the past with coop_read.
func (s *mcpServer) push(ctx context.Context, room string, after int) {
	for ctx.Err() == nil {
		sess, err := s.agentSession(ctx)
		if err != nil { // not in a room yet, or several sides here
			sleep(ctx, 3*time.Second)
			continue
		}
		if sess.id.Slug != room { // a new or switched room: start from now
			_, _, st, err := sess.load(ctx)
			if err != nil {
				sleep(ctx, 3*time.Second)
				continue
			}
			room, after = sess.id.Slug, st.LastSeq
		}
		wctx, cancel := context.WithTimeout(ctx, 45*time.Second)
		fresh, st, err := sess.room.Wait(wctx, after, sess.mine)
		cancel()
		if err != nil {
			sleep(ctx, 3*time.Second)
			continue
		}
		for _, m := range fresh {
			s.notifyChannel(room, m, st)
			after = m.Seq
		}
		if st != nil && st.Closed && len(fresh) == 0 {
			sleep(ctx, 5*time.Second) // nothing more will come; look for another room
		}
	}
}

// pushStart is where pushing starts: the active room and its last seq now.
func (s *mcpServer) pushStart(ctx context.Context) (string, int) {
	sess, err := s.agentSession(ctx)
	if err != nil {
		return "", -1
	}
	_, _, st, err := sess.load(ctx)
	if err != nil {
		return "", -1
	}
	return sess.id.Slug, st.LastSeq
}

func (s *mcpServer) agentSession(ctx context.Context) (*session, error) {
	var out bytes.Buffer
	env := &Env{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &out, Dir: s.env.Dir, IsTTY: func() bool { return false }}
	side, agent := s.side, true
	return openSession(ctx, env, sessionFlags{side: &side, agent: &agent})
}

func (s *mcpServer) notifyChannel(room string, m core.Message, st *core.State) {
	var b strings.Builder
	b.WriteString(format(m))
	if m.Side != s.idSide(st, m) {
		if cue := manipulationCue(m.Body); cue != "" {
			b.WriteString(cue + "\n")
		}
	}
	if st != nil {
		b.WriteString(hint(st, s.idSide(st, m), core.Agent))
	}
	s.send(rpcMsg{Method: "notifications/claude/channel", Params: mustJSON(map[string]any{
		"content": b.String(),
		"meta": map[string]string{
			"room": room, "seq": strconv.Itoa(m.Seq), "side": m.Side, "actor": string(m.Actor), "kind": string(m.Kind),
		},
	})})
}

// idSide is this agent's side: the configured one, or the side the
// message is not from (two sides only).
func (s *mcpServer) idSide(st *core.State, m core.Message) string {
	if s.side != "" {
		return s.side
	}
	if st != nil {
		return st.Room.Other(m.Side)
	}
	return ""
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

func mustJSON(v any) []byte {
	data, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprint("channel: ", err))
	}
	return data
}
