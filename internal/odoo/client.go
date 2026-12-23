package odoo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	modelProject     = "project.project"
	modelTask        = "project.task"
	modelTaskStage   = "project.task.type"
	modelTaskTag     = "project.tags"
	modelUser        = "res.users"
	defaultTaskLimit = 50
	maxTaskLimit     = 200
)

var taskListFieldsLite = []string{
	"id", "name", "project_id", "stage_id", "personal_stage_type_id",
	"priority", "date_deadline", "user_ids", "tag_ids", "color", "active",
}

var taskListFields = append(append([]string{}, taskListFieldsLite...), "description")

var taskDetailFieldsLite = []string{
	"id", "name", "project_id", "stage_id", "personal_stage_type_id",
	"priority", "date_deadline", "user_ids", "tag_ids", "color", "active",
	"parent_id", "child_ids",
}

var taskDetailFields = append(append([]string{}, taskDetailFieldsLite...), "description")

func taskListFieldsFor(includeDescription bool) []string {
	if includeDescription {
		return taskListFields
	}
	return taskListFieldsLite
}

func taskDetailFieldsFor(includeDescription bool) []string {
	if includeDescription {
		return taskDetailFields
	}
	return taskDetailFieldsLite
}

// appendTaskTextSearch añade filtro OR name/description ilike (búsqueda en servidor, sin traer el HTML).
func appendTaskTextSearch(domain []interface{}, query string) []interface{} {
	q := strings.TrimSpace(query)
	if q == "" {
		return domain
	}
	like := "%" + q + "%"
	return append(domain,
		"|",
		[]interface{}{"name", "ilike", like},
		[]interface{}{"description", "ilike", like},
	)
}

// appendTaskTagFilter filtra por etiquetas (tag_ids). matchAll exige todas las etiquetas.
func appendTaskTagFilter(domain []interface{}, tagIDs []int, matchAll bool) []interface{} {
	if len(tagIDs) == 0 {
		return domain
	}
	if matchAll {
		for _, id := range tagIDs {
			domain = append(domain, []interface{}{"tag_ids", "in", []int{id}})
		}
		return domain
	}
	return append(domain, []interface{}{"tag_ids", "in", tagIDs})
}

// Client habla con la API JSON-RPC externa de Odoo (/jsonrpc).
type Client struct {
	baseURL    string
	database   string
	username   string
	password   string
	httpClient *http.Client

	mu  sync.Mutex
	uid int
}

func NewClient(baseURL, database, username, password string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		database:   database,
		username:   username,
		password:   password,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
}

type jsonRPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params"`
	ID      int         `json:"id"`
}

