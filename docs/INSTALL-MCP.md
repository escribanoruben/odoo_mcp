# Instalar odoo-mcp (Docker)

La única vía de instalación para usuarios es la **imagen Docker multi-arquitectura** (linux amd64/arm64) publicada en GHCR con cada release.

Requisitos: **Docker** (o Podman) y credenciales de la API de Odoo (en Odoo: Preferencias → Seguridad de la cuenta → Claves API).

## 0. Instalación en un comando (recomendada)

**Linux / macOS**:

```bash
curl -fsSL https://raw.githubusercontent.com/OWNER/odoo_mcp/main/scripts/setup.sh | sh
```

**Windows (PowerShell)**:

```powershell
irm https://raw.githubusercontent.com/OWNER/odoo_mcp/main/scripts/setup.ps1 | iex
```

(Sustituye `OWNER` por tu usuario/organización de GitHub.)

El script hace todo por ti:

1. Verifica que Docker (o Podman) funciona.
2. Descarga la imagen.
3. Lanza el **asistente interactivo** (`odoo-mcp -setup`): pregunta servidor, base de
   datos (autodetectada si el servidor lo permite), usuario y API key; **valida el login
   real contra Odoo** antes de escribir nada; guarda `~/.config/odoo-mcp/config.toml`
   (permisos 600).
4. Detecta los clientes instalados (Kiro CLI, Claude Code, Codex, OpenCode) y te ofrece
   registrar el servidor con su CLI propia. Para Cursor/Kiro IDE imprime los enlaces y
   bloques JSON listos para pegar.

Si prefieres hacerlo a mano, sigue los pasos 1–3 de abajo.

## 0b. Compartir con tu equipo (enlace casi prellenado)

Si todo el equipo usa la **misma instancia de Odoo**, puedes compartir una página de
instalación en la que solo falten el **usuario y la API key** de cada persona:

1. Comparte [`install.html`](../install.html) con los parámetros comunes:

   ```
   install.html?url=https://mi-empresa.odoo.com&db=nombre-base&image=ghcr.io/owner/odoo_mcp:latest
   ```

   (El fichero es estático y funciona sin servidor: se puede abrir con doble click o
   servir en la intranet; no envía nada a ningún sitio — todo se genera en el navegador.)

2. Cada compañero abre el enlace, escribe su **usuario** y su **API key** (individual,
   no compartida: las acciones quedan atribuidas a su usuario de Odoo) y clica
   **«Abrir en Kiro»**: el enlace generado lleva servidor, base de datos, usuario y
   credenciales incrustados como variables de entorno (el diálogo de Kiro las oculta).
3. La misma página genera los one-liners de `kiro-cli`, OpenCode, Claude, Codex, Cursor
   y el comando de prueba de conexión.

Con la API key en variables de entorno **no hace falta fichero de configuración**:
el servidor arranca solo con entorno (verificado por tests de `internal/config`).

El contenedor lee la configuración por **variables de entorno** (no hace falta montar ficheros):

