package config

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type BackupConfig struct {
	Enabled     *bool  `toml:"enabled"`
	Dir         string `toml:"dir"`
	Keep        int    `toml:"keep"`
	GuardWrites string `toml:"guard_writes"`
}

func (b *BackupConfig) applyDefaults() {
	if b.Keep <= 0 {
		b.Keep = 20
	}
	if b.GuardWrites == "" {
		b.GuardWrites = "light"
	}
}

func (b *BackupConfig) Validate() error {
	switch b.GuardWrites {
	case "off", "light", "full":
		return nil
	default:
		return fmt.Errorf("backup.guard_writes debe ser off, light o full; valor: %q", b.GuardWrites)
	}
}

// IsEnabled es false si backup.enabled = false o si la sección se omite (opt-in).
func (b *BackupConfig) IsEnabled() bool {
	if b.Enabled == nil {
		return false
	}
	return *b.Enabled
}

func (b *BackupConfig) GuardOff() bool {
	return b.GuardWrites == "off"
}

func (b *BackupConfig) GuardFull() bool {
	return b.GuardWrites == "full"
}

// StoreID identifica de forma estable una instancia Odoo (URL + base de datos).
func StoreID(url, database string) string {
	sum := sha256.Sum256([]byte(strings.TrimRight(url, "/") + "\x00" + database))
	return hex.EncodeToString(sum[:8])
}

// ScopeKey deriva un nombre de carpeta a partir de los project IDs del scope.
func ScopeKey(projectIDs []int) string {
	if len(projectIDs) == 0 {
		return "all"
	}
	ids := append([]int(nil), projectIDs...)
	sort.Ints(ids)
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = "p" + strconv.Itoa(id)
	}
	return strings.Join(parts, "-")
}

// BackupRoot resuelve el directorio del repo git de snapshots.
func BackupRoot(configPath string, backup BackupConfig, odooURL, odooDB string, projectIDs []int) (string, error) {
	if backup.Dir != "" {
		dir := backup.Dir
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(filepath.Dir(configPath), dir)
		}
		return filepath.Clean(dir), nil
	}
	if v := os.Getenv("ODOO_MCP_BACKUP_DIR"); v != "" {
		return filepath.Clean(v), nil
	}
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home dir: %w", err)
		}
		base = filepath.Join(home, ".local", "share")
	}
	store := StoreID(odooURL, odooDB)
	scope := ScopeKey(projectIDs)
	return filepath.Clean(filepath.Join(base, "odoo-mcp", "snapshots", store, scope)), nil
}
