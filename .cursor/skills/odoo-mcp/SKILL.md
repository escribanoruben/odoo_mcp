---
name: odoo-mcp
description: >-
  Usa el servidor MCP odoo-mcp para leer y escribir proyectos y tareas en Odoo.
  Aplicar cuando el usuario pide listar/crear/actualizar tareas o proyectos en
  Odoo, kanban, o cuando odoo-mcp está configurado como servidor MCP.
---

# odoo-mcp (agente)

Servidor MCP sobre Odoo **Proyecto** (`project.project`, `project.task`). Respuestas JSON en texto.

## Flujo recomendado

1. **`list_projects`** — obtén `id` y `name` antes de operar en un proyecto concreto.
2. Columna kanban: usa solo **`kanban_column_name`** (y `kanban_column_source`). No interpretes `stage_id` en paralelo salvo `kanban_stages_diverge: true`. En proyectos sin columnas propias (p. ej. id 2), la columna es personal (`Mis tareas`). Para mover columnas → **`list_task_stages`** + `update_task` con `stage_id` (id de `project.task.type`).
3. Para trabajo puntual → **`get_task`** con `task_id`.
4. Listados amplios → **`list_tasks`** (filtra con `project_id` cuando lo sepas).

## Escrituras

- **`create_task`**: obligatorios `name` y `project_id`. Opcionales: `description`, `stage_id`, `priority` (`"0"`|`"1"`|`"2"`), `date_deadline` (`YYYY-MM-DD`), `user_ids`.
- **`update_task`**: obligatorio `task_id`. Solo envía campos a cambiar. Archivar: `set_active: true` y `active: false`.

El servidor pide **confirmación MCP (elicitation)** con un resumen antes de escribir. Si el usuario rechaza, no se ejecuta. En clientes sin elicitation el servidor aborta salvo `confirm_writes=optional`.

Confirma con el usuario también cuando el **contexto** sea ambiguo (proyecto equivocado, etc.). Los permisos reales los impone el usuario de Odoo del MCP.

## Errores habituales

- `project_id` ausente o 0 en `create_task`.
- Usar nombre de proyecto en lugar del **ID numérico**.
- `list_tasks` sin filtrar en instancias con muchas tareas: usa `limit` o `project_id`.

## Límites

- Solo herramientas expuestas por este MCP (no facturación, CRM genérico, etc., salvo que esté en el módulo Proyecto).
- No inventes IDs: siempre obténlos de `list_projects` / `list_tasks` / `get_task`.
- Si `odoo_scope.mode` es `bound`, solo usa `project_ids` listados; con un solo id `create_task` puede omitir `project_id`; con varios, `project_id` es obligatorio.

## Varias instancias Odoo

Si el cliente expone `odoo-production` y `odoo-staging`, **no mezcles**: usa solo el servidor que el usuario pida (por defecto staging en repos de desarrollo salvo que digan producción).

## Backup (v1)

Si `backup.enabled = true`, hay `create_snapshot`, `list_snapshots` y `get_snapshot_task`. El snapshot es **copia de seguridad git**, no sustituye consultas a Odoo. Antes de escrituras destructivas en producción, ejecuta `create_snapshot` o usa `guard_writes`.

Ver [BACKUP-SNAPSHOTS.md](../../../docs/BACKUP-SNAPSHOTS.md).

## Más contexto

[README.md](../../../README.md) · [CLIENTES.md](../../../docs/CLIENTES.md) · [MULTI-INSTANCE.md](../../../docs/MULTI-INSTANCE.md)