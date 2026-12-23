## Purpose

Asegurar que el scope de proyectos configurado para un workspace (`ODOO_PROJECT_IDS` o `server.project_ids`) se aplica en las consultas a Odoo y en todos los listados, sin depender de filtrados posteriores que alteren límites o expongan datos fuera de alcance.

## ADDED Requirements

### Requirement: Filtrado de tareas por scope en Odoo
Cuando el scope tenga uno o varios proyectos, `list_tasks` SHALL incluir en el dominio enviado a Odoo un filtro `project_id in [...]` con los IDs permitidos cuando la llamada no especifique un `project_id` concreto. El sistema MUST NOT consultar tareas de proyectos fuera del scope ni aplicar el `limit` antes de filtrar por scope.

#### Scenario: Scope de varios proyectos sin filtro explícito
- **WHEN** el workspace está enlazado a los proyectos 42 y 57 y el cliente llama `list_tasks` sin `project_id`
- **THEN** el dominio enviado a Odoo SHALL filtrar por `project_id in [42, 57]`
- **AND** el límite SHALL aplicarse sobre tareas dentro del scope

#### Scenario: Filtro explícito fuera de scope
- **WHEN** el workspace está enlazado a 42 y 57 y el cliente envía `project_id: 99`
- **THEN** la llamada MUST devolver error de scope sin consultar Odoo

### Requirement: Filtrado de proyectos por scope en Odoo
Cuando el scope esté enlazado a proyectos, `list_projects` SHALL incluir en el dominio de Odoo un filtro `id in [...]` con los IDs permitidos. El sistema MUST NOT pedir todos los proyectos y recortar después el resultado.

#### Scenario: Listado de proyectos con scope
- **WHEN** el workspace está enlazado a los proyectos 42 y 57 y el cliente llama `list_projects`
- **THEN** la consulta a Odoo SHALL filtrar por `id in [42, 57]`
- **AND** la respuesta SHALL contener solo esos proyectos

### Requirement: Etapas kanban sin duplicados
`list_task_stages` SHALL devolver cada etapa una sola vez por `id` cuando el scope incluya varios proyectos o existan etapas compartidas (`project_ids` vacío).

#### Scenario: Etapa compartida entre dos proyectos del scope
- **WHEN** el scope incluye los proyectos 42 y 57 y ambos comparten una etapa con `project_ids` vacío
- **THEN** la respuesta SHALL incluir esa etapa una sola vez

### Requirement: Comprobación de scope en get_task sin cargar datos fuera de alcance
`get_task` SHALL comprobar que la tarea pertenece a un proyecto permitido antes de devolver contenido. Si la tarea está fuera de scope, MUST devolver error de scope sin exponer `name`, `description` ni otros campos. La implementación SHALL evitar traer la descripción completa de una tarea fuera de scope cuando sea posible.

#### Scenario: Tarea fuera de scope con descripción grande
- **WHEN** el cliente pide una tarea con `include_description: true` de un proyecto no enlazado
- **THEN** el handler MUST devolver error de scope
- **AND** MUST NOT devolver la descripción ni metadatos de la tarea
