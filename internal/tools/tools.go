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
	StageID      float64 `json:"stage_id,omitempty" jsonschema:"ID de etapa/columna kanban (project.task.type; en listados ver kanban_column_name)"`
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
	if opts.kanban == nil {
		opts.kanban = newKanbanContext(client)
	}
	registerBackupTools(server, opts.Backup, opts)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_projects",
		Description: "Lista proyectos de Odoo (módulo Proyecto) accesibles con el usuario configurado.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListProjects(client, opts))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_tasks",
		Description: "Lista tareas (project.task), opcionalmente filtradas por project_id. Incluye kanban_column_id y kanban_column_name (columna kanban efectiva).",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListTasks(client, opts))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_task",
		Description: "Obtiene el detalle de una tarea por task_id, con kanban_column_id/name para la columna del tablero.",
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
	Scope scope.Scope
	// AllowUnconfirmed relaja la política de confirmación: si el cliente no
	// soporta elicitation, las operaciones de escritura se ejecutan sin
	// confirmar en lugar de abortar. Por defecto es false (fallback seguro:
	// abortar con error). Equivale a server.confirm_writes = "optional".
	AllowUnconfirmed bool
	// Backup habilita tools de snapshot y guards previos a escrituras (nil = desactivado).
	Backup BackupService
	kanban   *kanbanContext
}

func withScope(payload any, s scope.Scope) any {
	if !s.Bound() {
		return payload
	}
	switch v := payload.(type) {
	case []map[string]interface{}:
		return map[string]interface{}{"items": v, "odoo_scope": s.Describe()}
	case map[string]interface{}:
		if _, exists := v["odoo_scope"]; !exists {
			v = cloneMap(v)
			v["odoo_scope"] = s.Describe()
		}
		return v
	default:
		return payload
	}
}

func cloneMap(in map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func handleListProjects(client OdooClient, opts Options) mcp.ToolHandlerFor[listProjectsInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listProjectsInput) (*mcp.CallToolResult, any, error) {
		projects, err := client.ListProjects(ctx, int(in.Limit))
		if err != nil {
			return toolError(err)
		}
		if opts.Scope.Bound() {
			filtered := make([]map[string]interface{}, 0, 1)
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
		tasks, err := client.ListTasks(ctx, filter, int(in.Limit))
		if err != nil {
			return toolError(err)
		}
		if opts.Scope.Bound() && filter == 0 {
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
		usesByProject := make(map[int]bool)
		for _, t := range tasks {
			pid := projectIDFromRecord(t)
			if pid <= 0 {
				continue
			}
			if _, seen := usesByProject[pid]; seen {
				continue
			}
			uses, err := opts.kanban.projectUsesProjectKanban(ctx, pid)
			if err != nil {
				return toolError(err)
			}
			usesByProject[pid] = uses
		}
		return textResult(withScope(enrichTasks(tasks, usesByProject), opts.Scope))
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
		pid := projectIDFromRecord(task)
		uses, err := opts.kanban.projectUsesProjectKanban(ctx, pid)
		if err != nil {
			return toolError(err)
		}
		return textResult(withScope(enrichTask(task, uses), opts.Scope))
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

func handleCreateTask(client OdooClient, opts Options) mcp.ToolHandlerFor[createTaskInput, any] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in createTaskInput) (*mcp.CallToolResult, any, error) {
		resolved, err := opts.Scope.ResolveCreate(int(in.ProjectID))
		if err != nil {
			return toolError(err)
		}
		in.ProjectID = float64(resolved)
		if res, stop := guardWrite(ctx, req, createTaskSummary(in), opts); stop {
			return res, nil, nil
		}
		if opts.Backup != nil {
			if err := opts.Backup.GuardBeforeCreate(ctx); err != nil {
				return toolError(err)
			}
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
		task, err := client.GetTask(ctx, id)
		if err != nil {
			return textResult(withScope(map[string]interface{}{"id": id}, opts.Scope))
		}
		pid := projectIDFromRecord(task)
		uses, err := opts.kanban.projectUsesProjectKanban(ctx, pid)
		if err != nil {
			return toolError(err)
		}
		return textResult(withScope(enrichTask(task, uses), opts.Scope))
	}
}

func handleUpdateTask(client OdooClient, opts Options) mcp.ToolHandlerFor[updateTaskInput, any] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in updateTaskInput) (*mcp.CallToolResult, any, error) {
		if in.TaskID <= 0 {
			return toolError(fmt.Errorf("task_id es obligatorio"))
		}
		var preTask map[string]interface{}
		if opts.Scope.Bound() || opts.Backup != nil {
			task, err := client.GetTask(ctx, int(in.TaskID))
			if err != nil {
				return toolError(err)
			}
			preTask = task
			if opts.Scope.Bound() {
				if err := opts.Scope.CheckAccess(projectIDFromRecord(task)); err != nil {
					return toolError(err)
				}
			}
		}
		if res, stop := guardWrite(ctx, req, updateTaskSummary(in), opts); stop {
			return res, nil, nil
		}
		if opts.Backup != nil {
			if preTask == nil {
				task, err := client.GetTask(ctx, int(in.TaskID))
				if err != nil {
					return toolError(fmt.Errorf("backup guard: %w", err))
				}
				preTask = task
			}
			if err := opts.Backup.GuardBeforeUpdate(ctx, preTask); err != nil {
				return toolError(err)
			}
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
		pid := projectIDFromRecord(task)
		uses, err := opts.kanban.projectUsesProjectKanban(ctx, pid)
		if err != nil {
			return toolError(err)
		}
		return textResult(withScope(enrichTask(task, uses), opts.Scope))
	}
}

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

func recordID(r map[string]interface{}) int {
	if n, ok := r["id"].(float64); ok {
		return int(n)
	}
	return 0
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