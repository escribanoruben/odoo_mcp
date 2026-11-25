// Servidor MCP para Odoo (proyectos y tareas) vía JSON-RPC.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"odoo_mcp/internal/backup"
	"odoo_mcp/internal/config"
	"odoo_mcp/internal/odoo"
	"odoo_mcp/internal/tools"
)

var (
	serverName    = "odoo-mcp"
	serverVersion = "0.5.0"
)

func main() {
	configPath := flag.String("config", config.DefaultConfigPath(), "ruta al fichero TOML de configuración (por defecto $ODOO_MCP_CONFIG o ~/.config/odoo-mcp/config.toml)")
	showVersion := flag.Bool("version", false, "imprime la versión y sale")
	listProjects := flag.Bool("list-projects", false, "comprueba la conexión listando proyectos y sale")
	listTasks := flag.Int("list-tasks", 0, "lista tareas del project_id indicado y sale")
	createTask := flag.String("create-task", "", "crea una tarea con este nombre (requiere -project-id)")
	projectID := flag.Int("project-id", 0, "ID de proyecto para -list-tasks o -create-task")
	flag.Parse()

	if *showVersion {
		fmt.Println(serverVersion)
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
	tasks, err := client.ListTasks(context.Background(), odoo.ListTasksParams{ProjectID: projectID, Limit: 50})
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
	task, err := client.GetTask(context.Background(), id, true)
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
	sc, err := cfg.ProjectScope()
	if err != nil {
		return err
	}
	var backupSvc tools.BackupService
	if store, err := backup.NewStoreFromConfig(configPath, cfg, client); err != nil {
		return fmt.Errorf("backup: %w", err)
	} else if store != nil {
		backupSvc = store
	}

	ctx := context.Background()
	sessionUser, err := client.GetSessionUser(ctx)
	if err != nil {
		return fmt.Errorf("session user: %w", err)
	}

	tools.Register(server, client, tools.Options{
		Scope:            sc,
		AllowUnconfirmed: cfg.AllowUnconfirmedWrites(),
		Backup:           backupSvc,
		SessionUser:      sessionUser,
	})
	return server.Run(ctx, &mcp.StdioTransport{})
}
