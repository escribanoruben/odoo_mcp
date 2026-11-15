// Package setup implementa el asistente interactivo de configuración (-setup):
// pide las credenciales de Odoo paso a paso, valida el login real y escribe el
// fichero de configuración. Es un canal aparte del protocolo MCP a propósito:
// la especificación prohíbe pedir secretos por form-mode elicitation.
package setup

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/term"

	"odoo_mcp/internal/odoo"
)

// DefaultImage es la imagen GHCR publicada con cada release.
const DefaultImage = "ghcr.io/escribanoruben/odoo_mcp:latest"

// Config son los datos que pide el wizard.
type Config struct {
	URL      string
	Database string
	Username string
	Secret   string // api_key o contraseña
}

// Options configura el wizard.
type Options struct {
	// ConfigPath dónde escribir config.toml (flag -config del binario).
	ConfigPath string
	// HostConfigDir ruta del directorio de config en el HOST (para generar
	// snippets con rutas correctas cuando el wizard corre dentro de Docker).
	// Si se omite se deduce de ConfigPath.
	HostConfigDir string
	// Image para los snippets (env ODOO_MCP_IMAGE la sobrescribe).
	Image string
}

// Run ejecuta el wizard. Los valores ya introducidos en un config existente se
// ofrecen como valores por defecto.
func Run(ctx context.Context, in *bufio.Reader, opts Options) error {
	image := opts.Image
	if image == "" {
		image = os.Getenv("ODOO_MCP_IMAGE")
		if image == "" {
			image = DefaultImage
		}
	}

	existing := loadExisting(opts.ConfigPath)
	fmt.Println("== Asistente de configuración de odoo-mcp ==")
	fmt.Println("(deja vacío y pulsa Intro para aceptar el valor entre corchetes)")
	fmt.Println()

	cfg, err := askAll(ctx, in, existing)
	if err != nil {
		return err
	}

	if err := writeConfig(opts.ConfigPath, cfg); err != nil {
		return err
	}
	fmt.Printf("\n✔ Configuración escrita en %s (chmod 600)\n", opts.ConfigPath)

	// Binding de proyecto(s) del workspace donde se ejecuta el agente.
	if err := askProjectBinding(ctx, in, cfg, opts); err != nil {
		return err
	}

	hostDir := opts.HostConfigDir
	if hostDir == "" {
		hostDir = filepath.Dir(opts.ConfigPath)
	}
	fmt.Println()
	printNextSteps(os.Stdout, hostDir, image)
	return nil
}

// askProjectBinding pregunta qué proyecto(s) de Odoo usar en este workspace y
// muestra el bloque para el mcp.json del repo. Sin selección = solo lectura.
func askProjectBinding(ctx context.Context, in *bufio.Reader, cfg Config, opts Options) error {
	client := odoo.NewClient(cfg.URL, cfg.Database, cfg.Username, cfg.Secret)
	projects, err := client.ListProjects(ctx, 200)
	if err != nil {
		fmt.Printf("\n⚠ No pude listar proyectos (%v): enlaza después con \"odoo-mcp -bind <project_id>\".\n", err)
		return nil
	}
	fmt.Println("\n== Proyecto(s) de Odoo de este workspace ==")
	fmt.Println("El agente solo podrá leer/escribir tareas de los proyectos elegidos.")
	fmt.Println("(Intro sin escribir = sin binding: solo lectura; se puede enlazar después")
	fmt.Println(" con \"odoo-mcp -bind <id>\")")
	fmt.Println()
	for i, p := range projects {
		id := projectID(p)
		fmt.Printf("  %d) [%d] %s\n", i+1, id, projectName(p))
	}
	fmt.Println()

	ids, err := chooseProjectIDs(in, projects)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		fmt.Println("Sin binding: el workspace quedará en solo lectura.")
		return nil
	}

	hostDir := opts.HostConfigDir
	if hostDir == "" {
		hostDir = filepath.Dir(opts.ConfigPath)
	}
	image := opts.Image
	if image == "" {
		image = os.Getenv("ODOO_MCP_IMAGE")
		if image == "" {
			image = DefaultImage
		}
	}
	block, err := WorkspaceBinding(ids, hostDir, image)
	if err != nil {
		return err
	}
	fmt.Println("Añade este bloque al mcp.json del workspace (.kiro/settings/mcp.json en Kiro):")
	fmt.Println()
	fmt.Println(block)
	return nil
}

