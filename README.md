# odoo-mcp

Servidor [MCP](https://modelcontextprotocol.io) para **Odoo** (proyectos y tareas) vía JSON-RPC.

Registro en clientes (Cursor, Claude Code, Kiro, Codex, OpenCode…): [docs/CLIENTES.md](docs/CLIENTES.md).

Limitar un repo a **uno o varios proyectos** (`ODOO_PROJECT_IDS`): [docs/WORKSPACE-SCOPING.md](docs/WORKSPACE-SCOPING.md).

**Prod + staging** en la misma máquina (varios servidores MCP): [docs/MULTI-INSTANCE.md](docs/MULTI-INSTANCE.md).

## Instalar

Docker o binario en el host son equivalentes. Detalle ampliado: [docs/INSTALL-MCP.md](docs/INSTALL-MCP.md).

### Docker (GHCR)

[Quien prefiera la imagen de CI](docs/INSTALL-DOCKER.md) sin instalar el binario en el host:

```bash
docker pull ghcr.io/escribanoruben/odoo_mcp:latest
```

Actualizar: mismo `docker pull`.

### Binario

Publicado en [GitHub Releases](https://github.com/escribanoruben/odoo_mcp/releases) (GoReleaser).

#### Homebrew (macOS / Linux)

Con [Homebrew](https://brew.sh), añade el tap una vez:

```bash
brew tap escribanoruben/tap https://github.com/escribanoruben/homebrew-tap
brew install odoo-mcp
```

Actualizar:

```bash
brew upgrade odoo-mcp
```

Tap: [escribanoruben/homebrew-tap](https://github.com/escribanoruben/homebrew-tap).

#### Scoop (Windows)

Con [Scoop](https://scoop.sh):

```powershell
scoop bucket add escribanoruben https://github.com/escribanoruben/scoop-bucket
scoop install escribanoruben/odoo-mcp
```

Actualizar:

```powershell
scoop update odoo-mcp
```

Bucket: [escribanoruben/scoop-bucket](https://github.com/escribanoruben/scoop-bucket).

#### Script (Linux / macOS)

Sin gestor de paquetes:

```bash
curl -fsSL https://raw.githubusercontent.com/escribanoruben/odoo_mcp/main/scripts/install-binary.sh | sh
```

Variables, instalación manual y checksums: [docs/INSTALL-BINARY.md](docs/INSTALL-BINARY.md).

Tras instalar el binario, configura credenciales y el cliente MCP: [docs/CLIENTES.md#binario](docs/CLIENTES.md#binario).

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