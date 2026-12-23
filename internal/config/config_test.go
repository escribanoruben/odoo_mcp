package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func clearOdooEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"ODOO_URL", "ODOO_DATABASE", "ODOO_USERNAME", "ODOO_API_KEY", "ODOO_PASSWORD", "ODOO_MCP_CONFIRM_WRITES", "ODOO_PROJECT_IDS", "ODOO_MCP_BACKUP_ENABLED", "ODOO_MCP_BACKUP_DIR", "ODOO_MCP_BACKUP_KEEP", "ODOO_MCP_BACKUP_GUARD_WRITES"} {
		t.Setenv(k, "")
	}
}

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

func TestLoad_EnvOnlyWithoutFile(t *testing.T) {
	clearOdooEnv(t)
	path := filepath.Join(t.TempDir(), "config.toml")

	t.Setenv("ODOO_URL", "https://odoo.test")
	t.Setenv("ODOO_DATABASE", "db")
	t.Setenv("ODOO_USERNAME", "user@test")
	t.Setenv("ODOO_API_KEY", "env-key")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load con solo variables de entorno: %v", err)
	}
	if cfg.Odoo.URL != "https://odoo.test" || cfg.Odoo.Database != "db" || cfg.Odoo.Username != "user@test" {
		t.Fatalf("campos de env: %+v", cfg.Odoo)
	}
	if cfg.Secret() != "env-key" {
		t.Fatalf("Secret() = %q", cfg.Secret())
	}
}

func TestLoad_MissingFileWithoutEnv(t *testing.T) {
	clearOdooEnv(t)
	path := filepath.Join(t.TempDir(), "config.toml")

	_, err := Load(path)
	if err == nil {
		t.Fatal("sin fichero ni variables, Load debería fallar")
	}
	if want := "config file \"" + path + "\" not found"; !strings.Contains(err.Error(), want) {
		t.Fatalf("el error debería mencionar la ruta buscada %q: %v", path, err)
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
	if cfg.AllowUnconfirmedWrites() {
		t.Fatal("por defecto ConfirmWrites debe ser required")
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
	clearOdooEnv(t)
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

func TestLoad_ProjectIDFromEnv(t *testing.T) {
	clearOdooEnv(t)
	path := filepath.Join(t.TempDir(), "config.toml")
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
	t.Setenv("ODOO_PROJECT_IDS", "42")

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Server.ProjectIDs) != 1 || cfg.Server.ProjectIDs[0] != 42 {
		t.Fatalf("ProjectIDs = %v", cfg.Server.ProjectIDs)
	}
	sc, err := cfg.ProjectScope()
	if err != nil || !sc.Bound() || len(sc.IDs()) != 1 || sc.IDs()[0] != 42 {
		t.Fatalf("scope: %+v %v", sc.IDs(), err)
	}
}

func TestLoad_ProjectIDsFromEnv(t *testing.T) {
	clearOdooEnv(t)
	path := filepath.Join(t.TempDir(), "config.toml")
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
	t.Setenv("ODOO_PROJECT_IDS", "42, 57")

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Server.ProjectIDs) != 2 {
		t.Fatalf("ProjectIDs = %v", cfg.Server.ProjectIDs)
	}
	sc, _ := cfg.ProjectScope()
	if !sc.Allows(57) || sc.Allows(99) {
		t.Fatal("Allows")
	}
}

func TestLoad_EmptyProjectIDsEnvPreservesTOML(t *testing.T) {
	clearOdooEnv(t)
	path := filepath.Join(t.TempDir(), "config.toml")
	content := `
[odoo]
url = "https://odoo.test"
database = "db"
username = "user@test"
api_key = "k"

[server]
project_ids = [42]
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ODOO_PROJECT_IDS", "")

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Server.ProjectIDs) != 1 || cfg.Server.ProjectIDs[0] != 42 {
		t.Fatalf("ProjectIDs = %v, se esperaba [42]", cfg.Server.ProjectIDs)
	}
}

func TestLoad_UnknownTOMLKeyFails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	content := `
[odoo]
url = "https://odoo.test"
database = "db"
username = "user@test"
api_key = "k"

[server]
confirm_write = "optional"
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("esperaba error por clave TOML desconocida")
	}
}

func TestLoad_BackupEnvOverrides(t *testing.T) {
	clearOdooEnv(t)
	path := filepath.Join(t.TempDir(), "config.toml")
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
	t.Setenv("ODOO_MCP_BACKUP_ENABLED", "true")
	t.Setenv("ODOO_MCP_BACKUP_DIR", "/tmp/odoo-backup-test")
	t.Setenv("ODOO_MCP_BACKUP_KEEP", "7")
	t.Setenv("ODOO_MCP_BACKUP_GUARD_WRITES", "full")

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Backup.IsEnabled() {
		t.Fatal("backup debería estar activado")
	}
	if cfg.Backup.Dir != "/tmp/odoo-backup-test" {
		t.Fatalf("Dir = %q", cfg.Backup.Dir)
	}
	if cfg.Backup.Keep != 7 {
		t.Fatalf("Keep = %d", cfg.Backup.Keep)
	}
	if cfg.Backup.GuardWrites != "full" {
		t.Fatalf("GuardWrites = %q", cfg.Backup.GuardWrites)
	}
}

func TestLoad_InvalidBackupEnv(t *testing.T) {
	cases := []struct {
		name  string
		key   string
		value string
	}{
		{"bool inválido", "ODOO_MCP_BACKUP_ENABLED", "quizas"},
		{"keep no entero", "ODOO_MCP_BACKUP_KEEP", "muchos"},
		{"keep cero", "ODOO_MCP_BACKUP_KEEP", "0"},
		{"guard inválido", "ODOO_MCP_BACKUP_GUARD_WRITES", "maybe"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearOdooEnv(t)
			path := filepath.Join(t.TempDir(), "config.toml")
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
			t.Setenv(tc.key, tc.value)
			if _, err := Load(path); err == nil {
				t.Fatalf("esperaba error con %s=%q", tc.key, tc.value)
			}
		})
	}
}
