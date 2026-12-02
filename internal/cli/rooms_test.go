package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSeveralRooms(t *testing.T) {
	dir := t.TempDir()
	tm := &term{t: t, dir: dir}
	tm.run(0, "open", "--topic", "Orders")
	tm.run(0, "open", "--topic", "Refunds") // a second room; it becomes active
	tm.run(1, "open", "--topic", "Orders")  // the same room twice is refused

	rooms := tm.run(0, "rooms")
	mustContain(t, rooms, "* refunds")
	mustContain(t, rooms, "  orders")
	mustContain(t, tm.run(0, "status"), `room refunds ("Refunds")`)
	mustContain(t, tm.run(0, "status", "--room", "orders"), `room orders ("Orders")`)

	tm.run(0, "switch", "orders")
	mustContain(t, tm.run(0, "status"), `room orders ("Orders")`)
	tm.run(1, "switch", "nope")

	// Both sides of one room in one folder, as in a local test.
	tm.run(0, "join", "orders")
	mustContain(t, tm.run(1, "status"), "choose one with --side")
	mustContain(t, tm.run(0, "status", "--side", "B"), "you: side B")

	tm.run(0, "leave", "orders")
	if _, err := os.Stat(filepath.Join(dir, ".coop", "rooms", "orders")); !os.IsNotExist(err) {
		t.Fatal("leave kept the room's identities")
	}
	// The only room left is used without switching.
	mustContain(t, tm.run(0, "status"), `room refunds ("Refunds")`)
	if _, err := os.Stat(filepath.Join(dir, "coop", "orders")); err != nil {
		t.Fatal("leave must not delete the git room itself")
	}
}

func TestMigrateOneRoomLayout(t *testing.T) {
	dir := t.TempDir()
	tm := &term{t: t, dir: dir}
	tm.run(0, "open", "--topic", "Orders")
	// Recreate the old layout: .coop/A.json and no rooms/ or active.
	data, err := os.ReadFile(filepath.Join(dir, ".coop", "rooms", "orders", "A.json"))
	if err != nil {
		t.Fatal(err)
	}
	os.RemoveAll(filepath.Join(dir, ".coop", "rooms"))
	os.Remove(filepath.Join(dir, ".coop", "active"))
	os.WriteFile(filepath.Join(dir, ".coop", "A.json"), data, 0o600)

	mustContain(t, tm.run(0, "status"), `room orders ("Orders")`)
	if _, err := os.Stat(filepath.Join(dir, ".coop", "A.json")); !os.IsNotExist(err) {
		t.Fatal("old identity not moved")
	}
	if a, _ := os.ReadFile(filepath.Join(dir, ".coop", "active")); strings.TrimSpace(string(a)) != "orders" {
		t.Fatalf("active = %q", a)
	}
}
