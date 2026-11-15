---
name: install-odoo-mcp
description: >-
  Instala odoo-mcp (MCP para Odoo: proyectos y tareas) sin clonar el repo: Docker
  (GHCR), binario desde GitHub Releases, config.toml y registro en Cursor, Kiro,
  Kiro CLI, Codex, OpenCode o Claude Code. Usar al pedir instalar odoo-mcp o MCP Odoo.
---

# Instalar odoo-mcp (skill autocontenido)

Este skill **no requiere** tener el repositorio clonado. Solo necesitas copiar la carpeta `install-odoo-mcp` a la carpeta de skills del agente (p. ej. `~/.cursor/skills/install-odoo-mcp` o `.cursor/skills/install-odoo-mcp`).

## Antes de empezar

1. Pregunta al usuario (si no lo dijo):
   - **Cliente**: Cursor, Kiro / Kiro CLI, Codex, OpenCode, Claude Code, VS Code Copilot, otro.
   - **Ámbito**: global (todos los proyectos) o solo el proyecto actual.
   - **Repo de releases en GitHub**: `OWNER/odoo_mcp` (variable `ODOO_MCP_GITHUB`; si no la sabe, usar la que el usuario indique o dejar placeholder y pedir URL de releases).
2. Necesita en Odoo: módulo **Proyecto**, usuario con acceso y **clave API** (Preferencias → Seguridad → Claves API).
3. **Método de instalación**: si tiene **Docker**, preferir imagen GHCR (más simple). Si no, binario nativo.

## Paso 1a — Docker + GHCR (recomendado con Docker)

Imagen: `ghcr.io/{OWNER}/odoo_mcp:latest` (OWNER en minúsculas; mismo que GitHub).

1. Crear `config.toml` en el host (ver Paso 2 más abajo). Odoo en localhost → `http://host.docker.internal:8069` en la URL.
2. Probar:
   ```bash
   docker pull ghcr.io/OWNER/odoo_mcp:latest
   docker run -i --rm -v "$HOME/.config/odoo-mcp:/config:ro" ghcr.io/OWNER/odoo_mcp:latest -list-projects -config /config/config.toml
   ```
3. Registrar MCP con `command: docker` y `args` que incluyan `run`, `-i`, `--rm`, volumen al directorio de config, imagen, `-config`, `/config/config.toml`. Ejemplos completos: documentación `INSTALL-DOCKER.md` del repo (o copiar snippet de abajo).

**Cursor / Kiro (Linux/macOS)** — sustituir rutas:

```json
"odoo": {
  "command": "docker",
  "args": [
    "run", "-i", "--rm",
    "-v", "/home/USUARIO/.config/odoo-mcp:/config:ro",
    "ghcr.io/OWNER/odoo_mcp:latest",
    "-config", "/config/config.toml"
  ]
}
```

**Windows**: volumen `C:/Users/USUARIO/.config/odoo-mcp:/config:ro`.

Si el paquete GHCR es privado: `docker login ghcr.io` antes. En repos públicos, marcar el paquete como **public** en GitHub Packages.

## Paso 1b — Descargar el ejecutable (sin Docker)

Base de releases: `https://github.com/{ODOO_MCP_GITHUB}/releases`

Sustituye `{VERSION}` por `latest` (API de GitHub) o un tag concreto (`v0.1.0`).

| SO | Artefacto | Destino sugerido |
|----|-----------|------------------|
| **Windows** | `odoo-mcp-windows-amd64.zip` | `%LOCALAPPDATA%\Programs\odoo-mcp\odoo-mcp.exe` |
| **Linux x86_64** | `odoo-mcp-linux-amd64.tar.gz` | `~/.local/bin/odoo-mcp` |
| **Linux arm64** | `odoo-mcp-linux-arm64.tar.gz` | `~/.local/bin/odoo-mcp` |
| **macOS Apple Silicon** | `odoo-mcp-darwin-arm64.tar.gz` | `~/.local/bin/odoo-mcp` |
| **macOS Intel** | `odoo-mcp-darwin-amd64.tar.gz` | `~/.local/bin/odoo-mcp` |

### Windows (PowerShell)

Ejecuta tú mismo (ajusta `OWNER`, `REPO` y versión):

