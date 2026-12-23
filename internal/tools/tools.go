package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"math"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"odoo_mcp/internal/odoo"
	"odoo_mcp/internal/scope"
)

// OdooClient abstrae el cliente para pruebas.
type OdooClient interface {
	ListProjects(ctx context.Context, limit int, projectIDs ...int) ([]map[string]interface{}, error)
	ListTasks(ctx context.Context, p odoo.ListTasksParams) ([]map[string]interface{}, error)
	GetTask(ctx context.Context, taskID int, includeDescription bool) (map[string]interface{}, error)
	CreateTask(ctx context.Context, v odoo.CreateTaskValues) (int, error)
	UpdateTask(ctx context.Context, taskID int, v odoo.UpdateTaskValues) error
	ListTaskStages(ctx context.Context, projectID int) ([]map[string]interface{}, error)
	GetSessionUser(ctx context.Context) (map[string]interface{}, error)
	ListUsers(ctx context.Context, search string, limit int) ([]map[string]interface{}, error)
	ReadUsers(ctx context.Context, ids []int) ([]map[string]interface{}, error)
	ListTaskTags(ctx context.Context, search string, limit int) ([]map[string]interface{}, error)
	ReadTaskTagsByIDs(ctx context.Context, ids []int) ([]map[string]interface{}, error)
}

type listProjectsInput struct {
	Limit float64 `json:"limit,omitempty" jsonschema:"Máximo de proyectos (por defecto 100, tope 200)"`
}

type listTasksInput struct {
	ProjectID          float64 `json:"project_id,omitempty" jsonschema:"Filtrar por ID de proyecto (opcional)"`
	Limit              float64 `json:"limit,omitempty" jsonschema:"Máximo de tareas (por defecto 50, tope 200)"`
	AssignedUserID     float64 `json:"assigned_user_id,omitempty" jsonschema:"Solo tareas asignadas a este res.users id (campo user_ids)"`
	OpenOnly           bool    `json:"open_only,omitempty" jsonschema:"Si true, solo tareas activas en etapas no cerradas (útiles como pendientes)"`
	Search             string  `json:"search,omitempty" jsonschema:"Texto a buscar (ilike en título y descripción en Odoo; no descarga el HTML si include_description es false)"`
	TagIDs             []int   `json:"tag_ids,omitempty" jsonschema:"Solo tareas con alguna de estas etiquetas (project.tags id); con tag_ids_match_all exige todas"`
	TagIDsMatchAll     bool    `json:"tag_ids_match_all,omitempty" jsonschema:"Si true, la tarea debe tener todas las etiquetas en tag_ids"`
	IncludeDescription bool    `json:"include_description,omitempty" jsonschema:"Si true, incluye description (Html pesado). Por defecto false en listados"`
}

type getTaskInput struct {
	TaskID             float64 `json:"task_id" jsonschema:"ID numérico de la tarea en Odoo"`
	IncludeDescription bool    `json:"include_description,omitempty" jsonschema:"Si true, incluye description completa (puede llevar imágenes base64). Por defecto false"`
}

type createTaskInput struct {
	Name              string  `json:"name" jsonschema:"Título de la tarea"`
	ProjectID         float64 `json:"project_id" jsonschema:"ID del proyecto al que pertenece"`
	Description       string  `json:"description,omitempty" jsonschema:"Cuerpo de la tarea (ver description_format)"`
	DescriptionFormat string  `json:"description_format,omitempty" jsonschema:"html (defecto, sin conversión), markdown (GFM→HTML) o plain (texto escapado)"`
	StageID           float64 `json:"stage_id,omitempty" jsonschema:"ID de etapa/columna kanban (project.task.type; en listados ver kanban_column_name)"`
	Priority          string  `json:"priority,omitempty" jsonschema:"Prioridad Odoo: 0 normal, 1 alta, 2 urgente (string)"`
	DateDeadline      string  `json:"date_deadline,omitempty" jsonschema:"Fecha límite (YYYY-MM-DD)"`
	UserIDs           []int   `json:"user_ids,omitempty" jsonschema:"IDs de usuarios asignados (res.users)"`
	TagIDs            []int   `json:"tag_ids,omitempty" jsonschema:"Etiquetas existentes (project.tags ids)"`
	SetColor          bool    `json:"set_color,omitempty" jsonschema:"Si true, aplica color (0-11, color de tarjeta kanban)"`
	Color             int     `json:"color,omitempty" jsonschema:"Color de tarjeta cuando set_color es true"`
}

