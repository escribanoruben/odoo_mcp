## Why

La auditoría del repositorio detectó problemas de robustez y seguridad en la confirmación de escrituras, el filtrado por scope de proyectos, la integridad de los snapshots de backup, la carga de configuración y el pipeline de release. Además, el README no cubre bien el caso más habitual (usuario Windows con Scoop): falta explicar cómo instalar Scoop, obtener la API key de Odoo y configurar un proyecto concreto.

Cambios aditivos salvo donde se endurece el comportamiento de confirmación y validación; el servidor MCP sigue siendo compatible con los clientes actuales.

## What Changes

- **Confirmación estricta:** una escritura solo se ejecuta con `Action: "accept"` y `confirm: true` booleano; respuestas vacías o malformadas abortan.
- **`update_task`:** permite vaciar `description` y `date_deadline` explícitamente; rechaza actualizaciones sin campos antes de pedir confirmación; valida IDs/límites enteros.
- **Scope en servidor:** `list_tasks` y `list_projects` filtran en el dominio de Odoo (`project_id in [...]`, `id in [...]`) en lugar de filtrar tras aplicar `limit`; `list_task_stages` deduplica etapas compartidas; `get_task` comprueba el scope sin traer descripciones fuera de alcance.
- **Backup:** pre-mutación con descripción completa, estadísticas correctas por proyecto, sincronización explícita de archivadas, catálogos completos y podados, propagación de errores, serialización con mutex, validación de `commit` para git, directorio de backup seguro, anotación `ReadOnlyHint` correcta y decisión documentada sobre `.pre-mutation/`.
- **Configuración:** implementar `ODOO_MCP_BACKUP_KEEP` y `ODOO_MCP_BACKUP_GUARD_WRITES`, validar `ODOO_MCP_BACKUP_ENABLED`, no vaciar el scope TOML con `ODOO_PROJECT_IDS=""`, rechazar claves TOML desconocidas y documentar permisos de credenciales.
- **Calidad y release:** `gofmt` en todo el repo, CI con `gofmt`, `go vet` y `go test -race`, job Docker dependiente de GoReleaser, verificación de checksums en `install-binary.sh` y `release.sh` seguro ante árbol sucio.
- **README Windows-first:** guía completa de Scoop (instalación desde cero, bucket, install/update), obtención de API key de Odoo, ubicación de `config.toml` en Windows, cómo obtener el `project_id` y configurar un proyecto concreto con `ODOO_PROJECT_IDS`, y verificación con `-list-projects`.

## Capabilities

### New Capabilities

- `write-confirmation`: confirmación explícita de escrituras y validación de `update_task` e inputs.
- `project-scoping`: filtrado por scope de proyectos en Odoo y listados coherentes.
- `snapshot-backup`: integridad, concurrencia y seguridad de los snapshots git locales.
- `configuration`: carga de TOML/env validada y coherente con la documentación.
- `release-tooling`: checks de calidad en CI, release seguro y verificación de integridad del instalador.
- `windows-onboarding`: documentación de instalación Windows/Scoop, credenciales Odoo y proyecto concreto.

### Modified Capabilities

_(Ninguna — no existen specs previas en `openspec/specs/`.)_

## Impact

- `internal/tools`: `confirm.go`, `tools.go`, `backup.go`, `users.go`, `tags.go`, `task_view.go`.
- `internal/odoo`: `client.go`.
- `internal/backup`: `store.go`, `sync.go`, `git.go`, `manifest.go`.
- `internal/config`: `config.go`, `backup.go`.
- `scripts/`: `install-binary.sh`, `release.sh`; `Makefile` si aplica.
- `.github/workflows/`: `ci.yml`, `release.yml`.
- Documentación: `README.md`, `docs/CLIENTES.md`, `docs/INSTALL-MCP.md`, `docs/INSTALL-BINARY.md`, `docs/WORKSPACE-SCOPING.md`, `docs/BACKUP-SNAPSHOTS.md`, `config.example.toml`, `config/odoo-mcp.env.example`, `.cursor/*.example`.

## Issues

- #34 fix: integridad y robustez de snapshots/backup
- #36 docs: README orientado a Windows (Scoop) y onboarding de Odoo
- #37 fix: configuración TOML/env coherente y validada
- #38 chore: calidad CI, release y scripts de instalación
- #39 fix: confirmación estricta y semántica de update_task
- #40 fix: aplicar scope de proyectos en Odoo y deduplicar listados

## Fuera de alcance

- Wizard interactivo `-setup` o CLI `config init`, `clients print`, `doctor` (issues #7 y #33).
- Rediseño del bucket Scoop o publicación en el bucket main de Scoop; solo documentar el bucket existente.
- Restaurar snapshots automáticamente o re-subir imágenes.
- Paginación completa de project.task más allá de los límites actuales.
- Soporte de nuevos clientes MCP no documentados ya en `docs/CLIENTES.md`.
- Limpieza de los issues duplicados #22-#32 de Scoop (se puede hacer como tarea administrativa aparte).
