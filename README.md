# odoo-mcp

Servidor [MCP](https://modelcontextprotocol.io) para **Odoo** (proyectos y tareas) vía JSON-RPC.

Puedes usarlo de dos formas equivalentes:

| Modo | Para quién | Actualizar |
|------|------------|------------|
| **[Docker (GHCR)](docs/INSTALL-DOCKER.md)** | Quien prefiera auditar la imagen o no instalar binarios en el host | `docker pull ghcr.io/escribanoruben/odoo_mcp:latest` |
| **[Binario (GoReleaser)](docs/INSTALL-BINARY.md)** | Quien quiera ejecutar el proceso directamente, sin contenedor | `brew upgrade odoo-mcp`, `scoop update odoo-mcp` (Windows/macOS/Linux) o [`scripts/install-binary.sh`](scripts/install-binary.sh) |

Registro en clientes (Cursor, Claude Code, Kiro, Codex, OpenCode…): [docs/CLIENTES.md](docs/CLIENTES.md).

Limitar un repo a **uno o varios proyectos** (`ODOO_PROJECT_IDS`): [docs/WORKSPACE-SCOPING.md](docs/WORKSPACE-SCOPING.md).

**Prod + staging** en la misma máquina (varios servidores MCP): [docs/MULTI-INSTANCE.md](docs/MULTI-INSTANCE.md).

## Requisitos en Odoo

- Módulo **Proyecto** instalado.
- Usuario con acceso a los proyectos.
- **Clave API** (Preferencias → Seguridad de la cuenta → Claves API).

## Probar la conexión

**Docker:**

```bash
docker run -i --rm --cap-drop=ALL --security-opt no-new-privileges \
  --env-file odoo-mcp.env ghcr.io/escribanoruben/odoo_mcp:latest -list-projects
```

**Binario** (con `~/.config/odoo-mcp/config.toml`; plantilla en [`config.example.toml`](config.example.toml)):

```bash
odoo-mcp -list-projects
```

## Herramientas MCP

| Herramienta | Descripción |
|-------------|-------------|
| `get_session_user` | `res.users` id de la sesión (usuario de la API key) |
| `list_users` | Usuarios internos (`search` por nombre) |
| `list_projects` | Proyectos visibles |
| `list_task_tags` | Etiquetas existentes (`project.tags`; solo lectura) |
| `list_tasks` | Tareas (`search`, `tag_ids`, filtros; sin `description` por defecto) |
| `get_task` | Detalle (`tags`, `color`; `include_description` opcional) |
| `list_task_stages` | Columnas Kanban de un proyecto |
| `create_task` | Nueva tarea (`tag_ids`, `color`; con confirmación) |
| `update_task` | Actualizar, etiquetas, color o archivar (con confirmación) |

### Confirmación de escrituras (elicitation)

`create_task` y `update_task` piden confirmación al usuario ([MCP elicitation](https://modelcontextprotocol.io)) con un resumen antes de escribir en Odoo.

- Por defecto, si el **cliente no soporta elicitation**, la operación **falla** (fallback seguro).
- Con `confirm_writes = "optional"` en el TOML o `ODOO_MCP_CONFIRM_WRITES=optional` en Docker, en clientes sin soporte la escritura se ejecuta sin confirmar; los que sí la soportan siguen confirmando.

Configuración: [`config.example.toml`](config.example.toml) · plantilla env [`config/odoo-mcp.env.example`](config/odoo-mcp.env.example).

Guía para agentes/LLM: [`.cursor/skills/odoo-mcp/SKILL.md`](.cursor/skills/odoo-mcp/SKILL.md).

## Desarrollo

```bash
make test
make build
make install   # ~/.local/bin/odoo-mcp
```

## Releases

Versión con [Conventional Commits](https://www.conventionalcommits.org/) y `make release` ([detalle](docs/RELEASE.md)). Cada tag publica **binarios multi-plataforma** (GitHub Releases) y la **imagen** `ghcr.io/escribanoruben/odoo_mcp`.

## Licencia

[MIT](LICENSE).