type updateTaskInput struct {
	TaskID            float64 `json:"task_id" jsonschema:"ID de la tarea a modificar"`
	Name              string  `json:"name,omitempty" jsonschema:"Nuevo título"`
	Description       string  `json:"description,omitempty" jsonschema:"Nueva descripción (ver description_format)"`
	DescriptionFormat string  `json:"description_format,omitempty" jsonschema:"html, markdown o plain; por defecto html"`
	SetDescription    bool    `json:"set_description,omitempty" jsonschema:"Si true, aplica description (incluido vacío para borrarla)"`
	StageID           float64 `json:"stage_id,omitempty" jsonschema:"Nueva etapa"`
	Priority          string  `json:"priority,omitempty" jsonschema:"Nueva prioridad (0, 1, 2)"`
	DateDeadline      string  `json:"date_deadline,omitempty" jsonschema:"Nueva fecha límite (YYYY-MM-DD)"`
	SetDateDeadline   bool    `json:"set_date_deadline,omitempty" jsonschema:"Si true, aplica date_deadline (vacío borra la fecha)"`
	UserIDs           []int   `json:"user_ids,omitempty" jsonschema:"Nuevos asignados (res.users); requiere set_user_ids. Lista vacía quita todos"`
	SetUserIDs        bool    `json:"set_user_ids,omitempty" jsonschema:"Si true, aplica user_ids (incluido [] para dejar sin asignar)"`
	TagIDs            []int   `json:"tag_ids,omitempty" jsonschema:"Etiquetas; requiere set_tag_ids. Lista vacía quita todas"`
	SetTagIDs         bool    `json:"set_tag_ids,omitempty" jsonschema:"Si true, aplica tag_ids (incluido [] para quitar etiquetas)"`
	SetColor          bool    `json:"set_color,omitempty" jsonschema:"Si true, aplica color de tarjeta (0-11)"`
	Color             int     `json:"color,omitempty" jsonschema:"Nuevo color cuando set_color es true"`
	Active            bool    `json:"active,omitempty" jsonschema:"true/false; usar false para archivar"`
	SetActive         bool    `json:"set_active,omitempty" jsonschema:"Si true, aplica el campo active"`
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
	registerUserTools(server, client, opts)
	registerTagTools(server, client, opts)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_projects",
		Description: "Lista proyectos de Odoo (módulo Proyecto) accesibles con el usuario configurado.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListProjects(client, opts))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_tasks",
		Description: "Lista tareas (project.task): project_id, assigned_user_id, tag_ids, open_only, search (texto en servidor sin cargar description por defecto). Incluye assignees, tags y columna kanban. Usa include_description solo si necesitas el Html.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListTasks(client, opts))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_task",
		Description: "Detalle de una tarea por task_id (kanban, assignees, tags, color). Por defecto sin description; include_description=true para el Html completo.",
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
	// SessionUser se incluye en odoo_scope (id del login API); se rellena al arrancar el servidor.
	SessionUser map[string]interface{}
	kanban      *kanbanContext
}

