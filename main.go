// Servidor MCP para Odoo (proyectos y tareas) vía JSON-RPC.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"odoo_mcp/internal/config"
	"odoo_mcp/internal/odoo"
	"odoo_mcp/internal/scope"
	"odoo_mcp/internal/setup"
	"odoo_mcp/internal/tools"
)

var (
	serverName    = "odoo-mcp"
	serverVersion = "0.1.0"
)

func main() {
	configPath := flag.String("config", config.DefaultConfigPath(), "ruta al fichero TOML de configuración")
	setupMode := flag.Bool("setup", false, "asistente interactivo: pide credenciales, valida y escribe la config")
	bindIDs := flag.String("bind", "", "genera el bloque ODOO_PROJECT_IDS para el mcp.json del workspace (ej: -bind 42 o -bind 42,43)")
	listProjects := flag.Bool("list-projects", false, "comprueba la conexión listando proyectos y sale")
	listTasks := flag.Int("list-tasks", 0, "lista tareas del project_id indicado y sale")
	createTask := flag.String("create-task", "", "crea una tarea con este nombre (requiere -project-id)")
	projectID := flag.Int("project-id", 0, "ID de proyecto para -list-tasks o -create-task")
	flag.Parse()

	if *bindIDs != "" {
		if err := printBinding(*bindIDs); err != nil {
			log.SetFlags(0)
			log.SetOutput(os.Stderr)
			log.Fatal(err)
		}
		return
	}

	if *setupMode {
		hostDir := os.Getenv("ODOO_MCP_HOST_CONFIG")
		if hostDir == "" {
			if abs, err := filepath.Abs(filepath.Dir(*configPath)); err == nil {
				hostDir = abs
			}
		}
		err := setup.Run(context.Background(), bufio.NewReader(os.Stdin), setup.Options{
			ConfigPath:    *configPath,
			HostConfigDir: hostDir,
		})
		if err != nil {
			log.SetFlags(0)
			log.SetOutput(os.Stderr)
			log.Fatal(err)
		}
		return
	}

	if *listTasks > 0 {
		if err := listTasksCLI(*configPath, *listTasks); err != nil {
			log.SetFlags(0)
			log.SetOutput(os.Stderr)
			log.Fatal(err)
		}
		return
	}
	if *createTask != "" {
		if *projectID <= 0 {
			log.Fatal("indica -project-id para -create-task")
		}
		if err := createTaskCLI(*configPath, *projectID, *createTask); err != nil {
			log.SetFlags(0)
			log.SetOutput(os.Stderr)
			log.Fatal(err)
		}
		return
	}

	if *listProjects {
		if err := listProjectsCLI(*configPath); err != nil {
			log.SetFlags(0)
			log.SetOutput(os.Stderr)
			log.Fatal(err)
		}
		return
	}

	if err := run(*configPath); err != nil {
		log.SetFlags(0)
		log.SetOutput(os.Stderr)
		log.Fatal(err)
	}
}

// printBinding imprime el bloque para el mcp.json del workspace que enlaza
// los proyectos indicados al servidor Docker ya configurado globalmente.
func printBinding(idsArg string) error {
	sc, err := scope.Parse(idsArg)
	if err != nil {
		return err
	}
	hostDir := os.Getenv("ODOO_MCP_HOST_CONFIG")
	if hostDir == "" {
		hostDir = config.DefaultConfigDir()
	}
	image := os.Getenv("ODOO_MCP_IMAGE")
	if image == "" {
		image = setup.DefaultImage
	}
	out, err := setup.WorkspaceBinding(sc.IDs(), hostDir, image)
	if err != nil {
		return err
	}
	fmt.Println("Añade este bloque al mcp.json del workspace (p. ej. .kiro/settings/mcp.json):")
	fmt.Println()
	fmt.Println(out)
	fmt.Println()
	fmt.Println("El resto de la configuración (credenciales) se hereda de la global: " + hostDir)
	return nil
}

func newClientFromConfig(configPath string) (*odoo.Client, error) {
	cfg, err := config.Load(configPath)
	if err != nil {
		return nil, err
	}
	o := cfg.Odoo
	return odoo.NewClient(o.URL, o.Database, o.Username, o.Secret()), nil
}

func listProjectsCLI(configPath string) error {
	client, err := newClientFromConfig(configPath)
	if err != nil {
		return err
	}
	projects, err := client.ListProjects(context.Background(), 20)
	if err != nil {
		return err
	}
	fmt.Printf("Conexión OK (%d proyecto(s)):\n\n", len(projects))
	return encodeJSON(projects)
}

func listTasksCLI(configPath string, projectID int) error {
	client, err := newClientFromConfig(configPath)
	if err != nil {
		return err
	}
	tasks, err := client.ListTasks(context.Background(), projectID, 50)
	if err != nil {
		return err
	}
	fmt.Printf("Tareas del proyecto %d (%d):\n\n", projectID, len(tasks))
	return encodeJSON(tasks)
}

func createTaskCLI(configPath string, projectID int, name string) error {
	client, err := newClientFromConfig(configPath)
	if err != nil {
		return err
	}
	id, err := client.CreateTask(context.Background(), odoo.CreateTaskValues{
		Name:      name,
		ProjectID: projectID,
	})
	if err != nil {
		return err
	}
	task, err := client.GetTask(context.Background(), id)
	if err != nil {
		fmt.Printf("Tarea creada con id=%d\n", id)
		return nil
	}
	fmt.Printf("Tarea creada:\n\n")
	return encodeJSON(task)
}

func encodeJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func run(configPath string) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}

	o := cfg.Odoo
	client := odoo.NewClient(o.URL, o.Database, o.Username, o.Secret())

	server := mcp.NewServer(
		&mcp.Implementation{Name: serverName, Version: serverVersion},
		nil,
	)
	sc, err := scope.FromEnv()
	if err != nil {
		return err
	}
	tools.Register(server, client, tools.Options{
		Scope:              sc,
		AllowUnconfirmed:   cfg.AllowUnconfirmedWrites(),
		AllowUnboundWrites: cfg.AllowUnboundWrites(),
	})

	ctx := context.Background()
	return server.Run(ctx, &mcp.StdioTransport{})
}
