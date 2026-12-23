// Package scope limita el MCP a uno o varios proyectos de Odoo cuando el workspace
// define ODOO_PROJECT_IDS (env; un id o lista) o project_ids en TOML.
// Sin binding, no hay restricción.
package scope

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Scope es el conjunto de proyectos permitidos en este proceso MCP.
type Scope struct {
	projects []int
}

// New construye el alcance a partir de ids (vacío = sin límite).
func New(ids []int) (Scope, error) {
	if len(ids) == 0 {
		return Scope{}, nil
	}
	return Parse(joinInts(ids))
}

// Parse interpreta "42" o "42,57,10".
func Parse(s string) (Scope, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Scope{}, nil
	}
	var out []int
	seen := map[int]bool{}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return Scope{}, fmt.Errorf("ODOO_PROJECT_IDS: valor vacío en la lista %q", s)
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			return Scope{}, fmt.Errorf("ODOO_PROJECT_IDS: %q no es un id válido", part)
		}
		if n <= 0 {
			return Scope{}, fmt.Errorf("ODOO_PROJECT_IDS: %d no es un id válido", n)
		}
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	sort.Ints(out)
	return Scope{projects: out}, nil
}

func joinInts(ids []int) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.Itoa(id)
	}
	return strings.Join(parts, ",")
}

// Bound indica si hay proyectos enlazados.
func (s Scope) Bound() bool { return len(s.projects) > 0 }

// IDs devuelve los proyectos enlazados.
func (s Scope) IDs() []int {
	out := make([]int, len(s.projects))
	copy(out, s.projects)
	return out
}

// Allows indica si el proyecto está en el alcance.
func (s Scope) Allows(id int) bool {
	if !s.Bound() {
		return true
	}
	for _, p := range s.projects {
		if p == id {
			return true
		}
	}
	return false
}

// ResolveCreate valida o infiere project_id en create_task.
func (s Scope) ResolveCreate(projectID int) (int, error) {
	if !s.Bound() {
		return projectID, nil
	}
	switch len(s.projects) {
	case 1:
		bound := s.projects[0]
		if projectID != 0 && projectID != bound {
			return 0, fmt.Errorf("workspace enlazado al proyecto %d: no puedes crear en el proyecto %d", bound, projectID)
		}
		return bound, nil
	default:
		if projectID == 0 {
			return 0, fmt.Errorf("workspace enlazado a varios proyectos %v: indica project_id", s.projects)
		}
		if !s.Allows(projectID) {
			return 0, fmt.Errorf("proyecto %d no permitido (enlazados: %v)", projectID, s.projects)
		}
		return projectID, nil
	}
}

// CheckAccess valida una tarea existente.
func (s Scope) CheckAccess(projectID int) error {
	if !s.Bound() {
		return nil
	}
	if !s.Allows(projectID) {
		return fmt.Errorf("proyecto %d fuera del alcance (enlazados: %v)", projectID, s.projects)
	}
	return nil
}

// CheckListFilter valida el filtro explícito; con un solo proyecto y filtro 0 devuelve ese id.
func (s Scope) CheckListFilter(projectID int) (int, error) {
	if projectID == 0 || !s.Bound() {
		if projectID == 0 && s.Bound() && len(s.projects) == 1 {
			return s.projects[0], nil
		}
		return projectID, nil
	}
	if !s.Allows(projectID) {
		return 0, fmt.Errorf("proyecto %d no permitido (enlazados: %v)", projectID, s.projects)
	}
	return projectID, nil
}

// Describe resume el alcance en respuestas MCP.
func (s Scope) Describe() map[string]interface{} {
	if !s.Bound() {
		return map[string]interface{}{"mode": "unbound"}
	}
	return map[string]interface{}{"mode": "bound", "project_ids": s.projects}
}
