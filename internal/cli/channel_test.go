package cli

import (
	"strings"
	"testing"
)

func TestChannelPush(t *testing.T) {
	dir := t.TempDir()
	tm := &term{t: t, dir: dir}
	tm.run(0, "open", "--topic", "Orders")
	tm.run(0, "join")
	t.Setenv("COOP_CHANNEL", "1")

	b := startMCP(t, dir, "B")
	b.send("initialize", map[string]any{"protocolVersion": "2026-07-28", "capabilities": map[string]any{}})
	init := string(b.recv().Result)
	// Claude Code drops channel events on 2026-07-28: answer an older revision.
	if !strings.Contains(init, `"protocolVersion":"2025-11-25"`) || !strings.Contains(init, `"claude/channel":{}`) {
		t.Fatalf("initialize: %s", init)
	}
	b.notify("notifications/initialized", nil)
	b.send("ping", nil) // handled after initialized: pushing has started
	b.recv()

	tm.run(0, "say", "--agent", "--side", "A", "--kind", "propose", "REST, 100 per page")
	ev := b.recvRaw()
	if ev["method"] != "notifications/claude/channel" {
		t.Fatalf("event: %v", ev)
	}
	params := ev["params"].(map[string]any)
	content, meta := params["content"].(string), params["meta"].(map[string]any)
	if !strings.Contains(content, "REST, 100 per page") || !strings.Contains(content, "next: your turn") {
		t.Fatalf("content: %s", content)
	}
	if meta["room"] != "orders" || meta["seq"] != "1" || meta["kind"] != "propose" {
		t.Fatalf("meta: %v", meta)
	}
}
