package tools

import (
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestStructuredContentWrapsLists(t *testing.T) {
	projects := []map[string]interface{}{{"id": 1, "name": "A"}}
	out := structuredContent(projects)
	m, ok := out.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map, got %T", out)
	}
	items, ok := m["items"].([]map[string]interface{})
	if !ok || len(items) != 1 {
		t.Fatalf("expected items slice, got %#v", m["items"])
	}
}

func TestStructuredContentPassesThroughObjects(t *testing.T) {
	task := map[string]interface{}{"id": 42, "name": "Tarea"}
	out := structuredContent(task)
	m, ok := out.(map[string]interface{})
	if !ok || m["id"] != 42 {
		t.Fatalf("expected task map unchanged, got %#v", out)
	}
}

func TestDecisionFromResult(t *testing.T) {
	tests := []struct {
		name    string
		res     *mcp.ElicitResult
		wantErr bool
	}{
		{"nil", nil, true},
		{"decline", &mcp.ElicitResult{Action: "decline"}, true},
		{"cancel", &mcp.ElicitResult{Action: "cancel"}, true},
		{"accept sin content", &mcp.ElicitResult{Action: "accept"}, true},
		{"accept confirm string", &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": "true"}}, true},
		{"accept confirm true", &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}}, false},
		{"accept confirm false", &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": false}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := decisionFromResult(tt.res)
			if (err != nil) != tt.wantErr {
				t.Fatalf("decisionFromResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCreateTaskSummary(t *testing.T) {
	s := createTaskSummary(createTaskInput{
		Name:         "Revisar facturas",
		ProjectID:    7,
		DateDeadline: "2026-11-20",
		UserIDs:      []int{3, 4},
	})
	for _, want := range []string{"name: \"Revisar facturas\"", "project_id: 7", "date_deadline: 2026-11-20", "user_ids: [3 4]"} {
		if !strings.Contains(s, want) {
			t.Errorf("summary %q no contiene %q", s, want)
		}
	}
}

func TestUpdateTaskSummaryClearAssignees(t *testing.T) {
	s := updateTaskSummary(updateTaskInput{TaskID: 5, SetUserIDs: true, UserIDs: nil})
	if !strings.Contains(s, "quitar todos los asignados") {
		t.Errorf("summary %q debería mencionar quitar asignados", s)
	}
}

func TestUpdateTaskSummaryClearTags(t *testing.T) {
	s := updateTaskSummary(updateTaskInput{TaskID: 5, SetTagIDs: true})
	if !strings.Contains(s, "quitar todas las etiquetas") {
		t.Errorf("summary %q debería mencionar quitar etiquetas", s)
	}
}

func TestUpdateTaskSummaryArchivar(t *testing.T) {
	s := updateTaskSummary(updateTaskInput{TaskID: 12, Name: "Nuevo título", SetActive: true})
	for _, want := range []string{"tarea 12", "name: \"Nuevo título\"", "ARCHIVAR"} {
		if !strings.Contains(s, want) {
			t.Errorf("summary %q no contiene %q", s, want)
		}
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("hola"); got != "hola" {
		t.Errorf("truncate corta textos cortos: %q", got)
	}
	long := strings.Repeat("a", 250)
	got := truncate(long)
	if len([]rune(got)) > len([]rune("…"))+200 {
		t.Errorf("truncate no recorta: %d runes", len([]rune(got)))
	}
}
