package config

import (
	"os"
	"path/filepath"
)

// DefaultConfigPath devuelve la ruta recomendada del TOML (~/.config/odoo-mcp/config.toml).
func DefaultConfigPath() string {
	if p := os.Getenv("ODOO_MCP_CONFIG"); p != "" {
		return p
	}
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "config.toml"
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "odoo-mcp", "config.toml")
}

// DefaultConfigDir devuelve el directorio de configuración (para snippets que
// montan el config global en el contenedor).
func DefaultConfigDir() string {
	return filepath.Dir(DefaultConfigPath())
}
