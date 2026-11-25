package odoo

import "testing"

func TestKanbanColumnPersonalStage(t *testing.T) {
	id, name, ok := KanbanColumn(map[string]interface{}{
		"stage_id":               false,
		"personal_stage_type_id": []interface{}{float64(9), "Bandeja de entrada"},
	})
	if !ok || id != 9 || name != "Bandeja de entrada" {
		t.Fatalf("got %d %q ok=%v", id, name, ok)
	}
}

func TestKanbanColumnFallbackStageID(t *testing.T) {
	id, name, ok := KanbanColumn(map[string]interface{}{
		"stage_id": []interface{}{float64(3), "Done"},
	})
	if !ok || id != 3 || name != "Done" {
		t.Fatalf("got %d %q ok=%v", id, name, ok)
	}
}