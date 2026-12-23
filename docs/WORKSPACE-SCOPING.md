# Credenciales globales + proyecto(s) por repo

## Patrón

| Capa | Qué guardar | Ejemplo |
|------|-------------|---------|
| **Global** (no commitear) | URL, base de datos, usuario, API key | `~/.config/odoo-mcp/*.toml` o `~/odoo-*.env` (varios si tienes prod + staging: [MULTI-INSTANCE.md](MULTI-INSTANCE.md)) |
| **Workspace** (commitear) | Proyecto(s) Odoo | `ODOO_PROJECT_IDS` en `mcp.json` |

Sin `ODOO_PROJECT_IDS`, el servidor ve **todos** los proyectos del usuario.

## `ODOO_PROJECT_IDS`

Lista separada por comas. **Un solo proyecto también vale**: `42` (sin comas).

| Valor | Significado |
|-------|-------------|
| `42` | Solo el proyecto 42 |
| `42,57,10` | Esos tres proyectos |

En TOML (opcional): `project_ids = [42, 57]` o `project_id = 42` bajo `[server]` (se normaliza a la lista).

## Comportamiento

| Proyectos enlazados | `create_task` |
|---------------------|---------------|
| **1** | `project_id` opcional (usa el enlazado) |
| **Varios** | `project_id` **obligatorio** y debe estar en la lista |

Lecturas y `update_task` solo dentro del alcance. Las respuestas pueden incluir `odoo_scope` con `project_ids`.

## Ejemplo (un proyecto)

En Windows (Scoop), con `config.toml` en `%USERPROFILE%\.config\odoo-mcp\config.toml`, no hace falta `args`; solo `command` y `env`:

```json
{
  "mcpServers": {
    "odoo": {
      "command": "odoo-mcp",
      "env": {
        "ODOO_PROJECT_IDS": "42"
      }
    }
  }
}
```

Ejemplo completo con `-config`:

```json
{
  "mcpServers": {
    "odoo": {
      "command": "odoo-mcp",
      "args": ["-config", "/home/TU_USUARIO/.config/odoo-mcp/config.toml"],
      "env": {
        "ODOO_PROJECT_IDS": "42"
      }
    }
  }
}
```

En Windows el argumento de `-config` sería `"C:\\Users\\TU_USUARIO\\.config\\odoo-mcp\\config.toml"` (o con `/`). Plantilla: [`.cursor/mcp.json.windows.example`](../.cursor/mcp.json.windows.example).

## Ejemplo (varios)

```json
"env": {
  "ODOO_PROJECT_IDS": "42,57"
}
```

Plantilla: [`.cursor/mcp.json.workspace.example`](../.cursor/mcp.json.workspace.example).

## Docker

Mismo `env` en el bloque MCP; si el cliente no lo pasa al contenedor, añade `-e`, `ODOO_PROJECT_IDS=42` (o `42,57`) a los `args` de `docker run`.

## Obtener IDs

```bash
odoo-mcp -list-projects
```

(desde un entorno sin `ODOO_PROJECT_IDS` o temporalmente sin la variable).