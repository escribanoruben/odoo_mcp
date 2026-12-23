package config

import (
	"path/filepath"
	"testing"
)

func TestStoreIDStable(t *testing.T) {
	a := StoreID("https://odoo.test", "db1")
	b := StoreID("https://odoo.test", "db1")
	if a != b || len(a) != 16 {
		t.Fatalf("StoreID = %q", a)
	}
	if StoreID("https://odoo.test/", "db1") != a {
		t.Fatal("URL trailing slash should not change store id")
	}
}

func TestScopeKey(t *testing.T) {
	if ScopeKey(nil) != "all" {
		t.Fatal("empty scope")
	}
	if ScopeKey([]int{4, 2}) != "p2-p4" {
		t.Fatalf("got %q", ScopeKey([]int{4, 2}))
	}
}

func TestBackupRootDefault(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.toml")
	root, err := BackupRoot(cfgPath, BackupConfig{}, "https://x", "db", []int{2})
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(root) {
		t.Fatalf("expected abs path: %q", root)
	}
	if filepath.Base(root) != "p2" {
		t.Fatalf("scope key in path: %q", root)
	}
}

func TestBackupGuardWritesValidation(t *testing.T) {
	b := BackupConfig{GuardWrites: "maybe"}
	if err := b.Validate(); err == nil {
		t.Fatal("expected error")
	}
}

func TestBackupEnabledOptIn(t *testing.T) {
	b := BackupConfig{}
	if b.IsEnabled() {
		t.Fatal("backup should be disabled by default")
	}
	enabled := true
	b.Enabled = &enabled
	if !b.IsEnabled() {
		t.Fatal("expected enabled")
	}
}
