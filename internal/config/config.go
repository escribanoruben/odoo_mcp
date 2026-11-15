package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	Odoo OdooConfig `toml:"odoo"`
}

// OdooConfig se carga desde config.toml (ver config.example.toml).
// Para autenticación JSON-RPC hace falta username + (api_key o password).
// En Odoo, la API key se envía como “contraseña” en authenticate; no hace falta la contraseña de la cuenta.
type OdooConfig struct {
	URL      string `toml:"url"`
	Database string `toml:"database"`
	Username string `toml:"username"`
	APIKey   string `toml:"api_key"`
	Password string `toml:"password"`
}

// Load lee el TOML de path y aplica las variables de entorno encima.
// Si el fichero no existe, sigue solo con variables de entorno (vía Docker,
// ver docs/INSTALL-MCP.md); si además están incompletas, validate() señala
// lo que falta y el error incluye la ruta buscada.
func Load(path string) (*Config, error) {
	var cfg Config
	missing := false

	if data, err := os.ReadFile(path); err == nil {
		if err := toml.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("parse config %q: %w", path, err)
		}
	} else if errors.Is(err, fs.ErrNotExist) {
		missing = true
	} else {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}

	cfg.applyEnv()
	if err := cfg.validate(); err != nil {
		if missing {
			return nil, fmt.Errorf("config file %q not found: %w", path, err)
		}
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) applyEnv() {
	if v := os.Getenv("ODOO_URL"); v != "" {
		c.Odoo.URL = v
	}
	if v := os.Getenv("ODOO_DATABASE"); v != "" {
		c.Odoo.Database = v
	}
	if v := os.Getenv("ODOO_USERNAME"); v != "" {
		c.Odoo.Username = v
	}
	if v := os.Getenv("ODOO_API_KEY"); v != "" {
		c.Odoo.APIKey = v
	}
	if v := os.Getenv("ODOO_PASSWORD"); v != "" {
		c.Odoo.Password = v
	}
}

func (c *Config) validate() error {
	if c.Odoo.URL == "" {
		return fmt.Errorf("odoo.url is required (or ODOO_URL)")
	}
	if c.Odoo.Database == "" {
		return fmt.Errorf("odoo.database is required (or ODOO_DATABASE)")
	}
	if c.Odoo.Username == "" {
		return fmt.Errorf("odoo.username is required (or ODOO_USERNAME)")
	}
	if c.Odoo.Secret() == "" {
		return fmt.Errorf("credencial requerida: odoo.api_key (recomendado), odoo.password, o variables ODOO_API_KEY / ODOO_PASSWORD")
	}
	return nil
}

// Secret devuelve la credencial usada en JSON-RPC authenticate (API key tiene prioridad).
func (c *Config) Secret() string {
	return c.Odoo.Secret()
}

func (o OdooConfig) Secret() string {
	if o.APIKey != "" {
		return o.APIKey
	}
	return o.Password
}