func withScope(payload any, s scope.Scope, session map[string]interface{}) any {
	scopeMeta := s.Describe()
	if session != nil {
		scopeMeta["session_user"] = session
	}
	if !s.Bound() && session == nil {
		return payload
	}
	switch v := payload.(type) {
	case []map[string]interface{}:
		return map[string]interface{}{"items": v, "odoo_scope": scopeMeta}
	case map[string]interface{}:
		if _, exists := v["odoo_scope"]; !exists {
			v = cloneMap(v)
			v["odoo_scope"] = scopeMeta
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
		limit, err := nonNegativeInt(in.Limit, "limit")
		if err != nil {
			return toolError(err)
		}
		projects, err := client.ListProjects(ctx, limit, opts.Scope.IDs()...)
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
		return textResult(withScope(projects, opts.Scope, opts.SessionUser))
	}
}

func handleListTasks(client OdooClient, opts Options) mcp.ToolHandlerFor[listTasksInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listTasksInput) (*mcp.CallToolResult, any, error) {
		projectID, err := optionalPositiveID(in.ProjectID, "project_id")
		if err != nil {
			return toolError(err)
		}
		limit, err := nonNegativeInt(in.Limit, "limit")
		if err != nil {
			return toolError(err)
		}
		assignedUserID, err := optionalPositiveID(in.AssignedUserID, "assigned_user_id")
		if err != nil {
			return toolError(err)
		}
		if err := validatePositiveIDs(in.TagIDs, "tag_ids"); err != nil {
			return toolError(err)
		}
		filter, err := opts.Scope.CheckListFilter(projectID)
		if err != nil {
			return toolError(err)
		}
		tasks, err := client.ListTasks(ctx, odoo.ListTasksParams{
			ProjectID:          filter,
			ProjectIDs:         opts.Scope.IDs(),
			Limit:              limit,
			AssignedUserID:     assignedUserID,
			OpenOnly:           in.OpenOnly,
			Search:             in.Search,
			TagIDs:             in.TagIDs,
			TagIDsMatchAll:     in.TagIDsMatchAll,
			IncludeDescription: in.IncludeDescription,
		})
		if err != nil {
			return toolError(err)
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
		if err := enrichTasksAssignees(ctx, client, tasks); err != nil {
			return toolError(err)
		}
		if err := enrichTasksTags(ctx, client, tasks); err != nil {
			return toolError(err)
		}
		return textResult(withScope(enrichTasks(tasks, usesByProject), opts.Scope, opts.SessionUser))
	}
}

func handleGetTask(client OdooClient, opts Options) mcp.ToolHandlerFor[getTaskInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in getTaskInput) (*mcp.CallToolResult, any, error) {
		taskID, err := positiveInt(in.TaskID, "task_id")
		if err != nil {
			return toolError(err)
		}
		var task map[string]interface{}
		if opts.Scope.Bound() {
			task, err = client.GetTask(ctx, taskID, false)
			if err != nil {
				return toolError(err)
			}
			if err := opts.Scope.CheckAccess(projectIDFromRecord(task)); err != nil {
				return toolError(err)
			}
			if in.IncludeDescription {
				task, err = client.GetTask(ctx, taskID, true)
				if err != nil {
					return toolError(err)
				}
			}
		} else {
			task, err = client.GetTask(ctx, taskID, in.IncludeDescription)
			if err != nil {
				return toolError(err)
			}
		}
		pid := projectIDFromRecord(task)
		uses, err := opts.kanban.projectUsesProjectKanban(ctx, pid)
		if err != nil {
			return toolError(err)
		}
		if err := enrichTaskAssignees(ctx, client, task); err != nil {
			return toolError(err)
		}
		if err := enrichTaskTags(ctx, client, task); err != nil {
			return toolError(err)
		}
		return textResult(withScope(enrichTask(task, uses), opts.Scope, opts.SessionUser))
	}
}

func handleListStages(client OdooClient, opts Options) mcp.ToolHandlerFor[listStagesInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listStagesInput) (*mcp.CallToolResult, any, error) {
		projectID, err := optionalPositiveID(in.ProjectID, "project_id")
		if err != nil {
			return toolError(err)
		}
		filter, err := opts.Scope.CheckListFilter(projectID)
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
		stages = dedupeRecordsByID(stages)
		return textResult(withScope(stages, opts.Scope, opts.SessionUser))
	}
}

