# Releases y versionado

Usamos **[Semantic Versioning](https://semver.org/)** y **[Conventional Commits](https://www.conventionalcommits.org/)**, calculados con **[svu](https://svu.js.org)** (declarado como tool de Go en `go.mod`; se ejecuta con `go tool svu`).

## Cómo se calcula el bump

Commits en `main` **desde el último tag `v*`**:

| Mensaje | Versión |
|---------|---------|
| `fix:`, `perf:`, `revert:` | **patch** (0.0.x) |
| `feat:` | **minor** (0.x.0) |
| `feat!:` o pie `BREAKING CHANGE:` | **major** (x.0.0) |
| `chore:`, `docs:`, `ci:`, … | no cuenta (salvo breaking) |

Ejemplos:

```text
fix: corregir list_projects en MCP
feat: añadir list_users
feat!: cambiar nombres de herramientas MCP
chore(deps): actualizar go-sdk

BREAKING CHANGE: el campo X ya no existe
```

## Comandos

```bash
make next-version          # imprime la próxima versión (automático)
make next-version BUMP=minor   # fuerza minor sobre el último tag
make release-plan          # muestra tag actual, tipo de bump y versión
make release               # calcula versión, tag y push a Forgejo (el mirror replica a GitHub)
make release BUMP=patch    # fuerza patch (p. ej. solo chores que quieras publicar)
make release VERSION=1.2.3 # versión explícita (omite conventional)
```

El tag llega a GitHub vía el push mirror de Forgejo y dispara en Actions:

1. **GoReleaser** — binarios (Linux/macOS/Windows) y `checksums-*.txt` en GitHub Releases.
2. **Docker** — imagen en `ghcr.io/escribanoruben/odoo_mcp` (`latest` + semver).

Los usuarios actualizan con `scripts/install-binary.sh` o `docker pull …:latest`.

> **Primera release** (sin tags previos): `make release VERSION=0.1.0`. A partir de ahí
> `svu` calcula los bumps automáticamente desde el último tag.

## Flujo recomendado

1. Commits en `main` con prefijos `feat:` / `fix:`.
2. `make release-plan` para revisar.
3. `make release`.
4. Quedan publicados binarios (Releases), checksums e imagen GHCR.

### Probar GoReleaser en local (sin publicar)

```bash
go install github.com/goreleaser/goreleaser/v2@latest
goreleaser release --snapshot --clean
```

Forgejo (`origin`) es el remoto principal; GitHub es el espejo mantenido por el
push mirror de Forgejo (no hace falta remoto `github` local).
