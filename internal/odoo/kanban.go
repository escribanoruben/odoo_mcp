package odoo

// KanbanColumn devuelve id y nombre de la columna kanban “efectiva” para el registro.
// Si projectUsesProjectKanban es true (etapas ligadas al proyecto), prioriza stage_id.
// Si el proyecto no define etapas propias (vista “Mis tareas”), prioriza personal_stage_type_id.
func KanbanColumn(record map[string]interface{}, projectUsesProjectKanban bool) (id int, name string, source string, ok bool) {
	pid, pname, hasPersonal := StagePair(record["personal_stage_type_id"])
	sid, sname, hasProject := StagePair(record["stage_id"])

	if projectUsesProjectKanban {
		if hasProject {
			return sid, sname, "project", true
		}
		if hasPersonal {
			return pid, pname, "personal", true
		}
		return 0, "", "", false
	}
	if hasPersonal {
		return pid, pname, "personal", true
	}
	if hasProject {
		return sid, sname, "project", true
	}
	return 0, "", "", false
}

// KanbanColumnLegacy sin contexto de proyecto (prioriza personal).
func KanbanColumnLegacy(record map[string]interface{}) (id int, name string, ok bool) {
	id, name, _, ok = KanbanColumn(record, false)
	return id, name, ok
}

// StagePair interpreta un many2one Odoo ([id, name] o false).
func StagePair(v interface{}) (id int, name string, ok bool) {
	if v == nil || v == false {
		return 0, "", false
	}
	switch t := v.(type) {
	case []interface{}:
		if len(t) == 0 {
			return 0, "", false
		}
		id = intFromAny(t[0])
		if len(t) > 1 {
			if s, ok := t[1].(string); ok {
				name = s
			}
		}
		return id, name, id > 0
	case float64:
		return int(t), "", int(t) > 0
	}
	return 0, "", false
}

// StageLinkedToProject indica si la etapa pertenece al kanban del proyecto (no solo compartida).
func StageLinkedToProject(stage map[string]interface{}, projectID int) bool {
	if projectID <= 0 {
		return false
	}
	raw, ok := stage["project_ids"].([]interface{})
	if !ok || len(raw) == 0 {
		return false
	}
	for _, x := range raw {
		if intFromAny(x) == projectID {
			return true
		}
	}
	return false
}

// ProjectUsesProjectKanban true si el proyecto tiene columnas propias en project.task.type.
func ProjectUsesProjectKanban(stages []map[string]interface{}, projectID int) bool {
	for _, st := range stages {
		if StageLinkedToProject(st, projectID) {
			return true
		}
	}
	return false
}

func intFromAny(v interface{}) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	}
	return 0
}