func handleCreateTask(client OdooClient, opts Options) mcp.ToolHandlerFor[createTaskInput, any] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in createTaskInput) (*mcp.CallToolResult, any, error) {
		projectID, err := optionalPositiveID(in.ProjectID, "project_id")
		if err != nil {
			return toolError(err)
		}
		stageID, err := optionalPositiveID(in.StageID, "stage_id")
		if err != nil {
			return toolError(err)
		}
		if err := validatePositiveIDs(in.UserIDs, "user_ids"); err != nil {
			return toolError(err)
		}
		if err := validatePositiveIDs(in.TagIDs, "tag_ids"); err != nil {
			return toolError(err)
		}
		if err := validateColor(in.SetColor, in.Color); err != nil {
			return toolError(err)
		}
		resolved, err := opts.Scope.ResolveCreate(projectID)
		if err != nil {
			return toolError(err)
		}
		in.ProjectID = float64(resolved)
		if res, stop := guardWrite(ctx, req, createTaskSummary(in), opts); stop {
			return res, nil, nil
		}
		desc, err := odoo.NormalizeDescription(in.Description, in.DescriptionFormat)
		if err != nil {
			return toolError(err)
		}
		if opts.Backup != nil {
			if err := opts.Backup.GuardBeforeCreate(ctx); err != nil {
				return toolError(err)
			}
		}
		id, err := client.CreateTask(ctx, odoo.CreateTaskValues{
			Name:         in.Name,
			ProjectID:    resolved,
			Description:  desc,
			StageID:      stageID,
			Priority:     in.Priority,
			DateDeadline: in.DateDeadline,
			UserIDs:      in.UserIDs,
			TagIDs:       in.TagIDs,
			SetColor:     in.SetColor,
			Color:        in.Color,
		})
		if err != nil {
			return toolError(err)
		}
		task, err := client.GetTask(ctx, id, false)
		if err != nil {
			return textResult(withScope(map[string]interface{}{"id": id}, opts.Scope, opts.SessionUser))
		}
		pid := projectIDFromRecord(task)
		uses, err := opts.kanban.projectUsesProjectKanban(ctx, pid)
		if err != nil {
			return toolError(err)
		}
		if err := enrichTaskAssignees(ctx, client, task); err != nil {
			return toolError(err)
		}
		if err := enrichTaskTags(ctx, client, task); err != nil {
			return toolError(err)
		}
		return textResult(withScope(enrichTask(task, uses), opts.Scope, opts.SessionUser))
	}
}

