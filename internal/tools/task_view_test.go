package tools

import "testing"

func TestEnrichTaskKanbanDiverge(t *testing.T) {
	out := enrichTask(map[string]interface{}{
		"id":                     float64(1),
		"personal_stage_type_id": []interface{}{float64(9), "Bandeja de entrada"},
		"stage_id":               []interface{}{float64(10), "Hoy"},
	}, false)
	if out["kanban_stages_diverge"] != true {
		t.Fatal("expected diverge flag")
	}
	if out["kanban_column_source"] != "personal" {
		t.Fatalf("source: %#v", out["kanban_column_source"])
	}
}

func TestEnrichTaskKanbanOnlyPersonal(t *testing.T) {
	out := enrichTask(map[string]interface{}{
		"id":                     float64(1),
		"stage_id":               false,
		"personal_stage_type_id": []interface{}{float64(9), "Bandeja de entrada"},
	}, false)
	switch id := out["kanban_column_id"].(type) {
	case int:
		if id != 9 {
			t.Fatalf("kanban_column_id: %d", id)
		}
	case float64:
		if int(id) != 9 {
			t.Fatalf("kanban_column_id: %v", id)
		}
	default:
		t.Fatalf("kanban_column_id type: %#v", out["kanban_column_id"])
	}
	if out["kanban_column_name"] != "Bandeja de entrada" {
		t.Fatalf("name: %#v", out["kanban_column_name"])
	}
}
