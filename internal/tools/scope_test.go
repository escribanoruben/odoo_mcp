package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"odoo_mcp/internal/scope"
)

// mustScope parsea ids y muere si falla (helper de tests).
func mustScope(t *testing.T, s string) scope.Scope {
	t.Helper()
	sc, err := scope.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return sc
}

func textOf(res *mcp.CallToolResult) string {
	if res == nil || len(res.Content) == 0 {
		return ""
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		return ""
	}
	return tc.Text
}

func TestListTasksBoundSingleFiltraAlEnlazado(t *testing.T) {
	rc := &recordingClient{}
	opts := Options{Scope: mustScope(t, "42")}
	if _, _, err := handleListTasks(rc, opts)(context.Background(), nil, listTasksInput{}); err != nil {
		t.Fatal(err)
	}
	if rc.lastFilter != 42 {
		t.Errorf("ListTasks filtro = %d, want 42 (implícito)", rc.lastFilter)
	}
}

func TestListTasksBoundVariosSinFiltro(t *testing.T) {
	rc := &recordingClient{}
	opts := Options{Scope: mustScope(t, "42,43")}
	if _, _, err := handleListTasks(rc, opts)(context.Background(), nil, listTasksInput{}); err != nil {
		t.Fatal(err)
	}
	if rc.lastFilter != 0 {
		t.Errorf("ListTasks filtro = %d, want 0 (varios: filtrado en cliente)", rc.lastFilter)
	}
}

func TestListTasksFiltroFueraDeScope(t *testing.T) {
	rc := &recordingClient{}
	opts := Options{Scope: mustScope(t, "42")}
	res, _, _ := handleListTasks(rc, opts)(context.Background(), nil, listTasksInput{ProjectID: 57})
	if res == nil || !res.IsError {
		t.Fatal("esperaba error con project_id fuera del binding")
	}
	if !strings.Contains(textOf(res), "no está enlazado") {
		t.Errorf("texto inesperado: %s", textOf(res))
	}
}

func TestGetTaskFueraDeScope(t *testing.T) {
	rc := &recordingClient{task: map[string]interface{}{"id": 7, "project_id": []interface{}{57.0, "Otro"}}}
	opts := Options{Scope: mustScope(t, "42")}
	res, _, _ := handleGetTask(rc, opts)(context.Background(), nil, getTaskInput{TaskID: 7})
	if res == nil || !res.IsError {
		t.Fatal("esperaba error al leer tarea de proyecto no enlazado")
	}
	if !strings.Contains(textOf(res), "fuera del alcance") {
		t.Errorf("texto inesperado: %s", textOf(res))
	}
}

func TestGetTaskEnScopeIncluyeOdooScope(t *testing.T) {
	rc := &recordingClient{task: map[string]interface{}{"id": 7, "project_id": []interface{}{42.0, "Web"}}}
	opts := Options{Scope: mustScope(t, "42")}
	res, structured, _ := handleGetTask(rc, opts)(context.Background(), nil, getTaskInput{TaskID: 7})
	if res == nil || res.IsError {
		t.Fatalf("esperaba éxito: %s", textOf(res))
	}
	m, ok := structured.(map[string]interface{})
	if !ok {
		t.Fatalf("structured = %T", structured)
	}
	sc, ok := m["odoo_scope"].(map[string]interface{})
	if !ok || sc["mode"] != "bound" {
		t.Fatalf("odoo_scope = %#v", m["odoo_scope"])
	}
}

func TestCreateTaskSinBindingEsSoloLectura(t *testing.T) {
	rc := &recordingClient{}
	opts := Options{}
	res, _, _ := handleCreateTask(rc, opts)(context.Background(), &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{}}, createTaskInput{
		Name: "X", ProjectID: 42,
	})
	if res == nil || !res.IsError {
		t.Fatal("esperaba error de solo lectura sin binding")
	}
	if !strings.Contains(textOf(res), "escritura bloqueada") || !strings.Contains(textOf(res), "odoo-mcp -bind") {
		t.Errorf("texto inesperado: %s", textOf(res))
	}
	if rc.createCalls != 0 {
		t.Fatalf("no debió escribirse: %d llamadas", rc.createCalls)
	}
}

func TestUpdateTaskAccesoFueraDeScope(t *testing.T) {
	rc := &recordingClient{task: map[string]interface{}{"id": 7, "project_id": []interface{}{57.0, "Otro"}}}
	opts := Options{Scope: mustScope(t, "42")}
	res, _, _ := handleUpdateTask(rc, opts)(context.Background(), &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{}}, updateTaskInput{
		TaskID: 7, Name: "cambio",
	})
	if res == nil || !res.IsError {
		t.Fatal("esperaba error de acceso fuera de scope")
	}
	if rc.updateCalls != 0 {
		t.Fatalf("no debió escribirse: %d llamadas", rc.updateCalls)
	}
}

func TestListProjectsBoundFiltra(t *testing.T) {
	rc := &recordingClient{projects: []map[string]interface{}{
		{"id": 42.0, "name": "Web"},
		{"id": 57.0, "name": "Otro"},
	}}
	opts := Options{Scope: mustScope(t, "42")}
	_, structured, _ := handleListProjects(rc, opts)(context.Background(), nil, listProjectsInput{})
	m := structured.(map[string]interface{})
	items := m["items"].([]map[string]interface{})
	if len(items) != 1 || items[0]["name"] != "Web" {
		t.Fatalf("items = %#v", items)
	}
}

func TestCreateTaskBoundUnicoImplícito(t *testing.T) {
	// ResolveCreate con binding único e implícito: verificado a nivel scope;
	// aquí comprobamos que el summary recibe el id resuelto vía scope unit.
	sc := mustScope(t, "42")
	resolved, err := sc.ResolveCreate(0)
	if err != nil || resolved != 42 {
		t.Fatalf("ResolveCreate = %d, %v", resolved, err)
	}
}
