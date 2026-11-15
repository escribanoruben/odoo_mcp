# Instalar odoo-mcp en tu agente / IDE

Guía corta para conectar **Odoo** (proyectos y tareas) vía MCP.

**Forma más simple (recomendada):** copia la carpeta [`skills/install-odoo-mcp`](../skills/install-odoo-mcp/) a la carpeta de skills de tu agente (p. ej. `~/.cursor/skills/install-odoo-mcp`) y pide al agente *«instala odoo-mcp»*; el skill incluye descarga del ejecutable, `config.toml` y registro en Cursor/Kiro/etc.

**¿Ya usas Docker?** → [INSTALL-DOCKER.md](INSTALL-DOCKER.md) (imagen en GHCR, sin binario en el PATH).

## 1. Binario

### Linux / macOS (GitHub Releases)

Sustituye `TU_USUARIO/odoo_mcp` por el repo espejo en GitHub:

```bash
export ODOO_MCP_GITHUB=TU_USUARIO/odoo_mcp
curl -fsSL "https://raw.githubusercontent.com/${ODOO_MCP_GITHUB}/main/scripts/install.sh" -o /tmp/install-odoo-mcp.sh
chmod +x /tmp/install-odoo-mcp.sh
/tmp/install-odoo-mcp.sh latest
export PATH="$HOME/.local/bin:$PATH"
```

### Desde el código (desarrollo)

```bash
make install   # compila e instala en ~/.local/bin
```

### Windows

Descarga `odoo-mcp-windows-amd64.zip` de [GitHub Releases](https://github.com/TU_USUARIO/odoo_mcp/releases), extrae `odoo-mcp.exe` y añádelo al `PATH`.

## 2. Credenciales Odoo

```bash
mkdir -p ~/.config/odoo-mcp
cp config.example.toml ~/.config/odoo-mcp/config.toml
chmod 600 ~/.config/odoo-mcp/config.toml
```

Edita `url`, `database`, `username` y `api_key` (Preferencias → Seguridad → Claves API en Odoo).

Comprueba la conexión:

```bash
odoo-mcp -list-projects
```

(Sin `-config` usa por defecto `~/.config/odoo-mcp/config.toml`.)

## 3. Registrar el servidor MCP (automático)

Desde el repositorio:

```bash
make install-mcp CLIENT=all
```

O un solo cliente:

```bash
make install-mcp CLIENT=cursor
make install-mcp CLIENT=kiro
make install-mcp CLIENT=opencode
make install-mcp CLIENT=codex
make install-mcp CLIENT=claude
make install-mcp CLIENT=copilot
```

Solo para el proyecto actual (ficheros en el directorio de trabajo):

```bash
SCOPE=project make install-mcp CLIENT=cursor
```

Reinicia el cliente o recarga la lista de servidores MCP.

## 4. Configuración manual por cliente

Fragmento común (JSON `mcpServers`):

```json
"odoo": {
  "command": "odoo-mcp",
  "args": ["-config", "/home/TU_USUARIO/.config/odoo-mcp/config.toml"]
}
```

| Cliente | Fichero (global) | Fichero (proyecto) |
|---------|------------------|---------------------|
| **Cursor** | `~/.cursor/mcp.json` | `.cursor/mcp.json` |
| **Kiro** | `~/.kiro/settings/mcp.json` | `.kiro/settings/mcp.json` |
| **VS Code / Copilot** | `~/.vscode/mcp.json` | `.vscode/mcp.json` |
| **OpenCode** | `~/.config/opencode/opencode.json` | `./opencode.json` |
| **Codex** | `~/.codex/config.toml` | `.codex/config.toml` |
| **Claude Code** | CLI: ver abajo | — |

### Claude Code

```bash
claude mcp add odoo -- odoo-mcp -config ~/.config/odoo-mcp/config.toml
```

### Codex (CLI)

```bash
codex mcp add odoo -- odoo-mcp -config ~/.config/odoo-mcp/config.toml
```

### Codex (TOML manual)

```toml
[mcp_servers.odoo]
command = "odoo-mcp"
args = ["-config", "/home/TU_USUARIO/.config/odoo-mcp/config.toml"]
```

### OpenCode (JSON)

```json
{
  "mcp": {
    "odoo": {
      "type": "local",
      "command": ["odoo-mcp", "-config", "/home/TU_USUARIO/.config/odoo-mcp/config.toml"],
      "enabled": true
    }
  }
}
```

## 5. Variables de entorno (opcional)

En lugar de guardar secretos en el TOML, puedes usar `ODOO_URL`, `ODOO_DATABASE`, `ODOO_USERNAME`, `ODOO_API_KEY` (sobrescriben el fichero).

## Repositorios: Forgejo + GitHub

- **Forgejo (`origin`)**: desarrollo y fuente principal.
- **GitHub (`github`)**: espejo público; las **releases** y binarios se publican allí vía GitHub Actions al etiquetar con `make release`.
