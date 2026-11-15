package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"odoo_mcp/internal/odoo"
	"odoo_mcp/internal/scope"
)

// OdooClient abstrae el cliente para pruebas.
type OdooClient interface {
	ListProjects(ctx context.Context, limit int) ([]map[string]interface{}, error)
	ListTasks(ctx context.Context, projectID int, limit int) ([]map[string]interface{}, error)
	GetTask(ctx context.Context, taskID int) (map[string]interface{}, error)
	CreateTask(ctx context.Context, v odoo.CreateTaskValues) (int, error)
	UpdateTask(ctx context.Context, taskID int, v odoo.UpdateTaskValues) error
	ListTaskStages(ctx context.Context, projectID int) ([]map[string]interface{}, error)
}

type listProjectsInput struct {
	Limit float64 `json:"limit,omitempty" jsonschema:"Máximo de proyectos (por defecto 100, tope 200)"`
}

type listTasksInput struct {
	ProjectID float64 `json:"project_id,omitempty" jsonschema:"Filtrar por ID de proyecto (opcional)"`
	Limit     float64 `json:"limit,omitempty" jsonschema:"Máximo de tareas (por defecto 50, tope 200)"`
}

type getTaskInput struct {
	TaskID float64 `json:"task_id" jsonschema:"ID numérico de la tarea en Odoo"`
}

type createTaskInput struct {
	Name         string  `json:"name" jsonschema:"Título de la tarea"`
	ProjectID    float64 `json:"project_id" jsonschema:"ID del proyecto al que pertenece"`
	Description  string  `json:"description,omitempty" jsonschema:"Descripción HTML o texto"`
	StageID      float64 `json:"stage_id,omitempty" jsonschema:"ID de etapa (columna kanban)"`
	Priority     string  `json:"priority,omitempty" jsonschema:"Prioridad Odoo: 0 normal, 1 alta, 2 urgente (string)"`
	DateDeadline string  `json:"date_deadline,omitempty" jsonschema:"Fecha límite (YYYY-MM-DD)"`
	UserIDs      []int   `json:"user_ids,omitempty" jsonschema:"IDs de usuarios asignados (res.users)"`
}

type updateTaskInput struct {
	TaskID       float64 `json:"task_id" jsonschema:"ID de la tarea a modificar"`
	Name         string  `json:"name,omitempty" jsonschema:"Nuevo título"`
	Description  string  `json:"description,omitempty" jsonschema:"Nueva descripción"`
	StageID      float64 `json:"stage_id,omitempty" jsonschema:"Nueva etapa"`
	Priority     string  `json:"priority,omitempty" jsonschema:"Nueva prioridad (0, 1, 2)"`
	DateDeadline string  `json:"date_deadline,omitempty" jsonschema:"Nueva fecha límite (YYYY-MM-DD)"`
	UserIDs      []int   `json:"user_ids,omitempty" jsonschema:"Reemplaza asignados por estos user IDs"`
	Active       bool    `json:"active,omitempty" jsonschema:"true/false; usar false para archivar"`
	SetActive    bool    `json:"set_active,omitempty" jsonschema:"Si true, aplica el campo active"`
}

type listStagesInput struct {
	ProjectID float64 `json:"project_id,omitempty" jsonschema:"Filtrar etapas de un proyecto (recomendado)"`
}

// Register declara las herramientas MCP.
func Register(server *mcp.Server, client OdooClient, opts Options) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_projects",
		Description: "Lista proyectos de Odoo (módulo Proyecto) accesibles con el usuario configurado.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListProjects(client, opts))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_tasks",
		Description: "Lista tareas (project.task), opcionalmente filtradas por project_id.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListTasks(client, opts))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_task",
		Description: "Obtiene el detalle de una tarea por task_id.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleGetTask(client, opts))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_task_stages",
		Description: "Lista etapas/columnas kanban (project.task.type) de un proyecto.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListStages(client, opts))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_task",
		Description: "Crea una nueva tarea en un proyecto. Requiere confirmación del usuario (elicitation) antes de ejecutarse; aborta si el cliente no soporta elicitation.",
	}, handleCreateTask(client, opts))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "update_task",
		Description: "Actualiza campos de una tarea existente (incluye archivar con set_active y active=false). Requiere confirmación del usuario (elicitation) antes de ejecutarse; aborta si el cliente no soporta elicitation.",
	}, handleUpdateTask(client, opts))
}

