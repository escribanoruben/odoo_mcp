# Instalar con Docker (GHCR)

Imagen multi-arquitectura (`linux/amd64`, `linux/arm64`) publicada en **GHCR** con cada release.

```
ghcr.io/escribanoruben/odoo_mcp:latest
ghcr.io/escribanoruben/odoo_mcp:<semver>
```

Requisitos: **Docker** o **Podman** en marcha.

## Configuración

El contenedor lee **variables de entorno** (no hace falta montar ficheros de config):

| Variable | Descripción |
|----------|-------------|
| `ODOO_URL` | URL base, sin barra final |
| `ODOO_DATABASE` | Nombre de la base de datos |
| `ODOO_USERNAME` | Usuario (suele ser el email de login) |
| `ODOO_API_KEY` | API key (recomendado; alternativa `ODOO_PASSWORD`) |
| `ODOO_MCP_CONFIRM_WRITES` | `required` (defecto) u `optional` — ver [README](../README.md#confirmación-de-escrituras-elicitation) |

Plantilla: [`config/odoo-mcp.env.example`](../config/odoo-mcp.env.example). Crea `odoo-mcp.env` (no lo subas a git):

```env
ODOO_URL=https://mi-empresa.odoo.com
ODOO_DATABASE=mi-base
ODOO_USERNAME=usuario@ejemplo.com
ODOO_API_KEY=...
```

> **Odoo en localhost** (`http://localhost:8069`): desde el contenedor usa `http://host.docker.internal:8069` (Docker Desktop) o en Linux `docker run --add-host=host.docker.internal:host-gateway …`.
>
> **Podman**: sustituye `docker` por `podman`; para Odoo local usa `http://host.containers.internal:8069`.

## Probar

```bash
docker pull ghcr.io/escribanoruben/odoo_mcp:latest
docker run -i --rm --cap-drop=ALL --security-opt no-new-privileges \
  --env-file odoo-mcp.env \
  ghcr.io/escribanoruben/odoo_mcp:latest -list-projects
```

## Actualizar

```bash
docker pull ghcr.io/escribanoruben/odoo_mcp:latest
```

Los clientes MCP suelen usar la etiqueta `:latest`; tras el `pull`, reinicia el cliente o recarga servidores MCP.

Para fijar una versión, usa `ghcr.io/escribanoruben/odoo_mcp:1.2.3` en lugar de `:latest`.

Siguiente paso: [registrar en tu cliente](CLIENTES.md#docker).