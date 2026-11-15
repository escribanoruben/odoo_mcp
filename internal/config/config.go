package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	Odoo   OdooConfig   `toml:"odoo"`
	Server ServerConfig `toml:"server"`
}

// ServerConfig configura el comportamiento del servidor MCP.
type ServerConfig struct {
	// ConfirmWrites controla la exigencia de confirmación (MCP elicitation) en
	// las operaciones de escritura:
	//   - "required" (por defecto): aborta con error si el cliente no soporta
	//     elicitation.
	//   - "optional": si el cliente no soporta elicitation, ejecuta la escritura
	//     sin confirmar; si lo soporta, la confirmación se sigue pidiendo.
	ConfirmWrites string `toml:"confirm_writes"`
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
	cfg.normalize()
	if err := cfg.validate(); err != nil {
		if missing {
			return nil, fmt.Errorf("config file %q not found: %w", path, err)
		}
		return nil, err
	}
	return &cfg, nil
}

// normalize aplica valores por defecto a la configuración.
func (c *Config) normalize() {
	if c.Server.ConfirmWrites == "" {
		c.Server.ConfirmWrites = "required"
	}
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
	if v := os.Getenv("ODOO_MCP_CONFIRM_WRITES"); v != "" {
		c.Server.ConfirmWrites = v
	}
}

func (c *Config) validate() error {
	switch c.Server.ConfirmWrites {
	case "required", "optional":
		// ok
	default:
		return fmt.Errorf("server.confirm_writes debe ser \"required\" u \"optional\" (o ODOO_MCP_CONFIRM_WRITES); valor: %q", c.Server.ConfirmWrites)
	}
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

// AllowUnconfirmedWrites informa si las escrituras pueden ejecutarse sin
// confirmación del usuario cuando el cliente no soporta elicitation
// (server.confirm_writes = "optional"). Por defecto es false (obligatorio).
func (c *Config) AllowUnconfirmedWrites() bool {
	return c.Server.ConfirmWrites == "optional"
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
