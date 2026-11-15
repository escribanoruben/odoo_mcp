# odoo-mcp

Servidor [MCP](https://modelcontextprotocol.io) para **Odoo** (proyectos y tareas) vía JSON-RPC (`/jsonrpc`).

## Requisitos en Odoo

- Módulo **Proyecto** instalado.
- Usuario con acceso a los proyectos.
- **Clave API** (Preferencias → Seguridad de la cuenta → Claves API).

## Instalación rápida

La única vía de instalación para usuarios es **Docker** ([guía completa](docs/INSTALL-MCP.md)):

1. Crea `odoo-mcp.env` con `ODOO_URL`, `ODOO_DATABASE`, `ODOO_USERNAME` y `ODOO_API_KEY`.
2. Prueba la conexión:

```bash
docker run -i --rm --env-file odoo-mcp.env \
  ghcr.io/TU_USUARIO/odoo_mcp:latest -list-projects
```

3. Registra el servidor MCP en tu cliente (Cursor, Kiro, OpenCode, Codex, Claude Code…):
   bloques copy-paste en [docs/INSTALL-MCP.md](docs/INSTALL-MCP.md).

## Desarrollo

```bash
make test
make build
```

## Repositorios y releases

| Remoto | Rol |
|--------|-----|
| `origin` (Forgejo) | Principal — push habitual |
| `github` | Espejo — releases y CI de binarios |

### Configurar el espejo GitHub (una vez)

```bash
cp Makefile.local.example Makefile.local   # edita GITHUB_URL
make setup-github GITHUB_URL=https://github.com/TU_USUARIO/odoo_mcp.git
make mirror-github
```

### Publicar una release

La versión se calcula con **[Conventional Commits](https://www.conventionalcommits.org/)** (`feat:` → minor, `fix:` → patch, `BREAKING CHANGE` → major). Detalle en [docs/RELEASE.md](docs/RELEASE.md).

```bash
make release-plan    # revisar bump
make release         # tag + push Forgejo y GitHub (dispara CI)
make release BUMP=patch   # forzar tipo de bump
make release VERSION=1.2.3  # versión manual
```

GitHub Actions compila Linux/macOS/Windows al recibir el tag en el espejo `github`.

Tras cada cambio en `main` que quieras publicar en GitHub:

```bash
make push          # origin + espejo
# o solo espejo:
make mirror-github
```

## Herramientas MCP

| Herramienta | Descripción |
|-------------|-------------|
| `list_projects` | Proyectos visibles |
| `list_tasks` | Tareas (opcional `project_id`) |
| `get_task` | Detalle de una tarea |
| `create_task` | Nueva tarea (requiere confirmación) |
| `update_task` | Actualizar / archivar (requiere confirmación) |
| `list_task_stages` | Columnas Kanban |

### Elicitation (confirmación de escrituras)

Las herramientas de escritura (`create_task`, `update_task`) **exigen confirmación del
usuario vía [elicitation](https://modelcontextprotocol.io)** antes de ejecutarse: el
servidor muestra un resumen de la operación (qué se crea o qué campos se modifican,
incluido el archivado) y solo procede si el usuario acepta.

- Si el **cliente no soporta elicitation**, la operación se **aborta con error** (fallback seguro).
  Se puede relajar con `server.confirm_writes = "optional"` en `config.toml` (o la variable de
  entorno `ODOO_MCP_CONFIRM_WRITES=optional`): entonces, en clientes sin soporte la escritura
  se ejecuta **sin confirmar**; los clientes que sí lo soportan siguen viendo la confirmación.
  Esto es útil con clientes que aún no implementan elicitation (p. ej. Moltis o Cursor CLI a
  fecha de nov 2026).
- Las herramientas de solo lectura (`list_*`, `get_task`) no piden confirmación.
- Ojo: la elicitation es un guardrail contra escrituras accidentales, no una barrera
  de seguridad; la protección real son los permisos del usuario de Odoo.

## Documentación

- [Instalar con Docker y registrar en Cursor, Kiro, OpenCode, Codex, Claude Code…](docs/INSTALL-MCP.md)