// chooseProjectIDs convierte una respuesta "2" o "1,3" en ids de proyecto.
func chooseProjectIDs(in *bufio.Reader, projects []map[string]interface{}) ([]int, error) {
	line, err := in.ReadString('\n')
	if err != nil && strings.TrimSpace(line) == "" {
		return nil, nil // EOF o vacío = sin binding
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return nil, nil
	}
	byIndex := func(n int) (int, error) {
		if n < 1 || n > len(projects) {
			return 0, fmt.Errorf("opción %d fuera de rango", n)
		}
		return projectID(projects[n-1]), nil
	}
	var ids []int
	for _, part := range strings.Split(line, ",") {
		part = strings.TrimSpace(part)
		n, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("%q no es un número de opción", part)
		}
		id, err := byIndex(n)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func projectID(p map[string]interface{}) int {
	if n, ok := p["id"].(float64); ok {
		return int(n)
	}
	return 0
}

func projectName(p map[string]interface{}) string {
	if s, ok := p["name"].(string); ok {
		return s
	}
	return "(sin nombre)"
}

// askAll hace las preguntas y valida el login contra Odoo.
// ODOO_URL / ODOO_DATABASE (o una config previa) prellenan los valores.
func askAll(ctx context.Context, in *bufio.Reader, existing *Config) (Config, error) {
	cfg := Config{}
	if existing != nil {
		cfg = *existing
	}
	if cfg.URL == "" {
		cfg.URL = os.Getenv("ODOO_URL")
	}
	if cfg.Database == "" {
		cfg.Database = os.Getenv("ODOO_DATABASE")
	}

	for {
		urlLine, err := askLine(in, "Servidor Odoo (URL base)", cfg.URL)
		if err != nil {
			return cfg, err
		}
		cfg.URL = strings.TrimRight(strings.TrimSpace(urlLine), "/")

		if db, err := chooseDatabase(ctx, in, cfg.URL); err != nil {
			fmt.Printf("  ⚠ no pude listar bases de datos (%v); indícala manualmente\n", err)
			dbLine, err := askLine(in, "Base de datos", cfg.Database)
			if err != nil {
				return cfg, err
			}
			cfg.Database = dbLine
		} else {
			cfg.Database = db
		}

		userLine, err := askLine(in, "Usuario (email de login)", cfg.Username)
		if err != nil {
			return cfg, err
		}
		cfg.Username = userLine
		secret, err := askSecret(in, "API key o contraseña")
		if err != nil {
			return cfg, err
		}
		cfg.Secret = secret

		fmt.Println("  Validando credenciales contra Odoo…")
		c := odoo.NewClient(cfg.URL, cfg.Database, cfg.Username, cfg.Secret)
		if _, err := c.Ping(ctx); err != nil {
			fmt.Printf("  ✖ %v\n", err)
			if !askYesNo(in, "¿Reintentar?") {
				return cfg, fmt.Errorf("configuración no validada; no se escribió nada")
			}
			continue
		}
		fmt.Println("  ✔ Login correcto")
		return cfg, nil
	}
}

// chooseDatabase lista las bases de datos del servidor (list_db) y pide elegir.
// En instancias con list_db deshabilitado (dbfilter) devuelve error y el wizard
// pide el nombre manualmente.
func chooseDatabase(ctx context.Context, in *bufio.Reader, baseURL string) (string, error) {
	dbs, err := odoo.ListDatabases(ctx, baseURL)
	if err != nil {
		return "", err
	}
	switch len(dbs) {
	case 0:
		return "", fmt.Errorf("el servidor no devolvió bases de datos")
	case 1:
		fmt.Printf("  Base de datos detectada: %s\n", dbs[0])
		return dbs[0], nil
	}
	fmt.Println("  Bases de datos disponibles:")
	for i, db := range dbs {
		fmt.Printf("    %d) %s\n", i+1, db)
	}
	n := askInt(in, "Elige la base de datos", 1, len(dbs))
	return dbs[n-1], nil
}

// askLine pide un valor; devuelve error si la entrada termina (EOF) para no
// entrar en bucles cuando no hay TTY.
func askLine(in *bufio.Reader, label, def string) (string, error) {
	for {
		if def != "" {
			fmt.Printf("%s [%s]: ", label, def)
		} else {
			fmt.Printf("%s: ", label)
		}
		line, err := in.ReadString('\n')
		line = strings.TrimSpace(line)
		if err != nil && line == "" {
			return "", fmt.Errorf("entrada terminada (EOF) en %q", label)
		}
		switch {
		case line != "":
			return line, nil
		case def != "":
			return def, nil
		}
		fmt.Println("  Este campo es obligatorio.")
	}
}

func askInt(in *bufio.Reader, label string, min, max int) int {
	for {
		line, err := askLine(in, fmt.Sprintf("%s (%d-%d)", label, min, max), fmt.Sprint(min))
		if err != nil {
			return min
		}
		var n int
		if _, err := fmt.Sscanf(line, "%d", &n); err != nil || n < min || n > max {
			fmt.Println("  Número fuera de rango.")
			continue
		}
		return n
	}
}

// askSecret lee un secreto sin eco cuando hay TTY; en otro caso lo lee normal.
func askSecret(in *bufio.Reader, label string) (string, error) {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Printf("%s (no se muestra al escribir): ", label)
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return "", err
		}
		s := strings.TrimSpace(string(b))
		if s == "" {
			fmt.Println("  Este campo es obligatorio.")
			return askSecret(in, label)
		}
		return s, nil
	}
	return askLine(in, label, "")
}

func askYesNo(in *bufio.Reader, label string) bool {
	s, err := askLine(in, label+" [s/n]", "s")
	if err != nil {
		return false
	}
	return strings.EqualFold(s, "s")
}

// loadExisting devuelve nil si no hay config previa o es ilegible.
func loadExisting(path string) *Config {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var c Config
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		k, v, ok := strings.Cut(line, " = ")
		if !ok {
			continue
		}
		v = strings.Trim(v, `"`)
		switch strings.TrimSpace(k) {
		case "url":
			c.URL = v
		case "database":
			c.Database = v
		case "username":
			c.Username = v
		case "api_key", "password":
			if c.Secret == "" {
				c.Secret = v
			}
		}
	}
	if c.URL == "" {
		return nil
	}
	return &c
}

// RenderConfig devuelve el contenido TOML de config.toml.
func RenderConfig(c Config) string {
	c.URL = strings.TrimRight(strings.TrimSpace(c.URL), "/")
	var b strings.Builder
	fmt.Fprintf(&b, "# Generado por odoo-mcp -setup. Permisos 600.\n")
	fmt.Fprintf(&b, "[odoo]\n")
	fmt.Fprintf(&b, "url = %q\n", c.URL)
	fmt.Fprintf(&b, "database = %q\n", c.Database)
	fmt.Fprintf(&b, "username = %q\n", c.Username)
	fmt.Fprintf(&b, "api_key = %q\n", c.Secret)
	return b.String()
}

func writeConfig(path string, c Config) error {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	if err := os.WriteFile(path, []byte(RenderConfig(c)), 0o600); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}
