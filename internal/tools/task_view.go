package tools

import "odoo_mcp/internal/odoo"

func enrichTask(task map[string]interface{}, projectUsesProjectKanban bool) map[string]interface{} {
	out := cloneMap(task)

	pid, pname, hasPersonal := odoo.StagePair(task["personal_stage_type_id"])
	sid, sname, hasProject := odoo.StagePair(task["stage_id"])

	if hasPersonal {
		out["personal_stage_name"] = pname
		out["personal_stage_id"] = pid
	}
	if hasProject {
		out["project_stage_name"] = sname
		out["project_stage_id"] = sid
	}

	colID, colName, source, ok := odoo.KanbanColumn(task, projectUsesProjectKanban)
	if ok {
		out["kanban_column_id"] = colID
		if colName != "" {
			out["kanban_column_name"] = colName
		}
		out["kanban_column_source"] = source
	}

	if hasPersonal && hasProject && pid != sid {
		out["kanban_stages_diverge"] = true
		if projectUsesProjectKanban {
			out["kanban_note"] = "personal_stage_type_id y stage_id difieren; en este proyecto manda stage_id (kanban del proyecto)."
		} else {
			out["kanban_note"] = "personal_stage_type_id y stage_id difieren; en este proyecto manda personal_stage_type_id (Mis tareas). stage_id de proyecto puede ser residual."
		}
	} else if !projectUsesProjectKanban && hasPersonal {
		out["kanban_note"] = "Proyecto sin columnas kanban propias; la columna es personal_stage_type_id (compartida entre proyectos)."
	}

	return out
}

func enrichTasks(tasks []map[string]interface{}, usesByProject map[int]bool) []map[string]interface{} {
	out := make([]map[string]interface{}, len(tasks))
	for i, t := range tasks {
		pid := projectIDFromRecord(t)
		out[i] = enrichTask(t, usesByProject[pid])
	}
	return out
}
