package tools

import (
	"testing"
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
