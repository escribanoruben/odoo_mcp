package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"odoo_mcp/internal/backup"
	"odoo_mcp/internal/odoo"
	"odoo_mcp/internal/scope"
)

type auditClient struct {
	projectsCalls [][]int
	listTasks     *odoo.ListTasksParams
	getTaskCalls  []bool
	tasks         map[int]map[string]interface{}
	updateVals    []odoo.UpdateTaskValues
	stages        map[int][]map[string]interface{}
	stageCalls    []int
}

func (c *auditClient) ListProjects(ctx context.Context, limit int, projectIDs ...int) ([]map[string]interface{}, error) {
	ids := append([]int(nil), projectIDs...)
	c.projectsCalls = append(c.projectsCalls, ids)
	return []map[string]interface{}{
		{"id": float64(42), "name": "P42"},
		{"id": float64(57), "name": "P57"},
		{"id": float64(99), "name": "P99"},
	}, nil
}

func (c *auditClient) ListTasks(ctx context.Context, p odoo.ListTasksParams) ([]map[string]interface{}, error) {
	cp := p
	cp.ProjectIDs = append([]int(nil), p.ProjectIDs...)
	cp.TagIDs = append([]int(nil), p.TagIDs...)
	c.listTasks = &cp
	return nil, nil
}

func (c *auditClient) GetTask(ctx context.Context, taskID int, includeDescription bool) (map[string]interface{}, error) {
	c.getTaskCalls = append(c.getTaskCalls, includeDescription)
	task, ok := c.tasks[taskID]
	if !ok {
		return nil, fmt.Errorf("tarea %d no encontrada", taskID)
	}
	out := cloneMap(task)
	if includeDescription {
		out["description"] = "<p>old description</p>"
	}
	return out, nil
}

func (c *auditClient) CreateTask(ctx context.Context, v odoo.CreateTaskValues) (int, error) {
	return 1, nil
}

func (c *auditClient) UpdateTask(ctx context.Context, taskID int, v odoo.UpdateTaskValues) error {
	c.updateVals = append(c.updateVals, v)
	return nil
}

func (c *auditClient) ListTaskStages(ctx context.Context, projectID int) ([]map[string]interface{}, error) {
	c.stageCalls = append(c.stageCalls, projectID)
	return c.stages[projectID], nil
}

func (c *auditClient) GetSessionUser(ctx context.Context) (map[string]interface{}, error) {
	return map[string]interface{}{"id": float64(7), "name": "Test"}, nil
}

func (c *auditClient) ListUsers(ctx context.Context, search string, limit int) ([]map[string]interface{}, error) {
	return nil, nil
}

func (c *auditClient) ReadUsers(ctx context.Context, ids []int) ([]map[string]interface{}, error) {
	return nil, nil
}

func (c *auditClient) ListTaskTags(ctx context.Context, search string, limit int) ([]map[string]interface{}, error) {
	return nil, nil
}

func (c *auditClient) ReadTaskTagsByIDs(ctx context.Context, ids []int) ([]map[string]interface{}, error) {
	return nil, nil
}

func testScope(t *testing.T, ids ...int) scope.Scope {
	t.Helper()
	sc, err := scope.New(ids)
	if err != nil {
		t.Fatal(err)
	}
	return sc
}

func makeOpts(client OdooClient, sc scope.Scope, allowUnconfirmed bool, svc BackupService) Options {
	return Options{
		Scope:            sc,
		AllowUnconfirmed: allowUnconfirmed,
		Backup:           svc,
		kanban:           newKanbanContext(client),
	}
}

func needRequest() *mcp.CallToolRequest {
	return &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{}}
}

