## Context

`odoo-mcp` es un servidor MCP stdio en Go que habla con Odoo (proyectos y tareas) vía JSON-RPC. Tiene confirmación por elicitation, scope por workspace, snapshots git locales y distribución por Docker/Homebrew/Scoop/script. La auditoría de diciembre de 2026 encontró problemas concretos en confirmación, scope, backup, configuración, CI y documentación Windows.

El cambio se entrega en dos PRs:
1. PR de OpenSpec + `HANDOFF.md` (este documento y las specs).
2. PR de implementación que aplica los cambios y marca las tareas.

## Goals / Non-Goals

**Goals:**
- Endurecer la confirmación de escrituras: solo `accept` + `confirm: true` booleano.
- Permitir limpiar campos en `update_task` y validar inputs antes de Odoo.
- Filtrar scope en el dominio de Odoo (tareas, proyectos, etapas) sin filtrado tardío.
- Corregir integridad de backup: pre-mutación completa, stats, archivadas, catálogos, errores, concurrencia, validación de commit y directorio seguro.
- Alinear configuración TOML/env con la documentación y rechazar errores/typos.
- Endurecer CI/release/instalador: gofmt, vet, race, dependencia Docker, checksums, árbol limpio.
- README Windows-first con Scoop, API key de Odoo, proyecto concreto y verificación.