// Options configura el registro de las herramientas.
type Options struct {
	// Scope es el binding de proyecto(s) enlazado(s) al workspace actual
	// (ODOO_PROJECT_IDS). Vacío = sin binding.
	Scope scope.Scope
	// AllowUnconfirmed relaja la política de confirmación: si el cliente no
	// soporta elicitation, las operaciones de escritura se ejecutan sin
	// confirmar en lugar de abortar. Por defecto es false (fallback seguro:
	// abortar con error). Equivale a server.confirm_writes = "optional".
	AllowUnconfirmed bool
	// AllowUnboundWrites permite escrituras en workspaces sin binding
	// (server.unbound_writes = "full"). Por defecto es false: sin binding,
	// solo lectura.
	AllowUnboundWrites bool
}

// readOnlyError devuelve el error estándar para escrituras en un workspace sin
// binding (política de solo lectura).
func readOnlyError() error {
	return fmt.Errorf("escritura bloqueada: este workspace no tiene proyecto de Odoo enlazado. " +
		"Añade ODOO_PROJECT_IDS al mcp.json del workspace (genera el bloque con: odoo-mcp -bind <project_id>), " +
		"o configura server.unbound_writes = \"full\" para permitir escrituras sin binding")
}

// withScope añade el alcance (binding) del workspace al payload de la tool.
func withScope(payload any, s scope.Scope) any {
	switch v := payload.(type) {
	case []map[string]interface{}:
		return map[string]interface{}{"items": v, "odoo_scope": s.Describe()}
	case map[string]interface{}:
		if _, exists := v["odoo_scope"]; !exists {
			v["odoo_scope"] = s.Describe()
		}
		return v
	default:
		return payload
	}
}

func handleListProjects(client OdooClient, opts Options) mcp.ToolHandlerFor[listProjectsInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listProjectsInput) (*mcp.CallToolResult, any, error) {
		projects, err := client.ListProjects(ctx, int(in.Limit))
		if err != nil {
			return toolError(err)
		}
		if opts.Scope.Bound() {
			filtered := make([]map[string]interface{}, 0, len(projects))
			for _, p := range projects {
				if opts.Scope.Allows(recordID(p)) {
					filtered = append(filtered, p)
				}
			}
			projects = filtered
		}
		return textResult(withScope(projects, opts.Scope))
	}
}

func handleListTasks(client OdooClient, opts Options) mcp.ToolHandlerFor[listTasksInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listTasksInput) (*mcp.CallToolResult, any, error) {
		filter, err := opts.Scope.CheckListFilter(int(in.ProjectID))
		if err != nil {
			return toolError(err)
		}
		if filter == 0 && opts.Scope.Bound() && len(opts.Scope.IDs()) == 1 {
			filter = opts.Scope.IDs()[0]
		}
		tasks, err := client.ListTasks(ctx, filter, int(in.Limit))
		if err != nil {
			return toolError(err)
		}
		if opts.Scope.Bound() && filter == 0 {
			// varios proyectos enlazados: filtrado en cliente
			allowed := map[int]bool{}
			for _, id := range opts.Scope.IDs() {
				allowed[id] = true
			}
			filtered := make([]map[string]interface{}, 0, len(tasks))
			for _, t := range tasks {
				if allowed[projectIDFromRecord(t)] {
					filtered = append(filtered, t)
				}
			}
			tasks = filtered
		}
		return textResult(withScope(tasks, opts.Scope))
	}
}

func handleGetTask(client OdooClient, opts Options) mcp.ToolHandlerFor[getTaskInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in getTaskInput) (*mcp.CallToolResult, any, error) {
		if in.TaskID <= 0 {
			return toolError(fmt.Errorf("task_id es obligatorio"))
		}
		task, err := client.GetTask(ctx, int(in.TaskID))
		if err != nil {
			return toolError(err)
		}
		if err := opts.Scope.CheckAccess(projectIDFromRecord(task)); err != nil {
			return toolError(err)
		}
		return textResult(withScope(task, opts.Scope))
	}
}

func handleListStages(client OdooClient, opts Options) mcp.ToolHandlerFor[listStagesInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listStagesInput) (*mcp.CallToolResult, any, error) {
		filter, err := opts.Scope.CheckListFilter(int(in.ProjectID))
		if err != nil {
			return toolError(err)
		}
		var stages []map[string]interface{}
		switch {
		case filter != 0:
			stages, err = client.ListTaskStages(ctx, filter)
		case opts.Scope.Bound() && len(opts.Scope.IDs()) == 1:
			stages, err = client.ListTaskStages(ctx, opts.Scope.IDs()[0])
		case opts.Scope.Bound():
			// varios proyectos: fusiona las etapas de cada uno
			for _, id := range opts.Scope.IDs() {
				ss, err := client.ListTaskStages(ctx, id)
				if err != nil {
					return toolError(err)
				}
				stages = append(stages, ss...)
			}
		default:
			stages, err = client.ListTaskStages(ctx, 0)
		}
		if err != nil {
			return toolError(err)
		}
		return textResult(withScope(stages, opts.Scope))
	}
}

