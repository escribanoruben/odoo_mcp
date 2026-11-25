package tools

import "testing"

func TestEnrichTaskKanban(t *testing.T) {
	out := enrichTask(map[string]interface{}{
		"id":                     float64(1),
		"stage_id":               false,
		"personal_stage_type_id": []interface{}{float64(9), "Bandeja de entrada"},
	})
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