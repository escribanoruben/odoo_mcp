# Checklist antes de publicar en GitHub

## No subir nunca

- `config.toml` (credenciales Odoo) — ya en `.gitignore`
- `.cursor/mcp.json` (rutas y config locales) — ya en `.gitignore`
- `Makefile.local`, `.env`, binarios `odoo-mcp`

## Historial git

No debe existir `.cursor/mcp.json` en el historial (solo plantillas `mcp.json.*.example`).

Si reaparece en algún commit con rutas locales, purgar con:

```bash
git filter-repo --path .cursor/mcp.json --invert-paths --force
git remote add origin <url>
git push --force --all origin
git push --force --tags origin
```

Tras reescribir historial, sincroniza el espejo GitHub (force push o mirror) antes de publicar.

## Metadatos de commits

Los commits incluyen autor/nombre/email de `git config`. Usa un email público o el de GitHub (`noreply@users.noreply.github.com`) si no quieres exponer tu correo personal.

## Distribución

- **Binarios**: GitHub Releases (GoReleaser en cada tag).
- **Docker**: `ghcr.io/escribanoruben/odoo_mcp`.
- Guías: [INSTALL-MCP.md](INSTALL-MCP.md), [CLIENTES.md](CLIENTES.md).

## Tras publicar

- Rota la **API key de Odoo** si alguna vez crees que pudo filtrarse.
- No pegues secretos en issues ni en `mcp.json` del proyecto.

## Escaneo automático

- CI escanea el historial completo con **gitleaks** en cada push/PR.
- Escaneo local: `make leaks` (usa el tool `gitleaks` declarado en `go.mod`).