**Non-Goals:**
- Wizard `-setup`, CLI `config init`, `clients print` o `doctor` (issues #7/#33).
- Automatizar publicación del bucket Scoop o publicar en el bucket upstream.
- Restore automático de snapshots o re-subida de imágenes.
- Paginación completa de tareas más allá de los límites actuales.
- Limpiar duplicados históricos #22-#32 de Scoop.

## Decisions

### 1. Confirmación estricta y compatibilidad de tests
`decisionFromResult` exigirá `Action == "accept"` y `confirm, ok := res.Content["confirm"].(bool); ok && confirm`. El test existente que espera `accept sin content → nil` se actualizará para esperar error. La anotación de que la confirmación no es barrera de seguridad se mantiene, pero se elimina la ambigüedad del protocolo.

**Alternativa descartada:** aceptar `confirm` ausente como `true` por compatibilidad; no hay evidencia de clientes legítimos que lo necesiten y el esquema lo marca requerido.

### 2. Limpieza explícita en update_task
Se añaden `SetDescription bool` y `SetDateDeadline bool` (y se mantiene `SetUserIDs`/`SetTagIDs`/`SetColor`/`SetActive`). `update_task` construye el resumen de confirmación reflejando vaciados. `handleUpdateTask` valida que `uv` tenga algún campo antes de `guardWrite`. Se documenta en `createTaskSummary`/`SKILL.md`/tool description.

**Alternativa descartada:** usar `*string` en el struct de input; el SDK MCP genera JSON schema distinto y complica la ergonomía. Los flags booleanos son explícitos y compatibles con el estilo actual.

### 3. Filtrado en servidor
- `odoo.ListTasksParams` gana `ProjectIDs []int`; si `ProjectID > 0` se usa ese (`=`) y si no, `project_id in ProjectIDs` cuando haya scope.
- `Client.ListProjects` gana `ProjectIDs []int` o un nuevo `ListProjectsScoped`; `handleListProjects` pasa los IDs del scope y `ListProjects` agrega `id in [...]` al dominio.
- `handleListStages` deduplica por `id` en un mapa preservando orden.
- `handleGetTask`: se lee primero con campos mínimos (`id`, `project_id`) si hay scope, se valida acceso y solo entonces se lee el detalle completo; o se pasa un `allowedProjectIDs`/se consulta dominio. Se elige lectura mínima + lectura completa para minimizar cambios en `GetTask`.

**Por qué:** el filtro en memoria después de `limit` devuelve resultados incorrectos y consulta datos fuera de alcance.

### 4. Backup: cambios concretos
- `GuardBeforeUpdate` recibe tarea completa: en `handleUpdateTask`, cuando `opts.Backup != nil`, se lee con `includeDescription=true` (se reutiliza para scope si hace falta). Se documenta que el guard captura la tarea completa.
- Estadísticas: contadores locales por proyecto (`added`, `updated`, `removed`), `unchanged = len(remoteIDs) - added - updated` (los eliminados no están en remotos) y se suman al `SyncStats` global.
- Archivadas: `SearchTaskTimestamps` añade `context: map[string]interface{}{"active_test": false}` a `search_read`. Tests del cliente verifican el kwargs.
- Catálogos: `syncCatalogs` recorre `stage_id` y `personal_stage_type_id` con `odoo.StagePair` y recoge ambos IDs; poda `stages/`, `users/` y `tags/` eliminando ficheros `.json` cuyo ID no esté en el conjunto referenciado actual. Errores de `ReadDir`, `ReadFile`, `Remove` se devuelven o registran de forma visible.
- `index.json`: si existe y falla parseo, se devuelve error (no se resetea silenciosamente). `os.Remove` fallido devuelve error sin incrementar `removed`.
- Concurrencia: `Store.mu` protege `CreateSnapshot`, `GuardBeforeUpdate` y `runFirstWriteGuard` (cuidado con no bloquear si `CreateSnapshot` llama internamente a `runFirstWriteGuard`; usar mutex no reentrante y separar `createSnapshotLocked` o mutex específico).
- `commit`: regexp `^[0-9a-fA-F]{7,64}$` en `Store.GetTask`/`gitShowFile`; rechazar vacío con error claro si se pasa inválido (vacío sigue significando working tree).
- Directorio seguro: `ensureBackupDir` comprueba: si no existe → crear; si existe y tiene `.git` → ok; si existe y está vacío → ok; si existe con otros ficheros → error claro. No usar `git add -A` hasta pasar la comprobación.
- `.pre-mutation/`: `ensureGitRepo` escribe `.gitignore` con `.pre-mutation/` (si no existe) y el snapshot no lo commitea. Se documenta que la copia pre-mutación es local y no forma parte del commit; el usuario puede leerla en disco.
- `create_snapshot` sin `ReadOnlyHint` o con `ReadOnlyHint: false`.

### 5. Configuración
- `applyEnv`: `ODOO_MCP_BACKUP_KEEP` parsea int > 0 (error si inválido); `ODOO_MCP_BACKUP_GUARD_WRITES` asigna string (validado después); `ODOO_MCP_BACKUP_ENABLED` devuelve error si ParseBool falla; `ODOO_PROJECT_IDS` solo se aplica si `v != ""` (usar `os.Getenv` o LookupEnv + v).
- `Load`: usar `toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields()`; comprobar API de pelletier v2.
- Tests para todas las variables y claves desconocidas.
- `.gitignore`: añadir `.gitleaks-scan-comments/`.

### 6. CI, release y scripts
- `gofmt -w .` en el PR de implementación; CI comprueba `test -z "$(gofmt -l .)"` o `gofmt -l . | tee` con fallo.
- CI: `go vet ./...`, `go test -race ./...`.
- `release.yml`: `docker` job añade `needs: goreleaser`.
- `install-binary.sh`: obtener tag/versión y descargar `checksums-<version>.txt`; verificar con `sha256sum` o `shasum -a 256`; fallar si no coincide o falta. Para `latest`, extraer tag y versión del JSON de release; mantener compatibilidad con las variables actuales.
- `release.sh`: comprobar `git diff --quiet && git diff --cached --quiet` antes de tocar `main.go`; commit con `git commit -m ... -- "$MAIN_GO"`.
- Tests/verificación manual con shellcheck si está disponible.

### 7. README/docs Windows-first
Estructura propuesta de README:
1. Qué es y requisitos Odoo (Proyecto, API key).
2. Instalación en Windows con Scoop (sección principal): instalar Scoop (PowerShell, ExecutionPolicy), añadir bucket, `scoop install odoo-mcp`, `odoo-mcp -version`; actualizar.
3. Alternativas: Docker, Homebrew, script/macOS-Linux.
4. Obtener API key de Odoo paso a paso.
5. Crear `config.toml` (ruta Windows `%USERPROFILE%\.config\odoo-mcp\config.toml`; ejemplo TOML; permisos).
6. Probar conexión (`odoo-mcp -list-projects`).
7. Configurar un proyecto concreto: obtener ID, `ODOO_PROJECT_IDS` en `.cursor/mcp.json`/`.kiro/settings/mcp.json` del workspace con ejemplo Windows; semántica 1 vs varios.
8. Registrar en el cliente MCP (enlace a `docs/CLIENTES.md` y ejemplo Cursor/Kiro Windows).
9. Tools MCP (incluyendo backup si activado) y enlaces a docs.

Actualizar docs relacionadas para Windows y env vars de backup; `config.example.toml` con nota de permisos

## Risks / Trade-offs

| Riesgo | Mitigación |
|--------|------------|
| Tests existentes de confirmación/backup cambian de expectativa | Actualizar tests junto al código; documentar en PR |
| `GetTask` con dos lecturas en scope añade una llamada | Solo cuando scope está enlazado; la segunda lectura trae detalle completo y se justifica por seguridad |
| `active_test: false` aumenta tareas en snapshots | Es el comportamiento correcto para backup; puede crecer el repo, sigue siendo incremental por `write_date` |
| Poda de catálogos borra ficheros que el usuario quería conservar | Los catálogos son derivados de tareas del snapshot; se documenta |
| Validación estricta de commit rompe refs como `HEAD` | Se documenta que se usa SHA de `list_snapshots`; si se necesita ref se puede añadir después con allowlist segura |
| Verificación de checksum en Windows/WSL | El script es bash (Linux/macOS); Windows usa Scoop. Detectar `sha256sum` o `shasum` |
| Cambios de README muy grandes | Mantener enlaces y mover detalle a docs existentes sin duplicar en exceso |

## Migration Plan

- Los cambios de confirmación/validación pueden romper clientes que enviaban `accept` sin `confirm`; es un endurecimiento intencional y queda documentado en el changelog/PR.
- Los repos de backup existentes siguen funcionando (ya tienen `.git`); en el primer snapshot tras actualizar se creará `.gitignore` con `.pre-mutation/` si no existía y se dejarán de commitear esas copias.
- `get_snapshot_task` con `commit` deja de aceptar refs/opciones; usar SHA devuelto por `list_snapshots`.
- Variables de entorno de backup pasan a tener efecto; si alguien las tenía definidas con valores inválidos, `Load` fallará (comportamiento deseado).
- No hay migración de datos ni de configuración obligatoria.

## Open Questions

- Confirmar si `.pre-mutation/` debe seguir siendo local (propuesta) o versionarse en git. La spec asume local/no versionado.
- Confirmar si la validación de `commit` debe aceptar también tags/refs seguras además de SHA hexadecimal. La propuesta inicial restringe a SHA.
