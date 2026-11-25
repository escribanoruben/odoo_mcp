package tools

import "odoo_mcp/internal/odoo"

func enrichTask(task map[string]interface{}) map[string]interface{} {
	out := cloneMap(task)
	if id, name, ok := odoo.KanbanColumn(task); ok {
		out["kanban_column_id"] = id
		if name != "" {
			out["kanban_column_name"] = name
		}
	}
	return out
}

func enrichTasks(tasks []map[string]interface{}) []map[string]interface{} {
	out := make([]map[string]interface{}, len(tasks))
	for i, t := range tasks {
		out[i] = enrichTask(t)
	}
	return out
}