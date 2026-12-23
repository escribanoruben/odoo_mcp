# Registrar odoo-mcp en clientes MCP

El servidor habla por **stdio**: el cliente lanza un proceso y se comunica por stdin/stdout.

- **Docker**: `docker run -i --rm --env-file … ghcr.io/…/odoo_mcp:latest`
- **Binario**: `odoo-mcp` con `-config ~/.config/odoo-mcp/config.toml` (en Windows `%USERPROFILE%\.config\odoo-mcp\config.toml`; si usas la ruta por defecto no hace falta `-config`) o variables `ODOO_*` en el bloque `env`

En Windows la instalación recomendada es **Scoop**: ver [README](../README.md#windows-recomendado-scoop) y [INSTALL-BINARY.md](INSTALL-BINARY.md#windows-scoop).

Sustituye rutas y `ghcr.io/escribanoruben/odoo_mcp` si usas otro owner.

### Hardening Docker (recomendado)

En todos los `docker run` de abajo, los `args` incluyen:

`--cap-drop=ALL`, `--security-opt`, `no-new-privileges`

El proceso MCP no necesita capabilities extra; reduce superficie si el contenedor se viera comprometido.

---

## Docker

### Cursor

`~/.cursor/mcp.json` o `.cursor/mcp.json` en el proyecto:

```json
{
  "mcpServers": {
    "odoo": {
      "command": "docker",
      "args": [
        "run", "-i", "--rm",
        "--cap-drop=ALL", "--security-opt", "no-new-privileges",
        "--env-file", "/home/TU_USUARIO/odoo-mcp.env",
        "ghcr.io/escribanoruben/odoo_mcp:latest"
      ]
    }
  }
}
```

### Kiro

`~/.kiro/settings/mcp.json` — mismo JSON que Cursor. Guía paso a paso: [INSTALL-KIRO-DOCKER.md](INSTALL-KIRO-DOCKER.md).

### VS Code (Copilot / MCP)

`~/.vscode/mcp.json` o `.vscode/mcp.json` en el workspace.

### Claude Code

```bash
claude mcp add odoo -- docker run -i --rm --cap-drop=ALL --security-opt no-new-privileges --env-file ~/odoo-mcp.env ghcr.io/escribanoruben/odoo_mcp:latest
```

### Codex CLI

`~/.codex/config.toml`:

```toml
[mcp_servers.odoo]
command = "docker"
args = ["run", "-i", "--rm", "--cap-drop=ALL", "--security-opt", "no-new-privileges", "--env-file", "/home/TU_USUARIO/odoo-mcp.env", "ghcr.io/escribanoruben/odoo_mcp:latest"]
```

### OpenCode

```sh
opencode mcp add odoo --command docker --args run,-i,--rm,--env-file,/home/TU_USUARIO/odoo-mcp.env,ghcr.io/escribanoruben/odoo_mcp:latest
```

O `~/.config/opencode/opencode.json`:

```json
{
  "mcp": {
    "odoo": {
      "type": "local",
      "command": ["docker", "run", "-i", "--rm", "--env-file", "/home/TU_USUARIO/odoo-mcp.env", "ghcr.io/escribanoruben/odoo_mcp:latest"],
      "enabled": true
    }
  }
}
```

### Windows (Docker Desktop)

```powershell
docker run -i --rm --env-file "$env:USERPROFILE\odoo-mcp.env" ghcr.io/escribanoruben/odoo_mcp:latest
```

Odoo en localhost: igual que en [INSTALL-DOCKER.md](INSTALL-DOCKER.md).

---

## Binario

Asegúrate de que `odoo-mcp` está en el `PATH` ([INSTALL-BINARY.md](INSTALL-BINARY.md)).

### Cursor / Kiro / VS Code

```json
{
  "mcpServers": {
    "odoo": {
      "command": "odoo-mcp",
      "args": ["-config", "/home/TU_USUARIO/.config/odoo-mcp/config.toml"]
    }
  }
}
```

Alternativa sin TOML (solo variables en el cliente):

```json
{
  "mcpServers": {
    "odoo": {
      "command": "odoo-mcp",
      "env": {
        "ODOO_URL": "https://mi-empresa.odoo.com",
        "ODOO_DATABASE": "mi-base",
        "ODOO_USERNAME": "usuario@ejemplo.com",
        "ODOO_API_KEY": "..."
      }
    }
  }
}
```

En Windows (Scoop) el mismo ejemplo funciona con `"command": "odoo-mcp"`; si usas una config personalizada, la ruta en `args` debe ser Windows (`C:\\Users\\TU_USUARIO\\.config\\odoo-mcp\\config.toml` o con `/`). Para limitar el workspace a un proyecto añade `"env": {"ODOO_PROJECT_IDS": "42"}`; plantilla: [`.cursor/mcp.json.windows.example`](../.cursor/mcp.json.windows.example).

> No commitees API keys: usa `env` solo en `mcp.json` local o en el TOML en `~/.config` (Windows: `%USERPROFILE%\.config`).

### Claude Code

```bash
claude mcp add odoo -- odoo-mcp -config ~/.config/odoo-mcp/config.toml
```

### Codex CLI

```toml
[mcp_servers.odoo]
command = "odoo-mcp"
args = ["-config", "/home/TU_USUARIO/.config/odoo-mcp/config.toml"]
```

### OpenCode

```sh
opencode mcp add odoo --command odoo-mcp --args -config,/home/TU_USUARIO/.config/odoo-mcp/config.toml
```

---

## Después de configurar

Reinicia el cliente o recarga la lista de servidores MCP. Deberías ver las herramientas `list_projects`, `list_tasks`, etc.

Plantillas en el repo: [`.cursor/mcp.json.docker.example`](../.cursor/mcp.json.docker.example), [`.cursor/mcp.json.binary.example`](../.cursor/mcp.json.binary.example).