type callParams struct {
	Service string        `json:"service"`
	Method  string        `json:"method"`
	Args    []interface{} `json:"args"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *jsonRPCError   `json:"error"`
}

func (c *Client) authenticate(ctx context.Context) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.uid > 0 {
		return c.uid, nil
	}

	var uid int
	if err := c.call(ctx, "common", "authenticate", []interface{}{
		c.database, c.username, c.password, map[string]interface{}{},
	}, &uid); err != nil {
		return 0, err
	}
	if uid <= 0 {
		return 0, fmt.Errorf("autenticación Odoo fallida: credenciales o base de datos incorrectas")
	}
	c.uid = uid
	return uid, nil
}

func (c *Client) executeKW(ctx context.Context, model, method string, args []interface{}, kwargs map[string]interface{}) (json.RawMessage, error) {
	uid, err := c.authenticate(ctx)
	if err != nil {
		return nil, err
	}
	callArgs := []interface{}{c.database, uid, c.password, model, method, args}
	if kwargs != nil {
		callArgs = append(callArgs, kwargs)
	}
	var raw json.RawMessage
	if err := c.call(ctx, "object", "execute_kw", callArgs, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

func (c *Client) call(ctx context.Context, service, method string, args []interface{}, dest interface{}) error {
	reqBody := jsonRPCRequest{
		JSONRPC: "2.0",
		Method:  "call",
		Params: callParams{
			Service: service,
			Method:  method,
			Args:    args,
		},
		ID: 1,
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/jsonrpc", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("odoo http: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("odoo http %d: %s", resp.StatusCode, truncate(body, 512))
	}

	var rpcResp jsonRPCResponse
	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return fmt.Errorf("odoo jsonrpc decode: %w", err)
	}
	if rpcResp.Error != nil {
		return fmt.Errorf("odoo jsonrpc: %s (code %d)", rpcResp.Error.Message, rpcResp.Error.Code)
	}
	if dest == nil {
		return nil
	}
	if err := json.Unmarshal(rpcResp.Result, dest); err != nil {
		return fmt.Errorf("odoo result decode: %w", err)
	}
	return nil
}

func truncate(b []byte, n int) string {
	if len(b) <= n {
		return string(b)
	}
	return string(b[:n]) + "..."
}

// ListProjects devuelve proyectos visibles para el usuario. Si projectIDs no está
// vacío, filtra por esos IDs en el propio dominio de Odoo.
func (c *Client) ListProjects(ctx context.Context, limit int, projectIDs ...int) ([]map[string]interface{}, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > maxTaskLimit {
		limit = maxTaskLimit
	}
	domain := []interface{}{}
	if len(projectIDs) > 0 {
		domain = append(domain, []interface{}{"id", "in", projectIDs})
	}
	raw, err := c.executeKW(ctx, modelProject, "search_read", []interface{}{
		domain,
	}, map[string]interface{}{
		"fields": []string{"id", "name", "active", "user_id", "partner_id", "date_start", "date"},
		"limit":  limit,
		"order":  "name asc",
	})
	if err != nil {
		return nil, err
	}
	return decodeRecordList(raw)
}

// ListTasksParams filtra el listado de project.task.
type ListTasksParams struct {
	ProjectID          int
	ProjectIDs         []int // si ProjectID == 0, filtra por project_id in ProjectIDs
	Limit              int
	AssignedUserID     int // user_ids contiene este res.users
	OpenOnly           bool
	Search             string
	TagIDs             []int
	TagIDsMatchAll     bool
	IncludeDescription bool
}

// ListTasks lista tareas según ListTasksParams.
func (c *Client) ListTasks(ctx context.Context, p ListTasksParams) ([]map[string]interface{}, error) {
	limit := p.Limit
	if limit <= 0 {
		limit = defaultTaskLimit
	}
	if limit > maxTaskLimit {
		limit = maxTaskLimit
	}
	domain := []interface{}{}
	if p.ProjectID > 0 {
		domain = append(domain, []interface{}{"project_id", "=", p.ProjectID})
	} else if len(p.ProjectIDs) > 0 {
		domain = append(domain, []interface{}{"project_id", "in", p.ProjectIDs})
	}
	if p.AssignedUserID > 0 {
		domain = append(domain, []interface{}{"user_ids", "in", []int{p.AssignedUserID}})
	}
	if p.OpenOnly {
		domain = append(domain, []interface{}{"active", "=", true})
		domain = append(domain, "|")
		domain = append(domain, []interface{}{"stage_id.fold", "=", false})
		domain = append(domain, []interface{}{"personal_stage_type_id.fold", "=", false})
	}
	domain = appendTaskTextSearch(domain, p.Search)
	domain = appendTaskTagFilter(domain, p.TagIDs, p.TagIDsMatchAll)
	raw, err := c.executeKW(ctx, modelTask, "search_read", []interface{}{domain}, map[string]interface{}{
		"fields": taskListFieldsFor(p.IncludeDescription),
		"limit":  limit,
		"order":  "priority desc, id desc",
	})
	if err != nil {
		return nil, err
	}
	return decodeRecordList(raw)
}

// GetTask obtiene una tarea por ID. includeDescription false omite el campo Html (imágenes base64, etc.).
func (c *Client) GetTask(ctx context.Context, taskID int, includeDescription bool) (map[string]interface{}, error) {
	raw, err := c.executeKW(ctx, modelTask, "read", []interface{}{
		[]int{taskID},
	}, map[string]interface{}{
		"fields": taskDetailFieldsFor(includeDescription),
	})
	if err != nil {
		return nil, err
	}
	records, err := decodeRecordList(raw)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("tarea %d no encontrada", taskID)
	}
	return records[0], nil
}

// CreateTaskValues son los campos admitidos al crear una tarea.
type CreateTaskValues struct {
	Name         string `json:"name"`
	ProjectID    int    `json:"project_id"`
	Description  string `json:"description,omitempty"`
	StageID      int    `json:"stage_id,omitempty"`
	Priority     string `json:"priority,omitempty"`
	DateDeadline string `json:"date_deadline,omitempty"`
	UserIDs      []int  `json:"user_ids,omitempty"`
	TagIDs       []int  `json:"tag_ids,omitempty"`
	SetColor     bool   `json:"set_color,omitempty"`
	Color        int    `json:"color,omitempty"`
}

// CreateTask crea una tarea en project.task.
func (c *Client) CreateTask(ctx context.Context, v CreateTaskValues) (int, error) {
	if strings.TrimSpace(v.Name) == "" {
		return 0, fmt.Errorf("name es obligatorio")
	}
	if v.ProjectID <= 0 {
		return 0, fmt.Errorf("project_id es obligatorio")
	}
	vals := map[string]interface{}{
		"name":       strings.TrimSpace(v.Name),
		"project_id": v.ProjectID,
	}
	if v.Description != "" {
		vals["description"] = v.Description
	}
	if v.StageID > 0 {
		vals["personal_stage_type_id"] = v.StageID
		vals["stage_id"] = v.StageID
	}
	if v.Priority != "" {
		vals["priority"] = v.Priority
	}
	if v.DateDeadline != "" {
		vals["date_deadline"] = v.DateDeadline
	}
	// Sin user_ids explícitos Odoo suele autoasignar al usuario de la API; (5) deja la tarea sin asignados.
	vals["user_ids"] = [][]interface{}{odooMany2manySet(v.UserIDs)}
	if len(v.TagIDs) > 0 {
		vals["tag_ids"] = [][]interface{}{odooMany2manySet(v.TagIDs)}
	}
	if v.SetColor {
		vals["color"] = v.Color
	}

	var id int
	raw, err := c.executeKW(ctx, modelTask, "create", []interface{}{vals}, nil)
	if err != nil {
		return 0, err
	}
	if err := json.Unmarshal(raw, &id); err != nil {
		return 0, fmt.Errorf("create task id: %w", err)
	}
	return id, nil
}

// UpdateTaskValues son campos opcionales para write.
type UpdateTaskValues struct {
	Name         *string `json:"name,omitempty"`
	Description  *string `json:"description,omitempty"`
	StageID      *int    `json:"stage_id,omitempty"`
	Priority     *string `json:"priority,omitempty"`
	DateDeadline *string `json:"date_deadline,omitempty"`
	UserIDs      []int   `json:"user_ids,omitempty"`
	SetUserIDs   bool    `json:"set_user_ids,omitempty"`
	TagIDs       []int   `json:"tag_ids,omitempty"`
	SetTagIDs    bool    `json:"set_tag_ids,omitempty"`
	SetColor     bool    `json:"set_color,omitempty"`
	Color        int     `json:"color,omitempty"`
	Active       *bool   `json:"active,omitempty"`
}

// odooMany2manySet comando ORM: (6,0,ids) o (5) si ids vacío (desvincular todos).
func odooMany2manySet(ids []int) []interface{} {
	if len(ids) == 0 {
		return []interface{}{5}
	}
	return []interface{}{6, 0, ids}
}

// UpdateTask actualiza una tarea existente.
func (c *Client) UpdateTask(ctx context.Context, taskID int, v UpdateTaskValues) error {
	if taskID <= 0 {
		return fmt.Errorf("task_id inválido")
	}
	vals := map[string]interface{}{}
	if v.Name != nil {
		vals["name"] = strings.TrimSpace(*v.Name)
	}
	if v.Description != nil {
		vals["description"] = *v.Description
	}
	if v.StageID != nil {
		vals["stage_id"] = *v.StageID
		vals["personal_stage_type_id"] = *v.StageID
	}
	if v.Priority != nil {
		vals["priority"] = *v.Priority
	}
	if v.DateDeadline != nil {
		if *v.DateDeadline == "" {
			vals["date_deadline"] = false
		} else {
			vals["date_deadline"] = *v.DateDeadline
		}
	}
	if v.Active != nil {
		vals["active"] = *v.Active
	}
	if v.SetUserIDs {
		vals["user_ids"] = [][]interface{}{odooMany2manySet(v.UserIDs)}
	}
	if v.SetTagIDs {
		vals["tag_ids"] = [][]interface{}{odooMany2manySet(v.TagIDs)}
	}
	if v.SetColor {
		vals["color"] = v.Color
	}
	if len(vals) == 0 {
		return fmt.Errorf("indica al menos un campo a actualizar")
	}
	var ok bool
	raw, err := c.executeKW(ctx, modelTask, "write", []interface{}{
		[]int{taskID}, vals,
	}, nil)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, &ok); err != nil {
		return fmt.Errorf("write result: %w", err)
	}
	if !ok {
		return fmt.Errorf("odoo no aplicó cambios en la tarea %d", taskID)
	}
	return nil
}

// SearchTaskTimestamps lista id y write_date de todas las tareas de un proyecto (paginado).
func (c *Client) SearchTaskTimestamps(ctx context.Context, projectID int) ([]map[string]interface{}, error) {
	if projectID <= 0 {
		return nil, fmt.Errorf("project_id es obligatorio")
	}
	domain := []interface{}{[]interface{}{"project_id", "=", projectID}}
	var all []map[string]interface{}
	offset := 0
	for {
		raw, err := c.executeKW(ctx, modelTask, "search_read", []interface{}{domain}, map[string]interface{}{
			"fields":  []string{"id", "write_date", "active"},
			"limit":   maxTaskLimit,
			"offset":  offset,
			"order":   "id asc",
			"context": map[string]interface{}{"active_test": false},
		})
		if err != nil {
			return nil, err
		}
		batch, err := decodeRecordList(raw)
		if err != nil {
			return nil, err
		}
		all = append(all, batch...)
		if len(batch) < maxTaskLimit {
			break
		}
		offset += maxTaskLimit
	}
	return all, nil
}

// ReadTasks lee varias tareas por ID en una sola llamada.
func (c *Client) ReadTasks(ctx context.Context, ids []int, fields []string) ([]map[string]interface{}, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	if len(fields) == 0 {
		fields = []string{
			"id", "name", "description", "project_id", "stage_id", "personal_stage_type_id",
			"priority", "date_deadline", "user_ids", "active", "write_date",
		}
	}
	raw, err := c.executeKW(ctx, modelTask, "read", []interface{}{ids}, map[string]interface{}{
		"fields": fields,
	})
	if err != nil {
		return nil, err
	}
	return decodeRecordList(raw)
}

// ReadProject obtiene un proyecto por ID.
func (c *Client) ReadProject(ctx context.Context, projectID int) (map[string]interface{}, error) {
	raw, err := c.executeKW(ctx, modelProject, "read", []interface{}{
		[]int{projectID},
	}, map[string]interface{}{
		"fields": []string{"id", "name", "active", "user_id", "date_start", "date"},
	})
	if err != nil {
		return nil, err
	}
	records, err := decodeRecordList(raw)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("proyecto %d no encontrado", projectID)
	}
	return records[0], nil
}

// GetSessionUser devuelve el res.users de la sesión JSON-RPC (API key / usuario configurado).
func (c *Client) GetSessionUser(ctx context.Context) (map[string]interface{}, error) {
	uid, err := c.authenticate(ctx)
	if err != nil {
		return nil, err
	}
	name := ""
	if users, err := c.ReadUsers(ctx, []int{uid}); err == nil && len(users) > 0 {
		if n, ok := users[0]["name"].(string); ok {
			name = n
		}
	}
	return map[string]interface{}{
		"id":       uid,
		"name":     name,
		"username": c.username,
	}, nil
}

// ListUsers lista usuarios internos activos (res.users), opcionalmente por nombre.
func (c *Client) ListUsers(ctx context.Context, search string, limit int) ([]map[string]interface{}, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > maxTaskLimit {
		limit = maxTaskLimit
	}
	domain := []interface{}{
		[]interface{}{"active", "=", true},
		[]interface{}{"share", "=", false},
	}
	search = strings.TrimSpace(search)
	if search != "" {
		domain = append(domain, []interface{}{"name", "ilike", search})
	}
	raw, err := c.executeKW(ctx, modelUser, "search_read", []interface{}{domain}, map[string]interface{}{
		"fields": []string{"id", "name"},
		"limit":  limit,
		"order":  "name asc",
	})
	if err != nil {
		return nil, err
	}
	return decodeRecordList(raw)
}

// ReadUsers exporta id y nombre (sin email/login).
func (c *Client) ReadUsers(ctx context.Context, ids []int) ([]map[string]interface{}, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	raw, err := c.executeKW(ctx, modelUser, "read", []interface{}{ids}, map[string]interface{}{
		"fields": []string{"id", "name"},
	})
	if err != nil {
		return nil, err
	}
	return decodeRecordList(raw)
}

// ListTaskTags lista etiquetas de tarea (project.tags), solo lectura.
func (c *Client) ListTaskTags(ctx context.Context, search string, limit int) ([]map[string]interface{}, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > maxTaskLimit {
		limit = maxTaskLimit
	}
	domain := []interface{}{}
	search = strings.TrimSpace(search)
	if search != "" {
		domain = append(domain, []interface{}{"name", "ilike", search})
	}
	raw, err := c.executeKW(ctx, modelTaskTag, "search_read", []interface{}{domain}, map[string]interface{}{
		"fields": []string{"id", "name", "color"},
		"limit":  limit,
		"order":  "name asc",
	})
	if err != nil {
		return nil, err
	}
	return decodeRecordList(raw)
}

// ReadTaskTagsByIDs exporta etiquetas por ID (id, name, color).
func (c *Client) ReadTaskTagsByIDs(ctx context.Context, ids []int) ([]map[string]interface{}, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	raw, err := c.executeKW(ctx, modelTaskTag, "read", []interface{}{ids}, map[string]interface{}{
		"fields": []string{"id", "name", "color"},
	})
	if err != nil {
		return nil, err
	}
	return decodeRecordList(raw)
}

// ReadTaskStagesByIDs lee etapas kanban por ID.
func (c *Client) ReadTaskStagesByIDs(ctx context.Context, ids []int) ([]map[string]interface{}, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	raw, err := c.executeKW(ctx, modelTaskStage, "read", []interface{}{ids}, map[string]interface{}{
		"fields": []string{"id", "name", "sequence", "project_ids"},
	})
	if err != nil {
		return nil, err
	}
	return decodeRecordList(raw)
}

func (c *Client) ListTaskStages(ctx context.Context, projectID int) ([]map[string]interface{}, error) {
	domain := []interface{}{}
	if projectID > 0 {
		// Etapas del proyecto o compartidas (project_ids vacío), típico en kanban personal.
		domain = []interface{}{
			"|",
			[]interface{}{"project_ids", "=", false},
			[]interface{}{"project_ids", "in", []int{projectID}},
		}
	}
	raw, err := c.executeKW(ctx, modelTaskStage, "search_read", []interface{}{domain}, map[string]interface{}{
		"fields": []string{"id", "name", "sequence", "project_ids"},
		"order":  "sequence asc, id asc",
		"limit":  maxTaskLimit,
	})
	if err != nil {
		return nil, err
	}
	return decodeRecordList(raw)
}

func decodeRecordList(raw json.RawMessage) ([]map[string]interface{}, error) {
	var records []map[string]interface{}
	if err := json.Unmarshal(raw, &records); err != nil {
		return nil, err
	}
	return records, nil
}
