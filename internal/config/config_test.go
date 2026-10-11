package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_APIKeyInTOML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	content := `
[odoo]
url = "https://odoo.test"
database = "db"
username = "user@test"
api_key = "secret-key"
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Secret() != "secret-key" {
		t.Fatalf("Secret() = %q", cfg.Secret())
	}
}

func TestLoad_PasswordFallback(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	content := `
[odoo]
url = "https://odoo.test"
database = "db"
username = "user@test"
password = "legacy-pass"
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Secret() != "legacy-pass" {
		t.Fatalf("Secret() = %q", cfg.Secret())
	}
}
