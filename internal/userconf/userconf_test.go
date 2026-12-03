package userconf

import (
	"path/filepath"
	"testing"
)

func TestEnvOverrides(t *testing.T) {
	t.Setenv("COOP_CONFIG", filepath.Join(t.TempDir(), "config.json"))
	if _, err := Save(Config{Server: "https://file.example", HostKey: "coopk_file"}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("COOP_SERVER", "https://env.example")
	t.Setenv("COOP_HOST_KEY", "${user_config.host_key}") // left empty in an MCP bundle
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Server != "https://env.example" || c.HostKey != "coopk_file" {
		t.Fatalf("got %+v", c)
	}
}