// projectIDFromRecord extrae el project_id de un record de Odoo (many2one:
// [id, "nombre"] o número).
func projectIDFromRecord(r map[string]interface{}) int {
	return many2oneID(r["project_id"])
}

func many2oneID(v interface{}) int {
	switch t := v.(type) {
	case []interface{}:
		if len(t) > 0 {
			if n, ok := t[0].(float64); ok {
				return int(n)
			}
		}
	case float64:
		return int(t)
	}
	return 0
}

// recordID extrae el id de un record plano (p. ej. project.project).
func recordID(r map[string]interface{}) int {
	if n, ok := r["id"].(float64); ok {
		return int(n)
	}
	return 0
}

func handleCreateTask(client OdooClient, opts Options) mcp.ToolHandlerFor[createTaskInput, any] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in createTaskInput) (*mcp.CallToolResult, any, error) {
		if opts.Scope.Bound() {
			resolved, err := opts.Scope.ResolveCreate(int(in.ProjectID))
			if err != nil {
				return toolError(err)
			}
			in.ProjectID = float64(resolved)
		} else if !opts.AllowUnboundWrites {
			return toolError(readOnlyError())
		}
		if res, stop := guardWrite(ctx, req, createTaskSummary(in), opts); stop {
			return res, nil, nil
		}
		id, err := client.CreateTask(ctx, odoo.CreateTaskValues{
			Name:         in.Name,
			ProjectID:    int(in.ProjectID),
			Description:  in.Description,
			StageID:      int(in.StageID),
			Priority:     in.Priority,
			DateDeadline: in.DateDeadline,
			UserIDs:      in.UserIDs,
		})
		if err != nil {
			return toolError(err)
		}
		return textResult(withScope(map[string]interface{}{"id": id}, opts.Scope))
	}
}

func handleUpdateTask(client OdooClient, opts Options) mcp.ToolHandlerFor[updateTaskInput, any] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in updateTaskInput) (*mcp.CallToolResult, any, error) {
		if in.TaskID <= 0 {
			return toolError(fmt.Errorf("task_id es obligatorio"))
		}
		if opts.Scope.Bound() || !opts.AllowUnboundWrites {
			task, err := client.GetTask(ctx, int(in.TaskID))
			if err != nil {
				return toolError(err)
			}
			if err := opts.Scope.CheckAccess(projectIDFromRecord(task)); err != nil {
				return toolError(err)
			}
			if !opts.Scope.Bound() && !opts.AllowUnboundWrites {
				return toolError(readOnlyError())
			}
		}
		if res, stop := guardWrite(ctx, req, updateTaskSummary(in), opts); stop {
			return res, nil, nil
		}
		uv := odoo.UpdateTaskValues{}
		if in.Name != "" {
			uv.Name = &in.Name
		}
		if in.Description != "" {
			uv.Description = &in.Description
		}
		if in.StageID > 0 {
			s := int(in.StageID)
			uv.StageID = &s
		}
		if in.Priority != "" {
			uv.Priority = &in.Priority
		}
		if in.DateDeadline != "" {
			uv.DateDeadline = &in.DateDeadline
		}
		if len(in.UserIDs) > 0 {
			uv.UserIDs = in.UserIDs
		}
		if in.SetActive {
			uv.Active = &in.Active
		}
		if err := client.UpdateTask(ctx, int(in.TaskID), uv); err != nil {
			return toolError(err)
		}
		task, err := client.GetTask(ctx, int(in.TaskID))
		if err != nil {
			return textResult(map[string]interface{}{"updated": true, "task_id": int(in.TaskID)})
		}
		return textResult(task)
	}
}

func textResult(payload any) (*mcp.CallToolResult, any, error) {
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
	}, structuredContent(payload), nil
}

// structuredContent adapta el payload al esquema MCP: structuredContent debe ser un objeto, no un array.
func structuredContent(payload any) any {
	switch payload.(type) {
	case []map[string]interface{}:
		return map[string]interface{}{"items": payload}
	default:
		return payload
	}
}

func toolError(err error) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
		IsError: true,
	}, nil, nil
}
