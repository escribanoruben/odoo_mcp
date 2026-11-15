# Instalar odoo-mcp (Docker)

La única vía de instalación para usuarios es la **imagen Docker multi-arquitectura** (linux amd64/arm64) publicada en GHCR con cada release.

Requisitos: **Docker** en marcha y credenciales de la API de Odoo (en Odoo: Preferencias → Seguridad de la cuenta → Claves API).

## 1. Configuración de Odoo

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

Sustituye `OWNER` por el usuario/organización de GitHub (en minúsculas):

```bash
docker run -i --rm --env-file odoo-mcp.env \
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
        "run", "-i", "--rm",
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
      "command": ["docker", "run", "-i", "--rm", "--env-file", "/home/TU_USUARIO/odoo-mcp.env", "ghcr.io/owner/odoo_mcp:latest"],
      "enabled": true
    }
  }
}
```

### Claude Code

```bash
claude mcp add odoo -- docker run -i --rm --env-file ~/odoo-mcp.env ghcr.io/owner/odoo_mcp:latest
```

### Codex CLI

En `~/.codex/config.toml`:

```toml
[mcp_servers.odoo]
command = "docker"
args = ["run", "-i", "--rm", "--env-file", "/home/TU_USUARIO/odoo-mcp.env", "ghcr.io/owner/odoo_mcp:latest"]
```

### Windows (PowerShell)

`--env-file` admite rutas de Windows (Docker Desktop las traduce):

```powershell
docker run -i --rm --env-file "$env:USERPROFILE\odoo-mcp.env" ghcr.io/owner/odoo_mcp:latest
```

Tras registrar: reinicia el cliente o recarga la lista de servidores MCP.

## 4. Alternativa para desarrolladores (desde código)

```bash
make install   # compila e instala el binario en ~/.local/bin
```

El binario usa `~/.config/odoo-mcp/config.toml` (plantilla en [`config.example.toml`](../config.example.toml)) o las mismas variables de entorno. Es la vía de desarrollo, no una distribución para usuarios finales.

## Confirmación de escrituras

`create_task` y `update_task` piden confirmación vía MCP elicitation con un resumen de la operación. Si tu cliente no la soporta (ver estado en el [README](../README.md)), el servidor aborta con error por defecto; con `ODOO_MCP_CONFIRM_WRITES=optional` ejecuta sin confirmar en ese caso.

## Releases

- **Forgejo (`origin`)**: desarrollo y fuente principal.
- **GitHub (`github`)**: espejo público; cada tag (`make release`) construye y publica la imagen en GHCR y crea la release con notas.
