package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupAll(t *testing.T) {
	dir := t.TempDir()
	write := func(p, s string) {
		os.MkdirAll(filepath.Join(dir, filepath.Dir(p)), 0o755)
		os.WriteFile(filepath.Join(dir, p), []byte(s), 0o644)
	}
	read := func(p string) string {
		b, err := os.ReadFile(filepath.Join(dir, p))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	// Existing configs of the user must survive.
	write(".mcp.json", `{"mcpServers":{"other":{"command":"x"}}}`)
	write(".codex/config.toml", "model = \"o\"\n\n[mcp_servers.coop]\ncommand = \"old\"\n\n[mcp_servers.other]\ncommand = \"y\"\n")

	tm := &term{t: t, dir: dir}
	tm.run(1, "setup")
	tm.run(1, "setup", "vim")
	out := tm.run(0, "setup", "all")
	mustContain(t, out, "created  .agents/skills/coop/SKILL.md")
	mustContain(t, out, "updated  .mcp.json")
	mustContain(t, out, "trusted")

	var mcp struct {
		MCPServers map[string]map[string]any `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(read(".mcp.json")), &mcp); err != nil {
		t.Fatal(err)
	}
	if mcp.MCPServers["other"] == nil || mcp.MCPServers["coop"]["command"] != "coop" {
		t.Fatalf(".mcp.json: %+v", mcp)
	}

	toml := read(".codex/config.toml")
	mustContain(t, toml, `model = "o"`)
	mustContain(t, toml, "[mcp_servers.other]")
	mustContain(t, toml, "tool_timeout_sec = 660")
	if strings.Contains(toml, `"old"`) || strings.Count(toml, "[mcp_servers.coop]") != 1 {
		t.Fatalf("codex section not replaced:\n%s", toml)
	}

	mustContain(t, read(".cursor/mcp.json"), "${workspaceFolder}")
	mustContain(t, read(".cursor/rules/coop.mdc"), "alwaysApply: false")
	mustContain(t, read(".gemini/settings.json"), `"timeout": 660000`)
	mustContain(t, read("opencode.json"), `"$schema"`)
	mustContain(t, read(".claude/skills/coop/SKILL.md"), "name: coop")
	for _, cmd := range []string{"coop-open", "coop-join", "coop-status", "coop-approve", "coop-resume", "coop-say", "coop-close", "coop-stop", "coop-rooms", "coop-switch", "coop-leave", "coop-save"} {
		mustContain(t, read(".agents/skills/"+cmd+"/SKILL.md"), "name: "+cmd)
		mustContain(t, read(".claude/skills/"+cmd+"/SKILL.md"), "disable-model-invocation: true")
	}

	mustContain(t, read(".kimi-code/mcp.json"), `"toolTimeoutMs": 330000`)
	mustContain(t, read(".agents/mcp.json"), `"55s"`)
	join := read(".opencode/commands/coop-join.md")
	mustContain(t, join, "description: Join a coop room")
	mustContain(t, join, "$ARGUMENTS")
	mustContain(t, read(".agents/commands/coop-join.md"), "argument-hint:")
	if strings.Contains(join, "disable-model-invocation") {
		t.Fatal("command files must not carry skill-only fields")
	}

	// Presets from issue #8.
	mustContain(t, read(".roo/mcp.json"), `"50s"`)
	mustContain(t, read(".roo/commands/coop-join.md"), "argument-hint:")
	mustContain(t, read(".roo/rules/coop.md"), ".agents/skills/coop/SKILL.md")
	mustContain(t, read(".kilo/kilo.json"), `"type": "local"`)
	mustContain(t, read(".kilocode/mcp.json"), `"mcpServers"`)
	mustContain(t, read(".kilo/commands/coop-open.md"), "$ARGUMENTS")
	mustContain(t, read(".clinerules/workflows/coop-join.md"), "description:")
	mustContain(t, read(".crush.json"), `"timeout": 120`)
	mustContain(t, read(".crush.json"), `"$schema": "https://charm.land/crush.json"`)
	mustContain(t, read(".qwen/settings.json"), `"timeout": 660000`)
	mustContain(t, read(".qwen/skills/coop/SKILL.md"), "name: coop")
	mustContain(t, read(".trae/mcp.json"), `"mcpServers"`)
	// A project rules file the user already has is never overwritten.
	write(".trae/rules/project_rules.md", "my rules\n")
	mustContain(t, tm.run(0, "setup", "trae"), "kept")
	if read(".trae/rules/project_rules.md") != "my rules\n" {
		t.Fatal("project rules overwritten")
	}

	patch := read(".coop/dsh-plugin/cordis.patch.yml")
	mustContain(t, patch, "@deepseek-ai/dsh-mcp-client")
	mustContain(t, patch, "toolCallTimeoutMs: 180000")
	mustContain(t, patch, `'--max-wait', '120s'`)
	mustContain(t, patch, filepath.ToSlash(dir))
	name := dshName(dir)
	if len(name) > 32 || !strings.HasPrefix(name, "coop-") {
		t.Fatalf("dsh name %q", name)
	}
	mustContain(t, patch, "serverName: "+name)
	mustContain(t, read(".coop/dsh-plugin/package.json"), `"name": "@local/dsh-`+name+`"`)
	mustContain(t, read(".gitignore"), ".coop/")

	mustContain(t, tm.run(0, "setup", "claude", "--channel"), "updated  .mcp.json")
	mustContain(t, read(".mcp.json"), `"--channel"`)
	tm.run(0, "setup", "claude") // back to polling, so that "again" below is a no-op

	// Running again changes nothing.
	again := tm.run(0, "setup", "all")
	if strings.Contains(again, "created") || strings.Contains(again, "updated") {
		t.Fatalf("setup is not idempotent:\n%s", again)
	}

	// A file we cannot parse is left alone, with a snippet to add by hand.
	write(".gemini/settings.json", "{ // comment\n}")
	mustContain(t, tm.run(1, "setup", "gemini"), `"mcpServers"`)
}

func TestDSHNameDiffersPerProject(t *testing.T) {
	a, b := dshName("/home/u/app"), dshName("/work/app")
	if a == b || !strings.HasPrefix(a, "coop-app-") {
		t.Fatalf("%q %q", a, b)
	}
	if n := dshName("/x/" + strings.Repeat("Очень длинное имя ", 5)); len(n) > 32 {
		t.Fatalf("too long: %q", n)
	}
}

func TestSplitFrontMatterCRLF(t *testing.T) {
	fm, body := splitFrontMatter("---\r\nname: coop-join\r\ndescription: Join.\r\ndisable-model-invocation: true\r\n---\r\n\r\nBody $ARGUMENTS\r\n")
	if fm["description"] != "Join." || strings.Contains(body, "disable-model-invocation") || !strings.Contains(body, "Body $ARGUMENTS") {
		t.Fatalf("fm=%v body=%q", fm, body)
	}
}