| Variable | Descripción |
|----------|-------------|
| `ODOO_URL` | URL base del servidor, sin barra final (`https://mi-empresa.odoo.com`) |
| `ODOO_DATABASE` | Nombre de la base de datos |
| `ODOO_USERNAME` | Usuario (normalmente tu email de login) |
| `ODOO_API_KEY` | API key de Odoo (recomendado; alternativa: `ODOO_PASSWORD`) |
| `ODOO_MCP_CONFIRM_WRITES` | `required` (por defecto) u `optional`; ver [README](../README.md#elicitation-confirmación-de-escrituras) |

Puedes pasarlas inline (`-e VAR=valor`) o con `--env-file`: crea `odoo-mcp.env` con líneas `CLAVE=valor` y pásalo con `-e`/`--env-file odoo-mcp.env`.

> **Odoo en tu PC** (`http://localhost:8069`): desde el contenedor usa `http://host.docker.internal:8069` (Docker Desktop) o la IP del host en Linux (`--add-host=host.docker.internal:host-gateway`).
>
> **¿Usas Podman?** Es 100% compatible: sustituye `docker` por `podman` en los comandos y ficheros de configuración de clientes. La única diferencia real es el nombre del host: para Odoo en tu PC usa `http://host.containers.internal:8069`.

## 2. Probar la conexión

Si usaste el asistente, él mismo te muestra este comando con tus rutas. En manual (sustituye `OWNER`):

```bash
docker run --cap-drop=ALL --security-opt no-new-privileges \
  -i --rm --env-file odoo-mcp.env \
  ghcr.io/owner/odoo_mcp:latest -list-projects
```

## 3. Registrar el servidor MCP en tu cliente

El servidor habla por **stdio**: el cliente ejecuta `docker run -i …` y habla con él por stdin/stdout.

### Cursor / Kiro / VS Code (Copilot)

En `~/.cursor/mcp.json`, `~/.kiro/settings/mcp.json` o `~/.vscode/mcp.json` (proyecto: misma ruta relativa):

```json
{
  "mcpServers": {
    "odoo": {
      "command": "docker",
      "args": [
        "run", "--cap-drop=ALL", "--security-opt", "no-new-privileges", "-i", "--rm",
        "--env-file", "/home/TU_USUARIO/odoo-mcp.env",
        "ghcr.io/owner/odoo_mcp:latest"
      ]
    }
  }
}
```

### OpenCode

```sh
opencode mcp add odoo --command docker --args run,--rm,--env-file,/home/TU_USUARIO/odoo-mcp.env,ghcr.io/owner/odoo_mcp:latest
```

o en `~/.config/opencode/opencode.json`:

```json
{
  "mcp": {
    "odoo": {
      "type": "local",
      "command": ["docker", "run", "--cap-drop=ALL", "--security-opt", "no-new-privileges", "-i", "--rm", "--env-file", "/home/TU_USUARIO/odoo-mcp.env", "ghcr.io/owner/odoo_mcp:latest"],
      "enabled": true
    }
  }
}
```

### Claude Code

```bash
claude mcp add odoo -- docker run --cap-drop=ALL --security-opt no-new-privileges -i --rm --env-file ~/odoo-mcp.env ghcr.io/owner/odoo_mcp:latest
```

### Codex CLI

En `~/.codex/config.toml`:

```toml
[mcp_servers.odoo]
command = "docker"
args = ["run", "--cap-drop=ALL", "--security-opt", "no-new-privileges", "-i", "--rm", "--env-file", "/home/TU_USUARIO/odoo-mcp.env", "ghcr.io/owner/odoo_mcp:latest"]
```

### Windows (PowerShell)

`--env-file` admite rutas de Windows (Docker Desktop las traduce):

```powershell
docker run --cap-drop=ALL --security-opt no-new-privileges -i --rm --env-file "$env:USERPROFILE\odoo-mcp.env" ghcr.io/owner/odoo_mcp:latest
```

Tras registrar: reinicia el cliente o recarga la lista de servidores MCP.

## 4. Alternativa para desarrolladores (desde código)

```bash
make install   # compila e instala el binario en ~/.local/bin
```

El binario usa `~/.config/odoo-mcp/config.toml` (plantilla en [`config.example.toml`](../config.example.toml)) o las mismas variables de entorno. Es la vía de desarrollo, no una distribución para usuarios finales.

## Asistente sin el script (`-setup`)

Puedes lanzar solo el asistente interactivo (por ejemplo si ya tienes la imagen):

```bash
docker run -it --rm --cap-drop=ALL --security-opt no-new-privileges \
  -v "$HOME/.config/odoo-mcp:/config" \
  ghcr.io/owner/odoo_mcp:latest -setup -config /config/config.toml
```

Pregunta servidor → base de datos (autodetectada; con `dbfilter` deshabilitado la pide
manualmente) → usuario → API key (sin eco en pantalla), valida el login contra Odoo,
y escribe la configuración. Con un `config.toml` previo, sus valores se ofrecen como
por defecto.

## Confirmación de escrituras

`create_task` y `update_task` piden confirmación vía MCP elicitation con un resumen de la operación. Si tu cliente no la soporta (ver estado en el [README](../README.md)), el servidor aborta con error por defecto; con `ODOO_MCP_CONFIRM_WRITES=optional` ejecuta sin confirmar en ese caso.

## Scoping por workspace: enlazar proyectos de Odoo a cada carpeta

Cada workspace (repo o carpeta) puede **enlazarse a uno o varios proyectos de Odoo**: el agente solo podrá leer/escribir tareas de esos proyectos. Las credenciales son globales (una vez por persona); el binding es por repo y **se commitea** para que el equipo lo herede al clonar.

Genera el bloque con:

```bash
docker run -i --rm --cap-drop=ALL --security-opt no-new-privileges \
  -e ODOO_MCP_HOST_CONFIG="$HOME/.config/odoo-mcp" \
  ghcr.io/owner/odoo_mcp:latest -bind 42
```

(o `-bind 42,43` para enlazar varios) y añádelo a `.kiro/settings/mcp.json` del repo:

```json
{
  "mcpServers": {
    "odoo": {
      "command": "docker",
      "args": ["run", "--cap-drop=ALL", "--security-opt", "no-new-privileges", "-i", "--rm",
               "-v", "/home/TU_USUARIO/.config/odoo-mcp:/config:ro",
               "ghcr.io/owner/odoo_mcp:latest", "-config", "/config/config.toml"],
      "env": { "ODOO_PROJECT_IDS": "42" }
    }
  }
}
```

Semántica:

| | 1 proyecto enlazado | Varios enlazados |
|---|---|---|
| `create_task` | usa el enlazado (rechaza otro) | exige `project_id` explícito ∈ lista |
| `list_tasks` sin filtro | filtra al enlazado | tareas de los enlazados |
| `get_task` / `update_task` | la tarea debe ser del enlazado | de alguno de la lista |
| `list_projects` / `list_task_stages` | solo del enlazado | solo de los enlazados |

- Todas las respuestas incluyen `odoo_scope` (modo y proyectos enlazados).
- **Workspace sin binding = solo lectura** por defecto: `create_task`/`update_task` abortan explicando cómo enlazar. Se puede permitir con `server.unbound_writes = "full"` (o `ODOO_MCP_UNBOUND_WRITES=full`).
- Valores inválidos en `ODOO_PROJECT_IDS` abortan con error (nunca se degrada a un alcance más amplio silenciosamente).
- El wizard (`-setup`) pregunta el proyecto al final y genera este bloque.

## Releases

- **Forgejo (`origin`)**: desarrollo y fuente principal.
- **GitHub (`github`)**: espejo público; cada tag (`make release`) construye y publica la imagen en GHCR y crea la release con notas.
