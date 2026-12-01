# Instalar el binario (GitHub Releases)

Los binarios se generan con **[GoReleaser](https://goreleaser.com)** en cada tag y se publican en [GitHub Releases](https://github.com/escribanoruben/odoo_mcp/releases).

Plataformas: Linux y macOS (`amd64`, `arm64`), Windows (`amd64`).

## Homebrew (macOS / Linux)

Con [Homebrew](https://brew.sh), añade el tap una vez e instala o actualiza:

```bash
brew tap escribanoruben/tap https://github.com/escribanoruben/homebrew-tap
brew install odoo-mcp
```

```bash
brew upgrade odoo-mcp
```

Los binarios salen de [GitHub Releases](https://github.com/escribanoruben/odoo_mcp/releases); el tap está en [escribanoruben/homebrew-tap](https://github.com/escribanoruben/homebrew-tap).

Después configura credenciales y registra el binario en tu cliente MCP: [CLIENTES.md](CLIENTES.md#binario).

## Scoop (Windows)

Con [Scoop](https://scoop.sh):

```powershell
scoop bucket add escribanoruben https://github.com/escribanoruben/scoop-bucket
scoop install escribanoruben/odoo-mcp
```

```powershell
scoop update odoo-mcp
```

Manifiestos en [escribanoruben/scoop-bucket](https://github.com/escribanoruben/scoop-bucket). Misma configuración MCP que con el binario manual.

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
2. Extrae el binario `odoo-mcp` y colócalo en el `PATH`.
3. Copia [`config.example.toml`](../config.example.toml) a `~/.config/odoo-mcp/config.toml` y rellena credenciales.

O usa las mismas variables de entorno que Docker (`ODOO_URL`, `ODOO_DATABASE`, …) sin TOML.

## Comprobar versión

```bash
odoo-mcp -version
```

## Actualizar

**Homebrew:** `brew upgrade odoo-mcp` (ver sección anterior).

**Scoop:** `scoop update odoo-mcp`.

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