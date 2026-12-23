# odoo-mcp

Servidor [MCP](https://modelcontextprotocol.io) para **Odoo** (proyectos y tareas) vía JSON-RPC.

- [Instalación en Windows con Scoop](#windows-recomendado-scoop) (guía principal)
- [Obtener la API key de Odoo](#obtener-la-api-key-de-odoo)
- [Configurar un proyecto concreto de Odoo](#configurar-un-proyecto-concreto-de-odoo)
- [Registrar el MCP en tu cliente](#registrar-el-mcp-en-tu-cliente)
- [Herramientas MCP](#herramientas-mcp)
- Otras guías: [clientes MCP](docs/CLIENTES.md) · [Docker](docs/INSTALL-DOCKER.md) · [binario](docs/INSTALL-BINARY.md) · [scoping por workspace](docs/WORKSPACE-SCOPING.md) · [varias instancias](docs/MULTI-INSTANCE.md) · [snapshots/backup](docs/BACKUP-SNAPSHOTS.md)

## Requisitos en Odoo

- Módulo **Proyecto** instalado.
- Usuario con acceso a los proyectos que quieras consultar o modificar.
- Una **API key** de Odoo (recomendado) o, como alternativa menos segura, la contraseña de la cuenta.

> El servidor MCP no guarda tus credenciales en el repo: viven en `config.toml` en tu perfil de usuario o en variables de entorno de tu cliente MCP.

## Windows (recomendado): Scoop

Esta es la vía más sencilla para usuarios de Windows: instala Scoop una vez y después instala/actualiza `odoo-mcp` como cualquier paquete.

### 1. Instalar Scoop (PowerShell)

Abre **PowerShell** como usuario normal (no hace falta administrador) y ejecuta:

```powershell
Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser
Invoke-RestMethod -Uri https://get.scoop.sh | Invoke-Expression
```

Comprueba que responde:

```powershell
scoop --version
```

Si PowerShell dice que no encuentra `scoop`, cierra y vuelve a abrir la terminal para recargar el `PATH`.

### 2. Instalar odoo-mcp con Scoop

Añade el bucket del proyecto y instala el paquete:

```powershell
scoop bucket add escribanoruben https://github.com/escribanoruben/scoop-bucket
scoop install odoo-mcp
odoo-mcp -version
```

Debería imprimir la versión instalada (por ejemplo `0.5.0`).

### 3. Actualizar odoo-mcp

```powershell
scoop update
scoop update odoo-mcp
```

`odoo-mcp -version` confirma la versión tras actualizar. El bucket [escribanoruben/scoop-bucket](https://github.com/escribanoruben/scoop-bucket) apunta a los binarios de [GitHub Releases](https://github.com/escribanoruben/odoo_mcp/releases).

## Obtener la API key de Odoo

Hazlo desde el navegador con tu usuario de Odoo:

1. Entra en tu Odoo y pulsa tu **avatar/nombre** arriba a la derecha.
2. Abre **Mi perfil** (o **Preferencias**).
3. Entra en **Seguridad de la cuenta** (o **Account Security**).
4. En **Claves API** (o **API Keys**), pulsa **Nueva clave API** / **New API Key**.
5. Pon un nombre reconocible (por ejemplo `odoo-mcp`), confirma tu contraseña y pulsa **Generar clave**.
6. **Copia la clave inmediatamente** (solo se muestra una vez) y pégala en `config.toml` como `api_key`.

Notas:

- `username` suele ser el **email con el que inicias sesión** en Odoo.
- `url` es la URL base de tu Odoo **sin barra final** (por ejemplo `https://mi-empresa.odoo.com`).
- `database` es el nombre de la base de datos; si en el login de Odoo eliges base de datos, es el nombre que aparece ahí (si no lo sabes, pídelo a quien administre Odoo).
- No subas `config.toml` a git ni compartas la API key.

## Configurar credenciales en Windows

Crea el fichero de configuración en tu perfil (equivale al `~/.config/odoo-mcp/config.toml` de Linux/macOS):

```powershell
New-Item -ItemType Directory -Force "$env:USERPROFILE\.config\odoo-mcp" | Out-Null
notepad "$env:USERPROFILE\.config\odoo-mcp\config.toml"
```

Contenido mínimo:

```toml
[odoo]
url = "https://mi-empresa.odoo.com"
database = "mi-base"
username = "tu-usuario@ejemplo.com"
api_key = "PEGA_AQUI_TU_API_KEY"
```

También tienes la plantilla completa en [`config.example.toml`](config.example.toml). La ruta por defecto en Windows es:

```text
%USERPROFILE%\.config\odoo-mcp\config.toml
```

Si usas otra ruta, pásala con `-config RUTA` o define `ODOO_MCP_CONFIG`.

> **Credenciales:** no commitees `config.toml`. En Linux/macOS usa `chmod 600 ~/.config/odoo-mcp/config.toml`; en Windows el fichero ya está en tu perfil, y si quieres restringir sus permisos a tu usuario puedes ejecutar (opcional):
>
> ```powershell
> icacls "$env:USERPROFILE\.config\odoo-mcp\config.toml" /inheritance:r /grant:r "$($env:USERNAME):(R,W)"
> ```

### Comprobar la conexión

Antes de configurar el cliente MCP, prueba el servidor desde PowerShell:

```powershell
odoo-mcp -list-projects
```

Debe imprimir un JSON con los proyectos visibles para tu usuario. Si falla, revisa la URL (sin `/` final), el nombre de la base de datos, el usuario y la API key.

### Otras variables útiles

Puedes omitir `config.toml` y pasar credenciales por variables de entorno del cliente MCP (`ODOO_URL`, `ODOO_DATABASE`, `ODOO_USERNAME`, `ODOO_API_KEY`). Para snapshots/backup: `ODOO_MCP_BACKUP_ENABLED`, `ODOO_MCP_BACKUP_DIR`, `ODOO_MCP_BACKUP_KEEP` y `ODOO_MCP_BACKUP_GUARD_WRITES` (ver [docs/BACKUP-SNAPSHOTS.md](docs/BACKUP-SNAPSHOTS.md)).

## Configurar un proyecto concreto de Odoo

Recomendado: dedica cada workspace/repo a un solo proyecto de Odoo (o a los pocos que realmente necesita). Así el agente no puede crear ni modificar tareas de otros proyectos.

1. **Obtén el ID numérico del proyecto** con `odoo-mcp -list-projects` (busca `"id": 42`, `"name": "Mi proyecto"`). Si no ves el proyecto, el usuario de Odoo no tiene acceso.
2. **Enlaza el workspace** a ese proyecto. En la raíz de tu repo crea/edita `.cursor/mcp.json` (o el fichero de tu cliente; ver [docs/CLIENTES.md](docs/CLIENTES.md)):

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

Con el `config.toml` por defecto no hace falta pasar `-config`. Si usas otra ruta, añade `"args": ["-config", "C:\\Users\\TU_USUARIO\\.config\\odoo-mcp\\config.toml"]` (en JSON, escapa las barras invertidas o usa `/`).

3. **Recarga los servidores MCP** en tu cliente (o reinícialo) y comprueba que las respuestas incluyen `odoo_scope` con el proyecto `42`.

### Varios proyectos

Para varios proyectos usa una lista separada por comas en el mismo `env`:

```json
"env": {
  "ODOO_PROJECT_IDS": "42,57"
}
```

- **Un proyecto enlazado:** `create_task` puede omitir `project_id` (usa el enlazado); cualquier otro `project_id` se rechaza.
- **Varios proyectos:** `create_task` exige `project_id` explícito y debe estar en la lista.
- **Sin `ODOO_PROJECT_IDS`:** el servidor ve todos los proyectos del usuario de Odoo.
- También puedes fijarlo globalmente en TOML con `project_ids = [42, 57]` bajo `[server]`.

Ejemplo Windows en [`mcp.json.windows.example`](.cursor/mcp.json.windows.example). Detalle completo: [docs/WORKSPACE-SCOPING.md](docs/WORKSPACE-SCOPING.md).

## Registrar el MCP en tu cliente

- **Cursor:** `%USERPROFILE%\.cursor\mcp.json` (global) o `.cursor/mcp.json` (workspace).
- **Kiro:** `%USERPROFILE%\.kiro\settings\mcp.json`.
- **VS Code, Claude Code, Codex, OpenCode:** ejemplos y comandos en [docs/CLIENTES.md](docs/CLIENTES.md).

Plantillas: [`.cursor/mcp.json.binary.example`](.cursor/mcp.json.binary.example) · [`.cursor/mcp.json.workspace.example`](.cursor/mcp.json.workspace.example) · [`.cursor/mcp.json.windows.example`](.cursor/mcp.json.windows.example).

Tras guardar la configuración, reinicia el cliente o recarga la lista de servidores MCP. Deberías ver las herramientas `list_projects`, `list_tasks`, etc.

## Otras formas de instalar

### Docker (GHCR)

```powershell
docker pull ghcr.io/escribanoruben/odoo_mcp:latest
```

Guía completa (variables de entorno, Docker Desktop, `host.docker.internal`): [docs/INSTALL-DOCKER.md](docs/INSTALL-DOCKER.md) y [docs/INSTALL-MCP.md](docs/INSTALL-MCP.md).

### Homebrew (macOS / Linux)

```bash
brew tap escribanoruben/tap https://github.com/escribanoruben/homebrew-tap
brew install odoo-mcp
```

Actualizar: `brew upgrade odoo-mcp`.

### Script (Linux / macOS)

```bash
curl -fsSL https://raw.githubusercontent.com/escribanoruben/odoo_mcp/main/scripts/install-binary.sh | sh
```

Instala en `~/.local/bin/odoo-mcp` y verifica el checksum SHA-256 de la release. Detalle: [docs/INSTALL-BINARY.md](docs/INSTALL-BINARY.md).

## Herramientas MCP

| Herramienta | Descripción |
|-------------|-------------|
| `get_session_user` | `res.users` id de la sesión (usuario de la API key) |
| `list_users` | Usuarios internos (`search` por nombre) |
| `list_projects` | Proyectos visibles (o solo los del scope) |
| `list_task_tags` | Etiquetas existentes (`project.tags`; solo lectura) |
| `list_tasks` | Tareas (`search`, `tag_ids`, filtros; sin `description` por defecto) |
| `get_task` | Detalle (`tags`, `color`; `include_description` opcional) |
| `list_task_stages` | Columnas Kanban de un proyecto |
| `create_task` | Nueva tarea (`tag_ids`, `color`; con confirmación) |
| `update_task` | Actualizar, etiquetas, color o archivar (con confirmación) |
| `create_snapshot` | (backup activado) Crea un snapshot git local |
| `list_snapshots` | (backup activado) Lista snapshots recientes |
| `get_snapshot_task` | (backup activado) Lee una tarea de un snapshot |

### Confirmación de escrituras (elicitation)

`create_task` y `update_task` piden confirmación al usuario ([MCP elicitation](https://modelcontextprotocol.io)) con un resumen antes de escribir en Odoo.

- Por defecto, si el **cliente no soporta elicitation**, la operación **falla** (fallback seguro).
- Con `confirm_writes = "optional"` en el TOML o `ODOO_MCP_CONFIRM_WRITES=optional`, en clientes sin soporte la escritura se ejecuta sin confirmar; los que sí la soportan siguen confirmando.

Configuración: [`config.example.toml`](config.example.toml) · plantilla env [`config/odoo-mcp.env.example`](config/odoo-mcp.env.example).

Guía para agentes/LLM: [`.cursor/skills/odoo-mcp/SKILL.md`](.cursor/skills/odoo-mcp/SKILL.md).

## Resolución de problemas rápida

| Síntoma | Qué revisar |
|---------|-------------|
| `odoo-mcp` no se reconoce en PowerShell | Cierra y abre la terminal; comprueba `scoop --version` y que `~\scoop\shims` está en el `PATH` |
| `config file ... not found` | La ruta es `%USERPROFILE%\.config\odoo-mcp\config.toml` o pasa `-config` con la ruta correcta |
| Error de autenticación | URL sin barra final, `database` correcta, `username` = email de login y API key vigente |
| No aparecen herramientas o proyecto | Revisa el `mcp.json` del cliente, recarga/reinicia el cliente y mira que `ODOO_PROJECT_IDS` solo tenga IDs existentes |
| Proyecto vacío en `list_projects` | El usuario de Odoo no tiene acceso o el scope no coincide con ese ID |

## Desarrollo

```bash
make test
go vet ./...
gofmt -l .
make build
make install   # Linux/macOS: ~/.local/bin/odoo-mcp
```

## Releases

Versión con [Conventional Commits](https://www.conventionalcommits.org/) y `make release` ([detalle](docs/RELEASE.md)). Cada tag publica **binarios multi-plataforma** (GitHub Releases) y la **imagen** `ghcr.io/escribanoruben/odoo_mcp`; el bucket de Scoop referencia esas releases.

## Licencia

[MIT](LICENSE).
