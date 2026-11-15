# Instalar odoo-mcp con Docker (GHCR)

Recomendado si **ya tienes Docker** y quieres evitar instalar el binario por sistema operativo.

Imagen: `ghcr.io/OWNER/odoo_mcp` (sustituye `OWNER` por tu usuario u organización de GitHub; el nombre suele ir en **minúsculas**: `ghcr.io/owner/odoo_mcp`).

## 1. Configuración Odoo en el host

Crea el fichero en tu máquina (no dentro del contenedor):

| SO | Ruta |
|----|------|
| Linux / macOS | `~/.config/odoo-mcp/config.toml` |
| Windows | `%USERPROFILE%\.config\odoo-mcp\config.toml` |

Copia [config.example.toml](../config.example.toml) y rellena `url`, `database`, `username`, `api_key`.

**Odoo en tu PC** (`http://localhost:8069`): desde el contenedor usa en `url` algo como `http://host.docker.internal:8069` (Docker Desktop en Windows/macOS) o la IP del host en Linux (`--add-host=host.docker.internal:host-gateway` en `docker run`).

Prueba manual:

```bash
docker run -i --rm \
  -v "$HOME/.config/odoo-mcp:/config:ro" \
  ghcr.io/OWNER/odoo_mcp:latest \
  -list-projects -config /config/config.toml
```

Windows (PowerShell):

```powershell
docker run -i --rm `
  -v "${env:USERPROFILE}\.config\odoo-mcp:/config:ro" `
  ghcr.io/OWNER/odoo_mcp:latest `
  -list-projects -config /config/config.toml
```

## 2. Registrar MCP (Cursor, Kiro, Kiro CLI, …)

El servidor MCP habla por **stdio**: el cliente ejecuta `docker run -i …` y pasa argumentos al final.

### Linux / macOS

En `~/.cursor/mcp.json`, `~/.kiro/settings/mcp.json`, etc.:

```json
{
  "mcpServers": {
    "odoo": {
      "command": "docker",
      "args": [
        "run", "-i", "--rm",
        "-v", "/home/TU_USUARIO/.config/odoo-mcp:/config:ro",
        "ghcr.io/OWNER/odoo_mcp:latest",
        "-config", "/config/config.toml"
      ],
      "disabled": false
    }
  }
}
```

Sustituye la ruta del volumen por la tuya absoluta.

### Windows

```json
{
  "mcpServers": {
    "odoo": {
      "command": "docker",
      "args": [
        "run", "-i", "--rm",
        "-v", "C:/Users/TU_USUARIO/.config/odoo-mcp:/config:ro",
        "ghcr.io/OWNER/odoo_mcp:latest",
        "-config", "/config/config.toml"
      ],
      "disabled": false
    }
  }
}
```

Usa `/` en la ruta del volumen; evita espacios en la ruta si puedes.

### Credenciales solo por variables (sin montar TOML)

El servidor acepta `ODOO_URL`, `ODOO_DATABASE`, `ODOO_USERNAME`, `ODOO_API_KEY`. Puedes pasarlas con `-e` en `args` (menos recomendable: quedan en el JSON del IDE). Mejor montar `config.toml` como arriba.

## 3. Actualizar imagen

```bash
docker pull ghcr.io/OWNER/odoo_mcp:latest
```

Cada tag `v*` del repo publica en GHCR `:X.Y.Z` y `:latest`.

## 4. Imagen pública en GHCR

Si el paquete GHCR es privado, haz login antes de que el IDE lance el contenedor:

```bash
echo $GITHUB_TOKEN | docker login ghcr.io -u TU_USUARIO --password-stdin
```

En repos públicos, marca el paquete **public** en GitHub → Packages para que `docker pull` funcione sin token.

## Comparar con binario nativo

| | Docker | Binario (Releases) |
|---|--------|-------------------|
| Requisito | Docker | Solo el `.exe` / binario |
| Arranque | Más lento | Más rápido |
| Multi-OS | Misma imagen | Un zip por SO |

Ver también: [INSTALL-MCP.md](INSTALL-MCP.md) (instalación nativa).
