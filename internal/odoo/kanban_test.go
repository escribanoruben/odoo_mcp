package odoo

import "testing"

func TestKanbanColumnPersonalStage(t *testing.T) {
	id, name, source, ok := KanbanColumn(map[string]interface{}{
		"stage_id":               false,
		"personal_stage_type_id": []interface{}{float64(9), "Bandeja de entrada"},
	}, false)
	if !ok || id != 9 || name != "Bandeja de entrada" || source != "personal" {
		t.Fatalf("got %d %q %q ok=%v", id, name, source, ok)
	}
}

func TestKanbanColumnFallbackStageID(t *testing.T) {
	id, name, source, ok := KanbanColumn(map[string]interface{}{
		"stage_id": []interface{}{float64(3), "Done"},
	}, false)
	if !ok || id != 3 || name != "Done" || source != "project" {
		t.Fatalf("got %d %q %q ok=%v", id, name, source, ok)
	}
}

func TestKanbanColumnProjectKanbanPrefersStage(t *testing.T) {
	id, name, source, ok := KanbanColumn(map[string]interface{}{
		"stage_id":               []interface{}{float64(17), "TODO"},
		"personal_stage_type_id": []interface{}{float64(9), "Bandeja de entrada"},
	}, true)
	if !ok || id != 17 || name != "TODO" || source != "project" {
		t.Fatalf("got %d %q %q ok=%v", id, name, source, ok)
	}
}
