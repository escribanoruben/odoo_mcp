# Guía de instalación

## Elegir modo

| | Docker | Binario |
|---|--------|---------|
| **Guía** | [INSTALL-DOCKER.md](INSTALL-DOCKER.md) | [INSTALL-BINARY.md](INSTALL-BINARY.md) |
| **Confianza** | Ejecutas la imagen construida en CI; no instala nada en el host salvo el runtime | Puedes verificar checksums de la release o compilar `make build` |
| **Actualizar** | `docker pull ghcr.io/escribanoruben/odoo_mcp:latest` | [README](../README.md#otras-formas-de-instalar) (`brew`, `scoop`, script); detalle en [INSTALL-BINARY.md](INSTALL-BINARY.md) |
| **Config** | Variables de entorno (`odoo-mcp.env`) | `~/.config/odoo-mcp/config.toml` o las mismas variables |

## Instalación rápida en Windows

Usa **Scoop** y sigue el [README](../README.md#windows-recomendado-scoop): instala Scoop, añade el bucket `escribanoruben/scoop-bucket`, `scoop install odoo-mcp`, obtén la API key de Odoo y crea `%USERPROFILE%\.config\odoo-mcp\config.toml`. Después limita el proyecto con `ODOO_PROJECT_IDS` en el `mcp.json` del workspace.

## Clientes

[CLIENTES.md](CLIENTES.md) — Cursor, Kiro, VS Code, Claude Code, Codex, OpenCode (Docker y binario).

Guía dedicada **Kiro + Docker**: [INSTALL-KIRO-DOCKER.md](INSTALL-KIRO-DOCKER.md).

## Un proyecto por repositorio

[WORKSPACE-SCOPING.md](WORKSPACE-SCOPING.md) — credenciales globales + `ODOO_PROJECT_IDS` commiteable por carpeta.

## Producción y pruebas (varias instancias Odoo)

[MULTI-INSTANCE.md](MULTI-INSTANCE.md) — varios servidores MCP (`odoo-production`, `odoo-staging`) en la misma máquina.

## Desarrollo local

```bash
git clone …
make build && make install
cp config.example.toml ~/.config/odoo-mcp/config.toml
```

## Agente / LLM

Si usas Cursor u otro harness con skills, instala la skill del repo: [`.cursor/skills/odoo-mcp/SKILL.md`](../.cursor/skills/odoo-mcp/SKILL.md).