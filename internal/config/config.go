package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"odoo_mcp/internal/scope"
)

type Config struct {
	Odoo   OdooConfig   `toml:"odoo"`
	Server ServerConfig `toml:"server"`
	Backup BackupConfig `toml:"backup"`

	envErr error
}

// ServerConfig configura el comportamiento del servidor MCP.
type ServerConfig struct {
	// ConfirmWrites controla la confirmación (MCP elicitation) en escrituras:
	//   - "required" (por defecto): aborta si el cliente no soporta elicitation.
	//   - "optional": sin soporte en el cliente, ejecuta sin confirmar; si lo
	//     soporta, sigue pidiendo confirmación.
	ConfirmWrites string `toml:"confirm_writes"`
	// ProjectIDs enlaza el MCP a uno o varios proyectos (vacío = sin límite).
	// En workspace suele venir de ODOO_PROJECT_IDS en mcp.json.
	ProjectIDs []int `toml:"project_ids"`
	// ProjectID: atajo TOML para un solo proyecto (se fusiona en project_ids).
	ProjectID int `toml:"project_id"`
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
		dec := toml.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&cfg); err != nil {
			return nil, fmt.Errorf("parse config %q: %w", path, err)
		}
	} else if errors.Is(err, fs.ErrNotExist) {
		missing = true
	} else {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}

	cfg.applyEnv()
	if cfg.envErr != nil {
		return nil, cfg.envErr
	}
	cfg.normalize()
	cfg.Backup.applyDefaults()
	if err := cfg.validate(); err != nil {
		if missing {
			return nil, fmt.Errorf("config file %q not found: %w", path, err)
		}
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) normalize() {
	if c.Server.ConfirmWrites == "" {
		c.Server.ConfirmWrites = "required"
	}
	if len(c.Server.ProjectIDs) == 0 && c.Server.ProjectID > 0 {
		c.Server.ProjectIDs = []int{c.Server.ProjectID}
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
	// Una variable vacía no debe borrar el scope definido en el TOML.
	if v := os.Getenv("ODOO_PROJECT_IDS"); v != "" {
		sc, err := scope.Parse(v)
		if err != nil {
			c.envErr = fmt.Errorf("ODOO_PROJECT_IDS: %w", err)
			return
		}
		c.Server.ProjectIDs = sc.IDs()
		c.Server.ProjectID = 0
	}
	if v := os.Getenv("ODOO_MCP_BACKUP_DIR"); v != "" {
		c.Backup.Dir = v
	}
	if v := strings.TrimSpace(os.Getenv("ODOO_MCP_BACKUP_ENABLED")); v != "" {
		enabled, err := strconv.ParseBool(v)
		if err != nil {
			c.envErr = fmt.Errorf("ODOO_MCP_BACKUP_ENABLED: valor booleano inválido %q", v)
			return
		}
		c.Backup.Enabled = &enabled
	}
	if v := strings.TrimSpace(os.Getenv("ODOO_MCP_BACKUP_KEEP")); v != "" {
		keep, err := strconv.Atoi(v)
		if err != nil || keep <= 0 {
			c.envErr = fmt.Errorf("ODOO_MCP_BACKUP_KEEP: debe ser un entero > 0; valor: %q", v)
			return
		}
		c.Backup.Keep = keep
	}
	if v := strings.TrimSpace(os.Getenv("ODOO_MCP_BACKUP_GUARD_WRITES")); v != "" {
		c.Backup.GuardWrites = v
	}
}

func (c *Config) validate() error {
	if err := c.Backup.Validate(); err != nil {
		return err
	}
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
	if c.Server.ProjectID < 0 {
		return fmt.Errorf("server.project_id debe ser >= 0")
	}
	for _, id := range c.Server.ProjectIDs {
		if id <= 0 {
			return fmt.Errorf("server.project_ids contiene id inválido: %d", id)
		}
	}
	return nil
}

// ProjectScope devuelve el alcance de proyectos efectivo.
func (c *Config) ProjectScope() (scope.Scope, error) {
	return scope.New(c.Server.ProjectIDs)
}

// AllowUnconfirmedWrites es true cuando confirm_writes = "optional".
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
