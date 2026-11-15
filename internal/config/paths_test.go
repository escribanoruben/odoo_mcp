package config

import (
	"path/filepath"
	"testing"
)

func TestDefaultConfigPath(t *testing.T) {
	xdg := filepath.Join(t.TempDir(), "xdg")
	t.Setenv("ODOO_MCP_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", xdg)
	got := DefaultConfigPath()
	want := filepath.Join(xdg, "odoo-mcp", "config.toml")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}

	t.Setenv("ODOO_MCP_CONFIG", "/custom/config.toml")
	if DefaultConfigPath() != "/custom/config.toml" {
		t.Fatal("ODOO_MCP_CONFIG should override")
	}
}

func TestDefaultConfigPathHome(t *testing.T) {
	t.Setenv("ODOO_MCP_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	got := DefaultConfigPath()
	want := filepath.Join(home, ".config", "odoo-mcp", "config.toml")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
