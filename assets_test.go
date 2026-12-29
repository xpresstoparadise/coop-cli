package coopcli

import (
	"strings"
	"testing"
)

// Strict YAML parsers (DeepSeek Harness) drop a skill whose plain scalar
// holds ": ", which lenient ones (Claude Code) accept.
func TestSkillFrontmatterIsStrictYAML(t *testing.T) {
	for name, body := range Skills() {
		parts := strings.SplitN(body, "---\n", 3)
		if len(parts) != 3 || parts[0] != "" {
			t.Errorf("%s: no frontmatter", name)
			continue
		}
		for _, line := range strings.Split(strings.TrimSpace(parts[1]), "\n") {
			key, value, ok := strings.Cut(line, ": ")
			if !ok || key == "" {
				t.Errorf("%s: frontmatter line %q", name, line)
				continue
			}
			plain := !strings.HasPrefix(value, `"`) && !strings.HasPrefix(value, "'")
			if plain && (strings.Contains(value, ": ") || strings.HasSuffix(value, ":") || strings.Contains(value, " #")) {
				t.Errorf("%s: quote the %s value, strict YAML rejects %q", name, key, value)
			}
		}
		if parts[1] == "" || !strings.Contains(parts[1], "name: "+name+"\n") {
			t.Errorf("%s: name does not match its folder", name)
		}
	}
}
