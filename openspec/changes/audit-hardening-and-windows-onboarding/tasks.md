## 1. Confirmación y semántica de escritura (#39)

- [ ] 1.1 `decisionFromResult`: exigir `Action == "accept"` y `confirm` booleano `true`; actualizar tests de `confirm_e2e_test.go` y `tools_test.go`
- [ ] 1.2 Añadir `SetDescription`/`SetDateDeadline` (y validación de al menos un campo) en `updateTaskInput`, `handleUpdateTask`, `updateTaskSummary`, resumen y descripción de tool
- [ ] 1.3 Validar enteros/rangos en inputs MCP (`task_id`, `project_id`, `assigned_user_id`, `tag_ids`, `limit`) y añadir tests de valores decimales/negativos
- [ ] 1.4 Tests de `decisionFromResult` para `confirm` ausente, string, `true` y `false`

## 2. Scope en servidor y listados (#40)

- [ ] 2.1 Añadir `ProjectIDs []int` a `ListTasksParams` y aplicarlo en el dominio de `Client.ListTasks`
- [ ] 2.2 Añadir filtro `id in [...]` en `Client.ListProjects` y pasar scope desde `handleListProjects`
- [ ] 2.3 Actualizar `handleListTasks` para usar `ProjectIDs` del scope en vez de filtrar en memoria
- [ ] 2.4 Deduplicar etapas por ID en `handleListStages`
- [ ] 2.5 Comprobar scope en `handleGetTask` con lectura mínima previa (project_id) antes de leer detalle
- [ ] 2.6 Tests de cliente/handlers: scope múltiple, límite, proyecto fuera de scope y etapas compartidas

## 3. Backup: integridad y robustez (#34)

- [ ] 3.1 `GuardBeforeUpdate` recibe tarea con descripción completa (`GetTask(..., true)` cuando backup activo) y test
- [ ] 3.2 Corregir `SyncStats` por proyecto y fórmula de `unchanged`; tests con altas/bajas/varios proyectos
- [ ] 3.3 `SearchTaskTimestamps` incluye archivadas (`active_test: false`) y test del contexto/kwargs
- [ ] 3.4 `syncCatalogs`: exportar `stage_id` y `personal_stage_type_id`, podar obsoletos en stages/users/tags y propagar errores
- [ ] 3.5 Propagar errores de lectura de `index.json` y de `os.Remove`; test
- [ ] 3.6 Serializar `CreateSnapshot`/`GuardBeforeUpdate`/`runFirstWriteGuard` con mutex sin deadlock; test de concurrencia básico
- [ ] 3.7 Validar `commit` como SHA hex 7–64 en `Store.GetTask`/`gitShowFile`; test con opciones y valor válido
- [ ] 3.8 Comprobar directorio de backup seguro antes de `git init`/`add -A`; test con directorio con ficheros ajenos
- [ ] 3.9 Excluir `.pre-mutation/` del repo git (`.gitignore`) y actualizar `docs/BACKUP-SNAPSHOTS.md`
- [ ] 3.10 Corregir anotación `ReadOnlyHint` de `create_snapshot` y test de metadatos si aplica

## 4. Configuración (#37)

- [ ] 4.1 Implementar `ODOO_MCP_BACKUP_KEEP` y `ODOO_MCP_BACKUP_GUARD_WRITES` en `applyEnv` con validación
- [ ] 4.2 Error si `ODOO_MCP_BACKUP_ENABLED` no es bool válido
- [ ] 4.3 Ignorar `ODOO_PROJECT_IDS=""` para no borrar scope TOML
- [ ] 4.4 Rechazar claves TOML desconocidas con `DisallowUnknownFields`
- [ ] 4.5 Testear variables de entorno y TOML desconocido; documentar permisos en `config.example.toml`/README
- [ ] 4.6 Añadir `.gitleaks-scan-comments/` a `.gitignore`

## 5. CI, release y scripts (#38)

- [ ] 5.1 Ejecutar `gofmt -w .` y añadir comprobación de `gofmt -l` en CI
- [ ] 5.2 Añadir `go vet ./...` y `go test -race ./...` en CI
- [ ] 5.3 Añadir `needs: goreleaser` al job Docker de `release.yml`
- [ ] 5.4 Verificar SHA-256 en `install-binary.sh` contra `checksums-<version>.txt`
- [ ] 5.5 `release.sh`: abortar si árbol sucio y commitear solo `main.go`
- [ ] 5.6 Actualizar tabla de tools del README (backup) y referencias de documentación

## 6. README y onboarding Windows/Odoo (#36)

- [ ] 6.1 Reescribir sección de instalación con Windows/Scoop como opción principal paso a paso
- [ ] 6.2 Añadir guía de obtención de API key de Odoo y creación de `config.toml` en `%USERPROFILE%\.config\odoo-mcp\config.toml`
- [ ] 6.3 Añadir guía de proyecto concreto: `-list-projects` → `ODOO_PROJECT_IDS` en workspace Windows; ejemplo JSON/Toml
- [ ] 6.4 Añadir verificación (`-list-projects`), troubleshooting básico y nota de permisos de credenciales
- [ ] 6.5 Alinear `docs/CLIENTES.md`, `docs/INSTALL-MCP.md`, `docs/INSTALL-BINARY.md`, `docs/WORKSPACE-SCOPING.md` y `docs/BACKUP-SNAPSHOTS.md`
- [ ] 6.6 Revisar enlaces y comandos copiables (PowerShell y bash)

## 7. Verificación final

- [ ] 7.1 `gofmt -l .` vacío
- [ ] 7.2 `go vet ./...` y `go test -race ./...` pasan
- [ ] 7.3 `openspec validate --strict` pasa
- [ ] 7.4 Revisar diff completo y crear PR de implementación enlazando issues #34, #36, #37, #38, #39 y #40