func handleUpdateTask(client OdooClient, opts Options) mcp.ToolHandlerFor[updateTaskInput, any] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in updateTaskInput) (*mcp.CallToolResult, any, error) {
		taskID, err := positiveInt(in.TaskID, "task_id")
		if err != nil {
			return toolError(err)
		}
		stageID, err := optionalPositiveID(in.StageID, "stage_id")
		if err != nil {
			return toolError(err)
		}
		if err := validatePositiveIDs(in.UserIDs, "user_ids"); err != nil {
			return toolError(err)
		}
		if err := validatePositiveIDs(in.TagIDs, "tag_ids"); err != nil {
			return toolError(err)
		}
		if err := validateColor(in.SetColor, in.Color); err != nil {
			return toolError(err)
		}

		uv := odoo.UpdateTaskValues{}
		changed := false
		if in.Name != "" {
			name := in.Name
			uv.Name = &name
			changed = true
		}
		if in.Description != "" || in.SetDescription {
			desc, err := odoo.NormalizeDescription(in.Description, in.DescriptionFormat)
			if err != nil {
				return toolError(err)
			}
			uv.Description = &desc
			changed = true
		}
		if stageID > 0 {
			s := stageID
			uv.StageID = &s
			changed = true
		}
		if in.Priority != "" {
			priority := in.Priority
			uv.Priority = &priority
			changed = true
		}
		if in.DateDeadline != "" || in.SetDateDeadline {
			deadline := in.DateDeadline
			uv.DateDeadline = &deadline
			changed = true
		}
		if in.SetUserIDs {
			uv.SetUserIDs = true
			uv.UserIDs = in.UserIDs
			changed = true
		}
		if in.SetTagIDs {
			uv.SetTagIDs = true
			uv.TagIDs = in.TagIDs
			changed = true
		}
		if in.SetColor {
			uv.SetColor = true
			uv.Color = in.Color
			changed = true
		}
		if in.SetActive {
			active := in.Active
			uv.Active = &active
			changed = true
		}
		if !changed {
			return toolError(fmt.Errorf("indica al menos un campo a actualizar"))
		}

		var preTask map[string]interface{}
		if opts.Scope.Bound() || opts.Backup != nil {
			includeDesc := opts.Backup != nil
			if opts.Scope.Bound() {
				// Comprobar el scope con una lectura ligera antes de traer la descripción.
				task, err := client.GetTask(ctx, taskID, false)
				if err != nil {
					return toolError(err)
				}
				if err := opts.Scope.CheckAccess(projectIDFromRecord(task)); err != nil {
					return toolError(err)
				}
				if includeDesc {
					preTask, err = client.GetTask(ctx, taskID, true)
					if err != nil {
						return toolError(fmt.Errorf("backup guard: %w", err))
					}
				} else {
					preTask = task
				}
			} else {
				preTask, err = client.GetTask(ctx, taskID, includeDesc)
				if err != nil {
					return toolError(fmt.Errorf("backup guard: %w", err))
				}
			}
		}
		if res, stop := guardWrite(ctx, req, updateTaskSummary(in), opts); stop {
			return res, nil, nil
		}
		if opts.Backup != nil {
			if err := opts.Backup.GuardBeforeUpdate(ctx, preTask); err != nil {
				return toolError(err)
			}
		}
		if err := client.UpdateTask(ctx, taskID, uv); err != nil {
			return toolError(err)
		}
		task, err := client.GetTask(ctx, taskID, false)
		if err != nil {
			return textResult(map[string]interface{}{"updated": true, "task_id": taskID})
		}
		pid := projectIDFromRecord(task)
		uses, err := opts.kanban.projectUsesProjectKanban(ctx, pid)
		if err != nil {
			return toolError(err)
		}
		if err := enrichTaskAssignees(ctx, client, task); err != nil {
			return toolError(err)
		}
		if err := enrichTaskTags(ctx, client, task); err != nil {
			return toolError(err)
		}
		return textResult(withScope(enrichTask(task, uses), opts.Scope, opts.SessionUser))
	}
}

func strictInt(v float64, name string) (int, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) || v != math.Trunc(v) || v > math.MaxInt32 || v < math.MinInt32 {
		return 0, fmt.Errorf("%s debe ser un número entero válido", name)
	}
	return int(v), nil
}

func nonNegativeInt(v float64, name string) (int, error) {
	n, err := strictInt(v, name)
	if err != nil {
		return 0, err
	}
	if n < 0 {
		return 0, fmt.Errorf("%s debe ser >= 0", name)
	}
	return n, nil
}

func positiveInt(v float64, name string) (int, error) {
	n, err := strictInt(v, name)
	if err != nil {
		return 0, err
	}
	if n <= 0 {
		return 0, fmt.Errorf("%s es obligatorio y debe ser un entero positivo", name)
	}
	return n, nil
}

func optionalPositiveID(v float64, name string) (int, error) {
	if v == 0 {
		return 0, nil
	}
	return positiveInt(v, name)
}

func validatePositiveIDs(ids []int, name string) error {
	for _, id := range ids {
		if id <= 0 {
			return fmt.Errorf("%s contiene un id inválido: %d", name, id)
		}
	}
	return nil
}

func validateColor(set bool, color int) error {
	if set && (color < 0 || color > 11) {
		return fmt.Errorf("color debe estar entre 0 y 11; valor: %d", color)
	}
	return nil
}

func dedupeRecordsByID(records []map[string]interface{}) []map[string]interface{} {
	seen := make(map[int]bool, len(records))
	out := make([]map[string]interface{}, 0, len(records))
	for _, r := range records {
		id := recordID(r)
		if id > 0 {
			if seen[id] {
				continue
			}
			seen[id] = true
		}
		out = append(out, r)
	}
	return out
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
