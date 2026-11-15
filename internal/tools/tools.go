package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"odoo_mcp/internal/odoo"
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
	}, handleListProjects(client))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_tasks",
		Description: "Lista tareas (project.task), opcionalmente filtradas por project_id.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListTasks(client))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_task",
		Description: "Obtiene el detalle de una tarea por task_id.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleGetTask(client))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_task_stages",
		Description: "Lista etapas/columnas kanban (project.task.type) de un proyecto.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListStages(client))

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
	// AllowUnconfirmed relaja la política de confirmación: si el cliente no
	// soporta elicitation, las operaciones de escritura se ejecutan sin
	// confirmar en lugar de abortar. Por defecto es false (fallback seguro:
	// abortar con error). Equivale a server.confirm_writes = "optional".
	AllowUnconfirmed bool
}

func handleListProjects(client OdooClient) mcp.ToolHandlerFor[listProjectsInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listProjectsInput) (*mcp.CallToolResult, any, error) {
		projects, err := client.ListProjects(ctx, int(in.Limit))
		if err != nil {
			return toolError(err)
		}
		return textResult(projects)
	}
}

func handleListTasks(client OdooClient) mcp.ToolHandlerFor[listTasksInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listTasksInput) (*mcp.CallToolResult, any, error) {
		tasks, err := client.ListTasks(ctx, int(in.ProjectID), int(in.Limit))
		if err != nil {
			return toolError(err)
		}
		return textResult(tasks)
	}
}

func handleGetTask(client OdooClient) mcp.ToolHandlerFor[getTaskInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in getTaskInput) (*mcp.CallToolResult, any, error) {
		if in.TaskID <= 0 {
			return toolError(fmt.Errorf("task_id es obligatorio"))
		}
		task, err := client.GetTask(ctx, int(in.TaskID))
		if err != nil {
			return toolError(err)
		}
		return textResult(task)
	}
}

func handleListStages(client OdooClient) mcp.ToolHandlerFor[listStagesInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listStagesInput) (*mcp.CallToolResult, any, error) {
		stages, err := client.ListTaskStages(ctx, int(in.ProjectID))
		if err != nil {
			return toolError(err)
		}
		return textResult(stages)
	}
}

func handleCreateTask(client OdooClient, opts Options) mcp.ToolHandlerFor[createTaskInput, any] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in createTaskInput) (*mcp.CallToolResult, any, error) {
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
		return textResult(map[string]interface{}{"id": id})
	}
}

func handleUpdateTask(client OdooClient, opts Options) mcp.ToolHandlerFor[updateTaskInput, any] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in updateTaskInput) (*mcp.CallToolResult, any, error) {
		if in.TaskID <= 0 {
			return toolError(fmt.Errorf("task_id es obligatorio"))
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
