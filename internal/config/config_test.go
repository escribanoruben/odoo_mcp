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

func TestConfirmWritesDefaultRequired(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	content := `
[odoo]
url = "https://odoo.test"
database = "db"
username = "user@test"
api_key = "k"
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.ConfirmWrites != "required" {
		t.Fatalf("por defecto confirm_writes debe ser \"required\", got %q", cfg.Server.ConfirmWrites)
	}
	if cfg.AllowUnconfirmedWrites() {
		t.Fatal("AllowUnconfirmedWrites() debe ser false por defecto")
	}
}

func TestConfirmWritesOptional(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	content := `
[odoo]
url = "https://odoo.test"
database = "db"
username = "user@test"
api_key = "k"

[server]
confirm_writes = "optional"
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.AllowUnconfirmedWrites() {
		t.Fatal("AllowUnconfirmedWrites() debe ser true con confirm_writes = \"optional\"")
	}
}

func TestConfirmWritesEnvOverride(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	content := `
[odoo]
url = "https://odoo.test"
database = "db"
username = "user@test"
api_key = "k"
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("ODOO_MCP_CONFIRM_WRITES", "optional")
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.AllowUnconfirmedWrites() {
		t.Fatal("ODOO_MCP_CONFIRM_WRITES=optional debe activar AllowUnconfirmedWrites()")
	}
}

func TestConfirmWritesValorInvalido(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	content := `
[odoo]
url = "https://odoo.test"
database = "db"
username = "user@test"
api_key = "k"

[server]
confirm_writes = "never"
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(path); err == nil {
		t.Fatal("esperaba error con confirm_writes inválido")
	}
}

func TestEnvOnlySinFichero(t *testing.T) {
	// Arranque sin config.toml pero con todo por entorno (enlaces de
	// instalación / --env-file): debe funcionar.
	t.Setenv("ODOO_URL", "https://odoo.test")
	t.Setenv("ODOO_DATABASE", "db")
	t.Setenv("ODOO_USERNAME", "u@test")
	t.Setenv("ODOO_API_KEY", "k")

	cfg, err := Load(filepath.Join(t.TempDir(), "no-existe.toml"))
	if err != nil {
		t.Fatalf("Load con env-only: %v", err)
	}
	if cfg.Secret() != "k" || cfg.Odoo.URL != "https://odoo.test" {
		t.Fatalf("config incompleta: %+v", cfg.Odoo)
	}
}
