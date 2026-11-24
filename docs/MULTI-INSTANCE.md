# Varias instancias de Odoo en la misma máquina

Cada **entrada** en `mcpServers` es un proceso distinto: puedes tener **producción** y **pruebas** (u homologación) en paralelo sin cambiar código del MCP.

## Principio

| Capa | Qué definir |
|------|-------------|
| **Por instancia Odoo** (global, secretos) | URL, base, usuario, API key — fichero o `env` **distinto por instancia** |
| **Por repo** (commiteable) | `ODOO_PROJECT_IDS` — ver [WORKSPACE-SCOPING.md](WORKSPACE-SCOPING.md) |

No mezcles credenciales de prod y staging en un solo fichero: dos TOML o dos `env-file`.

## Layout recomendado en disco

```text
~/.config/odoo-mcp/
  production.toml    # odoo empresa real
  staging.toml       # odoo de pruebas

~/                    # o la ruta que prefieras
  odoo-production.env
  odoo-staging.env
```

Plantillas en el repo:

- [`config/production.example.toml`](../config/production.example.toml)
- [`config/staging.example.toml`](../config/staging.example.toml)
- [`config/odoo-mcp.production.env.example`](../config/odoo-mcp.production.env.example)
- [`config/odoo-mcp.staging.env.example`](../config/odoo-mcp.staging.env.example)

## Binario — dos servidores MCP

En `~/.cursor/mcp.json` (global) o donde configure el cliente:

```json
{
  "mcpServers": {
    "odoo-production": {
      "command": "odoo-mcp",
      "args": ["-config", "/home/TU_USUARIO/.config/odoo-mcp/production.toml"]
    },
    "odoo-staging": {
      "command": "odoo-mcp",
      "args": ["-config", "/home/TU_USUARIO/.config/odoo-mcp/staging.toml"]
    }
  }
}
```

Alternativa sin `args`: solo `env` con `ODOO_MCP_CONFIG` apuntando al TOML correcto:

```json
"odoo-staging": {
  "command": "odoo-mcp",
  "env": {
    "ODOO_MCP_CONFIG": "/home/TU_USUARIO/.config/odoo-mcp/staging.toml"
  }
}
```

También puedes pasar **solo variables** `ODOO_*` en cada bloque `env` (sin TOML), una instancia por servidor.

Ejemplo completo global: [`.cursor/mcp.json.multi-odoo.example`](../.cursor/mcp.json.multi-odoo.example).

## Docker — dos servidores MCP

Un `docker run` por instancia, cada uno con su `--env-file`:

```json
{
  "mcpServers": {
    "odoo-production": {
      "command": "docker",
      "args": [
        "run", "-i", "--rm",
        "--cap-drop=ALL", "--security-opt", "no-new-privileges",
        "--env-file", "/home/TU_USUARIO/odoo-production.env",
        "ghcr.io/escribanoruben/odoo_mcp:latest"
      ]
    },
    "odoo-staging": {
      "command": "docker",
      "args": [
        "run", "-i", "--rm",
        "--cap-drop=ALL", "--security-opt", "no-new-privileges",
        "--env-file", "/home/TU_USUARIO/odoo-staging.env",
        "ghcr.io/escribanoruben/odoo_mcp:latest"
      ]
    }
  }
}
```

## Repo + instancia + proyecto

En un proyecto que solo debe tocar **staging**, el `.cursor/mcp.json` del workspace puede **redefinir** solo el servidor de staging y añadir scoping:

```json
{
  "mcpServers": {
    "odoo-staging": {
      "command": "odoo-mcp",
      "args": ["-config", "/home/TU_USUARIO/.config/odoo-mcp/staging.toml"],
      "env": {
        "ODOO_PROJECT_IDS": "12"
      }
    }
  }
}
```

En ese repo no hace falta exponer `odoo-production` si el cliente fusiona configs: o defines solo staging, o deshabilitas prod en ajustes del cliente.

## Uso en el agente

Los nombres (`odoo-production` / `odoo-staging`) aparecen como **dos servidores MCP** distintos. Indica al modelo cuál usar (“solo staging”, “nunca producción”) en reglas del proyecto o en la skill.

## Comprobar cada instancia

```bash
odoo-mcp -config ~/.config/odoo-mcp/staging.toml -list-projects
odoo-mcp -config ~/.config/odoo-mcp/production.toml -list-projects
```

Docker:

```bash
docker run -i --rm --env-file ~/odoo-staging.env ghcr.io/escribanoruben/odoo_mcp:latest -list-projects
```