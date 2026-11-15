package config

import (
	"fmt"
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
	// UnboundWrites controla qué puede hacer un workspace sin binding:
	//   - "readonly" (por defecto): create_task/update_task abortan con error.
	//   - "full": comportamiento previo (escrituras permitidas en cualquier
	//     proyecto accesible).
	UnboundWrites string `toml:"unbound_writes"`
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

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		// Sin fichero puede funcionar si todo viene por entorno (por ejemplo,
		// el servidor arrancado desde un enlace de instalación o --env-file).
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("read config %q: %w", path, err)
		}
		data = nil
	}

	var cfg Config
	if data != nil {
		if err := toml.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("parse config %q: %w", path, err)
		}
	}

	cfg.applyEnv()
	cfg.normalize()
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// normalize aplica valores por defecto a la configuración.
func (c *Config) normalize() {
	if c.Server.ConfirmWrites == "" {
		c.Server.ConfirmWrites = "required"
	}
	if c.Server.UnboundWrites == "" {
		c.Server.UnboundWrites = "readonly"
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
	if v := os.Getenv("ODOO_MCP_UNBOUND_WRITES"); v != "" {
		c.Server.UnboundWrites = v
	}
}

func (c *Config) validate() error {
	switch c.Server.ConfirmWrites {
	case "required", "optional":
		// ok
	default:
		return fmt.Errorf("server.confirm_writes debe ser \"required\" u \"optional\" (o ODOO_MCP_CONFIRM_WRITES); valor: %q", c.Server.ConfirmWrites)
	}
	switch c.Server.UnboundWrites {
	case "readonly", "full":
		// ok
	default:
		return fmt.Errorf("server.unbound_writes debe ser \"readonly\" o \"full\" (o ODOO_MCP_UNBOUND_WRITES); valor: %q", c.Server.UnboundWrites)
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

// AllowUnboundWrites informa si los workspaces sin binding pueden escribir
// (server.unbound_writes = "full"). Por defecto es false (solo lectura).
func (c *Config) AllowUnboundWrites() bool {
	return c.Server.UnboundWrites == "full"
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
