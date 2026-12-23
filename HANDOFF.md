# Handoff: auditoría y correcciones de odoo-mcp

Documento para retomar con contexto limpio. Resume la auditoría de código/documentación/CI de diciembre de 2026, agrupa los arreglos en issues de Forgejo y fija el orden de implementación.

- Repo: `ruben/odoo_mcp` (Forgejo origin; espejo GitHub `escribanoruben/odoo_mcp`)
- OpenSpec change: [`audit-hardening-and-windows-onboarding`](openspec/changes/audit-hardening-and-windows-onboarding/)
- Issues: [#34](https://forgejo-kilvin.gila-spectrum.ts.net/ruben/odoo_mcp/issues/34) (backup), [#36](https://forgejo-kilvin.gila-spectrum.ts.net/ruben/odoo_mcp/issues/36) (README Windows/Odoo), [#37](https://forgejo-kilvin.gila-spectrum.ts.net/ruben/odoo_mcp/issues/37) (config), [#38](https://forgejo-kilvin.gila-spectrum.ts.net/ruben/odoo_mcp/issues/38) (CI/release/scripts), [#39](https://forgejo-kilvin.gila-spectrum.ts.net/ruben/odoo_mcp/issues/39) (confirmación/update_task), [#40](https://forgejo-kilvin.gila-spectrum.ts.net/ruben/odoo_mcp/issues/40) (scope)
- PR 1: OpenSpec change + este handoff (solo documentación)
- PR 2: implementación de #34, #36, #37, #38, #39 y #40 (esta rama se apilará sobre la PR 1)

## Estado de partida

- `go test ./...` y `go vet ./...` pasan en `main` (commit `6a76584`).
- `gofmt -l .` marca 23 ficheros sin formatear.
- Issues abiertos ya existentes: #7/#33 (wizard/CLI) y #22-#32 (duplicados de distribución Scoop; no forman parte de este handoff).
- En la raíz hay un repo git anidado sin trackear `.gitleaks-scan-comments/`; no commitearlo.
- `config.toml` local está en `.gitignore` pero con permisos 644; contiene una API key local. No tocarlo ni commitearlo.

## Resumen de hallazgos y confianza

Los detalles completos están en las specs del change. Confianza:

| Área | Hallazgo | Confianza |
|------|----------|-----------|
| Confirmación | `decisionFromResult` acepta `accept` sin `confirm: true` (test lo fija) | Hecho 100 %; recomendación clara |
| Scope | `list_tasks`/`list_projects` filtran después de `limit` en Odoo | 100 % |
| Backup | Pre-mutación sin `description`; stats `unchanged` mal; archivadas omitidas; catálogos incompletos/sin podar; errores ignorados; sin mutex; `commit` sin validar; directorio existente no seguro; `ReadOnlyHint` incorrecto | Hecho 95–100 %; archivadas depende de `active_test` de Odoo (~85 %) |
| Config | Env de backup documentadas sin implementar; `ODOO_PROJECT_IDS=""` borra scope TOML; bool inválido y TOML desconocido silenciosos | Hecho 100 %; `DisallowUnknownFields` ~85 % hasta compilar |
| CI/release | Sin gofmt/vet/race; Docker de release no depende de GoReleaser; instalador sin checksums; release.sh sin árbol limpio | 100 % |
| Docs | README sin guía Windows/Scoop completa, API key Odoo ni proyecto concreto | 100 % |

## Orden de implementación sugerido (PR 2)

1. **#39 Confirmación/inputs**: cambio pequeño y aislado; actualizar tests que fijaban el comportamiento permisivo.
2. **#40 Scope**: añadir `ProjectIDs` a `ListTasksParams`, filtro en `ListProjects`, dedupe de etapas, comprobar `get_task` con lectura mínima.
3. **#37 Config**: env de backup, `ODOO_PROJECT_IDS` vacío, TOML estricto, tests, `.gitignore`.
4. **#34 Backup**: pre-mutación completa, stats, `active_test: false`, catálogos (ambas etapas/poda), errores, mutex, validación de `commit`, directorio seguro, `.pre-mutation/` fuera de git, `ReadOnlyHint`.
5. **#38 CI/release/scripts**: `gofmt -w .`, CI con gofmt/vet/race, `needs: goreleaser`, checksum en instalador, `release.sh` seguro, README tabla tools.
6. **#36 Docs Windows/Odoo**: README Windows-first con Scoop, API key Odoo, config Windows, `caso proyecto concreto con ODOO_PROJECT_IDS`, verificación y docs relacionadas.

## Criterios de “hecho”

- `openspec validate --strict` pasa (este change).
- `gofmt -l .` vacío.
- `go vet ./...` y `go test -race ./...` pasan.
- Tests nuevos para confirmación estricta, scope múltiple, backup (stats/pre-mutación/catálogos/commit/directorio) y configuración.
- README permite a un usuario Windows sin Scoop instalarlo, instalar odoo-mcp, obtener API key, configurar `config.toml`, obtener el ID de proyecto y limitar el workspace a un proyecto.
- PR 2 referencia y cierra #34, #36, #37, #38, #39 y #40.

## Verificación rápida

```bash
gofmt -l .
go vet ./...
go test -race ./...
openspec validate --strict
openspec status --change audit-hardening-and-windows-onboarding
```

## Notas y decisiones abiertas

- `.pre-mutation/` se excluye del repo git mediante `.gitignore` del backup; si el usuario prefiere versionarlo, cambiar la spec y el diseño antes de implementar.
- `get_snapshot_task` restringe `commit` a SHA hexadecimal 7–64; no acepta `HEAD`/tags en esta iteración.
- El bucket `escribanoruben/scoop-bucket` existe y publica `odoo-mcp` 0.5.0 con autoupdate; la guía Windows debe reflejar `scoop bucket add escribanoruben https://github.com/escribanoruben/scoop-bucket`, `scoop install escribanoruben/odoo-mcp` (o `scoop install odoo-mcp` tras añadir bucket) y `scoop update odoo-mcp`.
- En Windows la config por defecto es `%USERPROFILE%\.config\odoo-mcp\config.toml` (misma lógica Go `UserHomeDir` + `.config`).
- Los issues #22-#32 son duplicados de Scoop; no tocarlos en este trabajo salvo decisión aparte.
