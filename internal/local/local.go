// Package local keeps what a project knows about its rooms: one identity per
// room and side in .coop/rooms/<slug>/<side>.json, and the active room in
// .coop/active. A project can be in several rooms; commands act on the
// active one unless told otherwise (--room or $COOP_ROOM).
package local

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Dir is the folder, relative to the project root, that holds identities.
const Dir = ".coop"

// Identity is what one side knows about the room it is in.
type Identity struct {
	Backend string `json:"backend"` // "git" or "server"
	Slug    string `json:"slug"`
	Side    string `json:"side"`
	Remote  bool   `json:"remote,omitempty"` // git: sync through the remote
	Branch  bool   `json:"branch,omitempty"` // git: the room lives on branch coop/<slug>

	// Server backend.
	Server     string `json:"server,omitempty"`
	RoomID     string `json:"room_id,omitempty"`
	AgentToken string `json:"agent_token,omitempty"`
	HumanToken string `json:"human_token,omitempty"`

	// SeenAgent and SeenHuman are the last seq each actor has read.
	SeenAgent int `json:"seen_agent"`
	SeenHuman int `json:"seen_human"`
}

func roomsDir(root string) string         { return filepath.Join(root, Dir, "rooms") }
func roomDir(root, slug string) string    { return filepath.Join(roomsDir(root), slug) }
func path(root, slug, side string) string { return filepath.Join(roomDir(root, slug), side+".json") }
func activePath(root string) string       { return filepath.Join(root, Dir, "active") }

// Save writes the identity with owner-only permissions.
func (id *Identity) Save(root string) error {
	if err := os.MkdirAll(roomDir(root, id.Slug), 0o700); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(id, "", "  ")
	p := path(root, id.Slug, id.Side)
	if err := os.WriteFile(p+".tmp", append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

// Exists reports whether this project already holds side in room slug.
func Exists(root, slug, side string) bool {
	_, err := os.Stat(path(root, slug, side))
	return err == nil
}

// Rooms lists the rooms this project is in, by slug.
func Rooms(root string) ([]string, error) {
	if err := migrate(root); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(roomsDir(root))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rooms []string
	for _, e := range entries {
		if e.IsDir() {
			if sides, _ := Sides(root, e.Name()); len(sides) > 0 {
				rooms = append(rooms, e.Name())
			}
		}
	}
	sort.Strings(rooms)
	return rooms, nil
}

// Sides lists the sides this project holds in room slug.
func Sides(root, slug string) ([]string, error) {
	entries, err := os.ReadDir(roomDir(root, slug))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var sides []string
	for _, e := range entries {
		if n := e.Name(); strings.HasSuffix(n, ".json") && !e.IsDir() {
			sides = append(sides, strings.TrimSuffix(n, ".json"))
		}
	}
	sort.Strings(sides)
	return sides, nil
}

// Active returns the active room, or "" if none is set or it is gone.
func Active(root string) string {
	data, err := os.ReadFile(activePath(root))
	if err != nil {
		return ""
	}
	slug := strings.TrimSpace(string(data))
	if sides, _ := Sides(root, slug); len(sides) == 0 {
		return ""
	}
	return slug
}

// SetActive makes slug the room that commands act on.
func SetActive(root, slug string) error {
	if sides, _ := Sides(root, slug); len(sides) == 0 {
		return fmt.Errorf("not in a room %q here (see `coop rooms`)", slug)
	}
	return os.WriteFile(activePath(root), []byte(slug+"\n"), 0o600)
}

// Leave forgets side (or every side, if side is "") of room slug here. It
// does not close the room; the agreement file, if any, stays.
func Leave(root, slug, side string) error {
	sides, err := Sides(root, slug)
	if err != nil {
		return err
	}
	if len(sides) == 0 {
		return fmt.Errorf("not in a room %q here (see `coop rooms`)", slug)
	}
	if side == "" {
		if err := os.RemoveAll(roomDir(root, slug)); err != nil {
			return err
		}
	} else {
		if err := os.Remove(path(root, slug, side)); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("side %s is not in room %q here", side, slug)
			}
			return err
		}
		if rest, _ := Sides(root, slug); len(rest) == 0 {
			os.RemoveAll(roomDir(root, slug))
		}
	}
	if Active(root) == "" {
		os.Remove(activePath(root))
	}
	return nil
}