func TestListTasksPassesScopeProjectIDs(t *testing.T) {
	client := &auditClient{}
	opts := makeOpts(client, testScope(t, 42, 57), false, nil)
	_, _, err := handleListTasks(client, opts)(context.Background(), nil, listTasksInput{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if client.listTasks == nil {
		t.Fatal("no se llamó a ListTasks")
	}
	if client.listTasks.ProjectID != 0 {
		t.Fatalf("ProjectID = %d, want 0", client.listTasks.ProjectID)
	}
	if !reflect.DeepEqual(client.listTasks.ProjectIDs, []int{42, 57}) {
		t.Fatalf("ProjectIDs = %v", client.listTasks.ProjectIDs)
	}
	if client.listTasks.Limit != 10 {
		t.Fatalf("Limit = %d", client.listTasks.Limit)
	}
}

func TestListProjectsPassesScopeProjectIDs(t *testing.T) {
	client := &auditClient{}
	opts := makeOpts(client, testScope(t, 42, 57), false, nil)
	res, structured, err := handleListProjects(client, opts)(context.Background(), nil, listProjectsInput{})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("resultado con error: %+v", res.Content)
	}
	if len(client.projectsCalls) != 1 || !reflect.DeepEqual(client.projectsCalls[0], []int{42, 57}) {
		t.Fatalf("llamadas ListProjects = %v", client.projectsCalls)
	}
	payload, ok := structured.(map[string]interface{})
	if !ok {
		t.Fatalf("structured = %#v", structured)
	}
	items := payload["items"].([]map[string]interface{})
	if len(items) != 2 {
		t.Fatalf("items = %#v", items)
	}
}

func TestListStagesDeduplicatesSharedStages(t *testing.T) {
	client := &auditClient{stages: map[int][]map[string]interface{}{
		42: {
			{"id": float64(5), "name": "Shared"},
			{"id": float64(6), "name": "Only42"},
		},
		57: {
			{"id": float64(5), "name": "Shared"},
			{"id": float64(7), "name": "Only57"},
		},
	}}
	opts := makeOpts(client, testScope(t, 42, 57), false, nil)
	_, structured, err := handleListStages(client, opts)(context.Background(), nil, listStagesInput{})
	if err != nil {
		t.Fatal(err)
	}
	payload := structured.(map[string]interface{})
	items := payload["items"].([]map[string]interface{})
	if len(items) != 3 {
		t.Fatalf("etapas = %#v, se esperaban 3 sin duplicados", items)
	}
	seen := map[int]bool{}
	for _, it := range items {
		id := int(it["id"].(float64))
		if seen[id] {
			t.Fatalf("etapa duplicada %d", id)
		}
		seen[id] = true
	}
}

func TestGetTaskChecksScopeBeforeLoadingDescription(t *testing.T) {
	client := &auditClient{tasks: map[int]map[string]interface{}{
		99: {"id": float64(99), "project_id": []interface{}{float64(99), "P99"}},
	}}
	opts := makeOpts(client, testScope(t, 42), false, nil)
	res, _, err := handleGetTask(client, opts)(context.Background(), nil, getTaskInput{TaskID: 99, IncludeDescription: true})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError {
		t.Fatal("esperaba error de scope")
	}
	if !reflect.DeepEqual(client.getTaskCalls, []bool{false}) {
		t.Fatalf("GetTask llamadas = %v, no debió pedir descripción", client.getTaskCalls)
	}
}

func TestUpdateTaskCanClearDescriptionAndDeadline(t *testing.T) {
	client := &auditClient{tasks: map[int]map[string]interface{}{
		42: {"id": float64(42), "project_id": []interface{}{float64(1), "P1"}},
	}}
	opts := makeOpts(client, scope.Scope{}, true, nil)
	res, _, err := handleUpdateTask(client, opts)(context.Background(), needRequest(), updateTaskInput{
		TaskID:          42,
		SetDescription:  true,
		Description:     "",
		SetDateDeadline: true,
		DateDeadline:    "",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("resultado con error: %+v", res.Content)
	}
	if len(client.updateVals) != 1 {
		t.Fatalf("UpdateTask llamadas = %d", len(client.updateVals))
	}
	uv := client.updateVals[0]
	if uv.Description == nil || *uv.Description != "" {
		t.Fatalf("Description = %#v, se esperaba puntero a cadena vacía", uv.Description)
	}
	if uv.DateDeadline == nil || *uv.DateDeadline != "" {
		t.Fatalf("DateDeadline = %#v, se esperaba puntero a cadena vacía", uv.DateDeadline)
	}
}

func TestUpdateTaskWithoutFieldsFailsBeforeWrite(t *testing.T) {
	client := &auditClient{tasks: map[int]map[string]interface{}{
		42: {"id": float64(42), "project_id": []interface{}{float64(1), "P1"}},
	}}
	opts := makeOpts(client, scope.Scope{}, false, nil)
	res, _, err := handleUpdateTask(client, opts)(context.Background(), needRequest(), updateTaskInput{TaskID: 42})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError {
		t.Fatal("esperaba error de validación")
	}
	if len(client.updateVals) != 0 {
		t.Fatalf("no debió escribir: %d llamadas", len(client.updateVals))
	}
	text := res.Content[0].(*mcp.TextContent).Text
	if !strings.Contains(text, "al menos un campo") {
		t.Fatalf("texto inesperado: %q", text)
	}
}

func TestDecimalTaskIDRejected(t *testing.T) {
	client := &auditClient{}
	opts := makeOpts(client, scope.Scope{}, false, nil)
	res, _, err := handleGetTask(client, opts)(context.Background(), nil, getTaskInput{TaskID: 5.9})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError {
		t.Fatal("esperaba error por task_id decimal")
	}
	if len(client.getTaskCalls) != 0 {
		t.Fatalf("no debió consultar Odoo: %v", client.getTaskCalls)
	}
}

type capturingBackup struct {
	guardTask map[string]interface{}
}

func (b *capturingBackup) GuardBeforeCreate(ctx context.Context) error { return nil }
func (b *capturingBackup) GuardBeforeUpdate(ctx context.Context, task map[string]interface{}) error {
	b.guardTask = task
	return nil
}
func (b *capturingBackup) CreateSnapshot(ctx context.Context) (*backup.CreateResult, error) {
	return nil, nil
}
func (b *capturingBackup) ListSnapshots() ([]backup.SnapshotInfo, error) { return nil, nil }
func (b *capturingBackup) GetTask(projectID, taskID int, commit string) (map[string]interface{}, error) {
	return nil, nil
}

func TestUpdateTaskGuardReceivesFullTask(t *testing.T) {
	client := &auditClient{tasks: map[int]map[string]interface{}{
		42: {"id": float64(42), "project_id": []interface{}{float64(1), "P1"}},
	}}
	bk := &capturingBackup{}
	opts := makeOpts(client, scope.Scope{}, true, bk)
	res, _, err := handleUpdateTask(client, opts)(context.Background(), needRequest(), updateTaskInput{
		TaskID:   42,
		SetColor: true,
		Color:    3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("resultado con error: %+v", res.Content)
	}
	if bk.guardTask == nil || bk.guardTask["description"] != "<p>old description</p>" {
		t.Fatalf("guard no recibió descripción completa: %#v", bk.guardTask)
	}
	if !reflect.DeepEqual(client.getTaskCalls, []bool{true, false}) {
		t.Fatalf("GetTask llamadas = %v", client.getTaskCalls)
	}
}

func TestListTasksValidation(t *testing.T) {
	client := &auditClient{}
	opts := makeOpts(client, scope.Scope{}, false, nil)
	cases := []listTasksInput{
		{ProjectID: 1.5},
		{Limit: -1},
		{AssignedUserID: 2.5},
		{TagIDs: []int{0}},
	}
	for _, in := range cases {
		res, _, err := handleListTasks(client, opts)(context.Background(), nil, in)
		if err != nil {
			t.Fatal(err)
		}
		if !res.IsError {
			t.Fatalf("esperaba error para %+v", in)
		}
	}
	if client.listTasks != nil {
		t.Fatal("no debió llamar a ListTasks con inputs inválidos")
	}
}

func TestStructuredResultRoundTrip(t *testing.T) {
	client := &auditClient{}
	opts := makeOpts(client, scope.Scope{}, false, nil)
	res, _, err := handleListProjects(client, opts)(context.Background(), nil, listProjectsInput{})
	if err != nil {
		t.Fatal(err)
	}
	var decoded []map[string]interface{}
	if err := json.Unmarshal([]byte(res.Content[0].(*mcp.TextContent).Text), &decoded); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if len(decoded) != 3 {
		t.Fatalf("proyectos decodificados = %d", len(decoded))
	}
}
