// Package scope implementa el binding de proyecto(s) de Odoo por workspace:
// el proceso del servidor se lanza con ODOO_PROJECT_IDS (desde el mcp.json del
// workspace) y a partir de ahí solo puede leer/escribir tareas de esos
// proyectos. Sin binding, el servidor es de solo lectura por defecto.
package scope

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Scope es el conjunto de proyectos permitidos en este workspace.
// Projects vacío = sin binding (solo lectura por defecto).
type Scope struct {
	projects []int
}

// FromEnv construye el Scope desde el entorno del proceso. Prioridad:
// ODOO_PROJECT_IDS (lista separada por comas) y como alias ODOO_PROJECT_ID
// (un solo valor).
func FromEnv() (Scope, error) {
	if v := os.Getenv("ODOO_PROJECT_IDS"); v != "" {
		return Parse(v)
	}
	if v := os.Getenv("ODOO_PROJECT_ID"); v != "" {
		return Parse(v)
	}
	return Scope{}, nil
}

// Parse interpreta una lista "42,43,57" (o "42"). Estricto: un valor vacío,
// no numérico, 0 o negativo es error de configuración — nunca debe degradar
// silenciosamente a un alcance más amplio.
func Parse(s string) (Scope, error) {
	var out []int
	seen := map[int]bool{}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return Scope{}, fmt.Errorf("ODOO_PROJECT_IDS: valor vacío en la lista %q", s)
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			return Scope{}, fmt.Errorf("ODOO_PROJECT_IDS: %q no es un id de proyecto válido", part)
		}
		if n <= 0 {
			return Scope{}, fmt.Errorf("ODOO_PROJECT_IDS: %d no es un id de proyecto válido", n)
		}
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	sort.Ints(out)
	return Scope{projects: out}, nil
}

// New crea un Scope directamente (para el wizard/tests).
func New(ids []int) (Scope, error) {
	ids2, err := Parse(joinInts(ids))
	if err != nil {
		return Scope{}, err
	}
	return ids2, nil
}

func joinInts(ids []int) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.Itoa(id)
	}
	return strings.Join(parts, ",")
}

// Bound informa si hay binding de proyecto en este workspace.
func (s Scope) Bound() bool { return len(s.projects) > 0 }

// IDs devuelve los proyectos enlazados (ordenados, únicos).
func (s Scope) IDs() []int {
	out := make([]int, len(s.projects))
	copy(out, s.projects)
	return out
}

// Allows informa si el proyecto id está enlazado.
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

// ResolveCreate valida el project_id de una creación y devuelve el proyecto a
// usar. Con un único proyecto enlazado puede inferirse; con varios es
// obligatorio explícito (el agente debe demostrar que sabe dónde escribe).
func (s Scope) ResolveCreate(projectID int) (int, error) {
	if !s.Bound() {
		return projectID, nil
	}
	switch len(s.projects) {
	case 1:
		bound := s.projects[0]
		if projectID != 0 && projectID != bound {
			return 0, fmt.Errorf("workspace enlazado al proyecto %d: no puedes crear tareas en el proyecto %d", bound, projectID)
		}
		return bound, nil
	default:
		if projectID == 0 {
			return 0, fmt.Errorf("workspace enlazado a varios proyectos %v: indica project_id explícitamente", s.projects)
		}
		if !s.Allows(projectID) {
			return 0, fmt.Errorf("proyecto %d no está enlazado en este workspace (enlazados: %v)", projectID, s.projects)
		}
		return projectID, nil
	}
}

// CheckAccess verifica que una tarea leída de Odoo pertenece a un proyecto
// enlazado (lectura y escritura de tareas concretas).
func (s Scope) CheckAccess(projectID int) error {
	if !s.Bound() {
		return nil
	}
	if !s.Allows(projectID) {
		return fmt.Errorf("la tarea pertenece al proyecto %d, fuera del alcance de este workspace (enlazados: %v)", projectID, s.projects)
	}
	return nil
}

// CheckListFilter valida el project_id explícito de un listado. Devuelve el
// projectID a usar (0 = sin filtro explícito) y error si es ilegítimo.
func (s Scope) CheckListFilter(projectID int) (int, error) {
	if projectID == 0 || !s.Bound() {
		return projectID, nil
	}
	if !s.Allows(projectID) {
		return 0, fmt.Errorf("proyecto %d no está enlazado en este workspace (enlazados: %v)", projectID, s.projects)
	}
	return projectID, nil
}

// Describe devuelve el alcance para incluirlo en las respuestas de las tools.
func (s Scope) Describe() map[string]interface{} {
	if !s.Bound() {
		return map[string]interface{}{"mode": "unbound"}
	}
	return map[string]interface{}{"mode": "bound", "projects": s.projects}
}
