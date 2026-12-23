# Instalar el binario (GitHub Releases)

Los binarios se generan con **[GoReleaser](https://goreleaser.com)** en cada tag y se publican en [GitHub Releases](https://github.com/escribanoruben/odoo_mcp/releases).

Plataformas: Linux y macOS (`amd64`, `arm64`), Windows (`amd64`).

Homebrew, Scoop y el script de una línea están en el [README](../README.md#otras-formas-de-instalar) del repositorio.

## Windows (Scoop)

```powershell
Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser
Invoke-RestMethod -Uri https://get.scoop.sh | Invoke-Expression
scoop bucket add escribanoruben https://github.com/escribanoruben/scoop-bucket
scoop install odoo-mcp
odoo-mcp -version
```

Actualizar: `scoop update` y `scoop update odoo-mcp`. La configuración por defecto vive en `%USERPROFILE%\.config\odoo-mcp\config.toml`. Guía completa de credenciales y proyecto concreto en el [README](../README.md#windows-recomendado-scoop).

## Instalación rápida (Linux / macOS)

Sustituye `OWNER` si usas un fork:

```bash
curl -fsSL https://raw.githubusercontent.com/escribanoruben/odoo_mcp/main/scripts/install-binary.sh | sh
```

Instala en `~/.local/bin/odoo-mcp`. Variables útiles:

| Variable | Significado |
|----------|-------------|
| `ODOO_MCP_VERSION` | `latest` (defecto), `v1.2.3` o `1.2.3` |
| `INSTALL_DIR` | Directorio destino (defecto `~/.local/bin`) |
| `ODOO_MCP_GITHUB_REPO` | `owner/repo` si no es el upstream |

## Instalación manual

1. Descarga el archivo `odoo-mcp_<versión>_<os>_<arch>.tar.gz` (o `.zip` en Windows) de la release.
2. Extrae el binario `odoo-mcp` (`odoo-mcp.exe` en Windows) y colócalo en el `PATH`.
3. Copia [`config.example.toml`](../config.example.toml) a `~/.config/odoo-mcp/config.toml` (en Windows: `%USERPROFILE%\.config\odoo-mcp\config.toml`) y rellena credenciales. Restringe sus permisos (`chmod 600` en Unix; no lo subas a git).

O usa las mismas variables de entorno que Docker (`ODOO_URL`, `ODOO_DATABASE`, …) sin TOML.

## Comprobar versión

```bash
odoo-mcp -version
```

## Actualizar

**Homebrew / Scoop / script:** ver [README](../README.md#otras-formas-de-instalar).

**Script (Linux / macOS):** vuelve a ejecutar la instalación (sobrescribe el binario):

```bash
curl -fsSL https://raw.githubusercontent.com/escribanoruben/odoo_mcp/main/scripts/install-binary.sh | sh
```

O fija una versión concreta:

```bash
ODOO_MCP_VERSION=v1.2.3 sh -c "$(curl -fsSL https://raw.githubusercontent.com/escribanoruben/odoo_mcp/main/scripts/install-binary.sh)"
```

## Por qué binario además de Docker

- Algunos equipos **no ejecutan binarios opacos del host** → Docker aísla y la imagen se construye en CI desde este repositorio.
- Otros prefieren **un solo proceso en stdio** sin runtime de contenedores → el binario coincide byte a byte con el que va dentro de la imagen (mismo `Dockerfile`, mismo `go build`).

Siguiente paso: [registrar en tu cliente](CLIENTES.md#binario).