# Snapshots locales (backup v1)

Backup **git incremental** de proyectos y tareas Odoo del scope configurado. Sirve para inspección y restauración manual si una mutación del agente corrompe datos.

**No** es un índice de búsqueda: las consultas del agente siguen yendo a Odoo en vivo.

## Requisitos

- `git` en `PATH` (incluido en la imagen Docker del proyecto).
- Activar en config:

```toml
[backup]
enabled = true
keep = 20
guard_writes = "light"   # off | light | full
```

Variables de entorno opcionales: `ODOO_MCP_BACKUP_ENABLED`, `ODOO_MCP_BACKUP_DIR`, `ODOO_MCP_BACKUP_KEEP`, `ODOO_MCP_BACKUP_GUARD_WRITES`.

En **Docker** (Kiro, Cursor, etc.) monta un volumen en `ODOO_MCP_BACKUP_DIR` y define identidad git (`GIT_CONFIG_GLOBAL` + fichero montado). Ver [INSTALL-KIRO-DOCKER.md](INSTALL-KIRO-DOCKER.md) §7.

## Ubicación

Por defecto:

```text
$XDG_DATA_HOME/odoo-mcp/snapshots/<store-id>/<scope-key>/
```

- `store-id`: hash estable de URL + base de datos.
- `scope-key`: `p2` o `p2-p4-p7` según `ODOO_PROJECT_IDS` / `server.project_ids`; sin scope → `all`.

Override con `[backup].dir` (absoluta o relativa al fichero de config).

## Layout

```text
manifest.json
projects/<project_id>/
  project.json
  index.json
  tasks/<task_id>.json
stages/<stage_id>.json
users/<user_id>.json
tags/<tag_id>.json
.pre-mutation/<task_id>.json   # guard light/full antes de update_task
```

Los usuarios exportan solo `id` y `name` (sin email). Las etiquetas exportan `id`, `name` y `color`.

## Sincronización

1. `create_snapshot` compara `write_date` remoto con `index.json`.
2. Solo descarga tareas nuevas o modificadas (`read` por lotes).
3. Tareas que desaparecen del listado se eliminan del árbol.
4. Actualiza `stages/`, `users/` y `tags/` referenciados.
5. `git commit` con mensaje `odoo-mcp: snapshot (RFC3339) +N ~M -K`.

## Tools MCP

| Tool | Uso |
|------|-----|
| `create_snapshot` | Ejecutar backup manual o delta |
| `list_snapshots` | Commits recientes |
| `get_snapshot_task` | Leer JSON de una tarea (`commit` opcional) |

## Guards en escrituras

| `guard_writes` | Comportamiento |
|----------------|----------------|
| `off` | Sin protección automática |
| `light` | Antes de `update_task`, guarda copia en `.pre-mutation/`; si falla, no escribe en Odoo |
| `full` | En la primera escritura del proceso, delta `create_snapshot`; en `update_task` también pre-mutación |

## Restauración manual

1. Localizar commit: `list_snapshots` o `git -C <backup-root> log`.
2. Ver tarea: `get_snapshot_task` o `git show <commit>:projects/<pid>/tasks/<tid>.json`.
3. Copiar campos relevantes a Odoo (UI o JSON-RPC); no hay `restore_task` en v1.

## Prueba manual

Con `ODOO_PROJECT_IDS` acotando un proyecto de prueba, ejecuta `create_snapshot` y revisa `~/.local/share/odoo-mcp/snapshots/<store-id>/<scope-key>/`.