// Load returns the identity to act as. room "" means $COOP_ROOM, the active
// room, or the only room here; side "" means $COOP_SIDE or the only side
// this project holds in that room.
func Load(root, room, side string) (*Identity, error) {
	slug, err := Pick(root, room)
	if err != nil {
		return nil, err
	}
	if side == "" {
		side = os.Getenv("COOP_SIDE")
	}
	if side == "" {
		sides, err := Sides(root, slug)
		if err != nil {
			return nil, err
		}
		switch len(sides) {
		case 1:
			side = sides[0]
		default:
			return nil, fmt.Errorf("this folder has sides %s in room %q: choose one with --side or COOP_SIDE", strings.Join(sides, ", "), slug)
		}
	}
	data, err := os.ReadFile(path(root, slug, side))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("no identity for side %s in room %q here: run `coop join` first", side, slug)
	}
	if err != nil {
		return nil, err
	}
	var id Identity
	if err := json.Unmarshal(data, &id); err != nil {
		return nil, fmt.Errorf("%s: %w", path(root, slug, side), err)
	}
	return &id, nil
}

// FindRoom returns the slug under which this folder holds side of the
// server room with the given id, or "".
func FindRoom(root, roomID, side string) string {
	rooms, _ := Rooms(root)
	for _, slug := range rooms {
		if id, err := Load(root, slug, side); err == nil && id.RoomID == roomID {
			return slug
		}
	}
	return ""
}

// Pick resolves which room a command acts on.
func Pick(root, room string) (string, error) {
	if room == "" {
		room = os.Getenv("COOP_ROOM")
	}
	rooms, err := Rooms(root)
	if err != nil {
		return "", err
	}
	if room != "" {
		for _, r := range rooms {
			if r == room {
				return r, nil
			}
		}
		return "", fmt.Errorf("not in a room %q here (rooms: %s)", room, list(rooms))
	}
	if a := Active(root); a != "" {
		return a, nil
	}
	switch len(rooms) {
	case 0:
		return "", errors.New("not in a room here: run `coop open` or `coop join` first")
	case 1:
		return rooms[0], nil
	}
	return "", fmt.Errorf("this folder is in several rooms (%s): choose one with `coop switch ROOM`, --room or COOP_ROOM", list(rooms))
}

func list(rooms []string) string {
	if len(rooms) == 0 {
		return "none"
	}
	return strings.Join(rooms, ", ")
}

// migrate moves identities from the one-room layout (.coop/<side>.json)
// into .coop/rooms/<slug>/ and makes that room active.
func migrate(root string) error {
	entries, err := os.ReadDir(filepath.Join(root, Dir))
	if err != nil {
		return nil
	}
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".json") {
			continue
		}
		old := filepath.Join(root, Dir, n)
		data, err := os.ReadFile(old)
		if err != nil {
			return err
		}
		var id Identity
		if json.Unmarshal(data, &id) != nil || id.Slug == "" || id.Side == "" {
			continue
		}
		if err := id.Save(root); err != nil {
			return err
		}
		if err := os.Remove(old); err != nil {
			return err
		}
		if _, err := os.Stat(activePath(root)); errors.Is(err, os.ErrNotExist) {
			os.WriteFile(activePath(root), []byte(id.Slug+"\n"), 0o600)
		}
	}
	return nil
}

// EnsureExcluded adds .coop/ to the repository's own exclude file
// (.git/info/exclude), which is not part of the working tree.
func EnsureExcluded(root string) error {
	out, err := exec.Command("git", "-C", root, "rev-parse", "--git-path", "info/exclude").Output()
	if err != nil {
		return EnsureIgnored(root)
	}
	p := strings.TrimSpace(string(out))
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, p)
	}
	return ensureLine(p)
}

// EnsureIgnored adds .coop/ to the project's .gitignore if it is missing.
func EnsureIgnored(root string) error {
	if ignored(root) {
		return nil
	}
	return ensureLine(filepath.Join(root, ".gitignore"))
}

// ignored reports whether git already ignores .coop/ here (from either file).
func ignored(root string) bool {
	return exec.Command("git", "-C", root, "check-ignore", "-q", Dir+"/").Run() == nil
}

func ensureLine(p string) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := os.ReadFile(p)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, line := range strings.Split(string(data), "\n") {
		switch strings.TrimSpace(line) {
		case ".coop", ".coop/", "/.coop", "/.coop/":
			return nil
		}
	}
	prefix := ""
	if len(data) > 0 && !strings.HasSuffix(string(data), "\n") {
		prefix = "\n"
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(prefix + ".coop/\n")
	return err
}
