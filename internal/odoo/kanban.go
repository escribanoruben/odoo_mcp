package odoo

// KanbanColumn devuelve id y nombre de columna kanban visibles para el usuario.
// En Odoo reciente (vistas personales) suele estar en personal_stage_type_id;
// stage_id puede venir vacío (false) aunque la tarea tenga columna.
func KanbanColumn(record map[string]interface{}) (id int, name string, ok bool) {
	if id, name, ok = many2onePair(record["personal_stage_type_id"]); ok {
		return id, name, true
	}
	return many2onePair(record["stage_id"])
}

func many2onePair(v interface{}) (int, string, bool) {
	if v == nil || v == false {
		return 0, "", false
	}
	switch t := v.(type) {
	case []interface{}:
		if len(t) == 0 {
			return 0, "", false
		}
		id := 0
		switch n := t[0].(type) {
		case float64:
			id = int(n)
		case int:
			id = n
		default:
			return 0, "", false
		}
		name := ""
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