```powershell
$repo = "OWNER/odoo_mcp"
$ver = "v0.1.0"   # o resuelve "latest" con la API de GitHub
$dest = "$env:LOCALAPPDATA\Programs\odoo-mcp"
New-Item -ItemType Directory -Force -Path $dest | Out-Null
$zip = "$env:TEMP\odoo-mcp-win.zip"
Invoke-WebRequest -Uri "https://github.com/$repo/releases/download/$ver/odoo-mcp-windows-amd64.zip" -OutFile $zip
Expand-Archive -Path $zip -DestinationPath $dest -Force
$env:Path += ";$dest"
[Environment]::SetEnvironmentVariable("Path", $env:Path + ";$dest", "User")
```

### Linux / macOS

```bash
export ODOO_MCP_GITHUB="OWNER/odoo_mcp"
curl -fsSL "https://raw.githubusercontent.com/${ODOO_MCP_GITHUB}/main/scripts/install.sh" -o /tmp/install-odoo-mcp.sh
chmod +x /tmp/install-odoo-mcp.sh
/tmp/install-odoo-mcp.sh latest   # o v0.1.0
export PATH="$HOME/.local/bin:$PATH"
```

Si no hay `install.sh` en el repo, descarga el `.tar.gz` correcto desde Releases, extrae y `install` el binario en `~/.local/bin`.

## Paso 2 — Config Odoo

Crea el directorio y el fichero de config (plantilla en `config.toml.template` junto a este SKILL):

- **Windows**: `%USERPROFILE%\.config\odoo-mcp\config.toml`
- **Linux/macOS**: `~/.config/odoo-mcp/config.toml`

Rellena `url`, `database`, `username`, `api_key` con los datos del usuario. **No** guardes secretos en el skill ni en `mcp.json`.

Comprueba:

```bash
odoo-mcp -list-projects
```

En Windows: `odoo-mcp.exe -list-projects`. El binario usa esa ruta de config por defecto si no pasas `-config`.

## Paso 3 — Registrar MCP en el cliente

Usa rutas **absolutas** al `.exe` o binario y al `config.toml`. En JSON de Windows escapa `\` o usa `/`.

### Cursor / Kiro IDE / Kiro CLI / Copilot (JSON `mcpServers`)

| Ámbito | Fichero |
|--------|---------|
| Global | `~/.cursor/mcp.json`, `~/.kiro/settings/mcp.json`, `~/.vscode/mcp.json` |
| Proyecto | `.cursor/mcp.json`, `.kiro/settings/mcp.json`, `.vscode/mcp.json` |

Añade o fusiona (no borres otros servidores):

```json
{
  "mcpServers": {
    "odoo": {
      "command": "RUTA_AL_BINARIO",
      "args": ["-config", "RUTA_AL_config.toml"],
      "disabled": false
    }
  }
}
```

Ejemplo Windows:

```json
"command": "C:/Users/Nombre/AppData/Local/Programs/odoo-mcp/odoo-mcp.exe",
"args": ["-config", "C:/Users/Nombre/.config/odoo-mcp/config.toml"]
```

**Kiro CLI** (alternativa): `kiro-cli mcp list` para comprobar; si `mcp add` no admite `args`, usa solo el JSON anterior.

### OpenCode

Fichero: `~/.config/opencode/opencode.json` (o `opencode.json` en el proyecto).

```json
{
  "mcp": {
    "odoo": {
      "type": "local",
      "command": ["RUTA_AL_BINARIO", "-config", "RUTA_AL_config.toml"],
      "enabled": true
    }
  }
}
```

### Codex

```bash
codex mcp add odoo -- odoo-mcp -config RUTA_AL_config.toml
```

(o bloque `[mcp_servers.odoo]` en `~/.codex/config.toml` — ver documentación de Codex).

### Claude Code

```bash
claude mcp add odoo -- odoo-mcp -config RUTA_AL_config.toml
```

## Paso 4 — Cerrar

1. Pedir **reiniciar** el IDE/CLI o recargar servidores MCP.
2. Probar en chat: «lista los proyectos de Odoo con el MCP odoo».

## Errores frecuentes

| Síntoma | Qué hacer |
|---------|-----------|
| `command not found` | Añadir carpeta del binario al PATH o usar ruta absoluta en `command`. |
| Auth Odoo fallida | Revisar `database`, usuario y API key; probar `-list-projects`. |
| MCP no aparece | Ruta equivocada del JSON del cliente; guardar fichero y recargar. |
| Kiro CLI y `${VAR}` en JSON | Poner credenciales en `config.toml`, no variables en `mcp.json`. |

## Mantenimiento

- Actualizar: descargar de nuevo el artefacto de Releases y sustituir el binario.
- Repo fuente del MCP (desarrollo): puede estar en Forgejo; **binarios públicos** en GitHub Releases del espejo `ODOO_MCP_GITHUB`.
