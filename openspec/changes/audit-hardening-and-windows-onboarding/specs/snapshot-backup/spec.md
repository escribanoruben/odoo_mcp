## Purpose

Mantener la integridad y la seguridad de los snapshots git locales utilizados como backup antes de mutaciones, garantizando que reflejen correctamente tareas activas y archivadas, catálogos completos y métricas fiables, y que no comprometan ficheros ajenos ni sufran carreras.

## ADDED Requirements

### Requirement: Pre-mutación completa antes de update_task
Antes de ejecutar `update_task` con backup activo en modo `light` o `full`, el sistema SHALL guardar en `.pre-mutation/<task_id>.json` la tarea previa incluyendo `description` completa y todos los campos relevantes. Si no puede leerse la tarea completa o escribir la copia, la actualización MUST abortarse sin escribir en Odoo.

#### Scenario: Actualización de descripción con guard light
- **WHEN** el backup está activo, `guard_writes = "light"` y se actualiza la `description` de una tarea
- **THEN** `.pre-mutation/<task_id>.json` SHALL contener la descripción anterior
- **AND** la escritura en Odoo SHALL ejecutarse solo tras escribir la copia

#### Scenario: Fallo al guardar pre-mutación
- **WHEN** no se puede escribir `.pre-mutation/<task_id>.json`
- **THEN** `update_task` MUST devolver error y MUST NOT llamar a Odoo

### Requirement: Estadísticas de sincronización exactas
El snapshot SHALL calcular `added`, `updated`, `removed` y `unchanged` por proyecto sin mezclar contadores acumulados entre proyectos ni restar `removed` de `unchanged`. La suma final SHALL coincidir con las tareas remotas y las operaciones efectivamente realizadas.

#### Scenario: Tarea eliminada con otra sin cambios
- **WHEN** un proyecto tenía 2 tareas y una desaparece en el remoto
- **THEN** el snapshot SHALL reportar `removed: 1` y `unchanged: 1`

#### Scenario: Varios proyectos en un snapshot
- **WHEN** el snapshot sincroniza dos proyectos con altas en el primero y ninguna en el segundo
- **THEN** las métricas del segundo MUST NOT verse alteradas por las altas del primero

### Requirement: Sincronización de tareas archivadas
La obtención de tareas para snapshot SHALL incluir tareas activas y archivadas de los proyectos del scope, usando el contexto o dominio adecuado de Odoo (`active_test: false` o equivalente). Una tarea archivada que sigue existiendo en Odoo MUST NOT eliminarse del snapshot por desaparecer del listado activo.

#### Scenario: Tarea archivada en Odoo
- **WHEN** una tarea existente pasa a `active = false`
- **THEN** el snapshot SHALL conservarla en `projects/<pid>/tasks/<tid>.json`
- **AND** su entrada de índice SHALL reflejar `active: false`

### Requirement: Catálogos de etapas, usuarios y etiquetas completos y podados
El snapshot SHALL exportar todas las etapas referenciadas por `stage_id` y `personal_stage_type_id` de cada tarea, además de usuarios y etiquetas referenciados. Los ficheros de `stages/`, `users/` y `tags/` que ya no estén referenciados por ninguna tarea del snapshot MUST eliminarse del árbol.

#### Scenario: Tarea con dos etapas distintas
- **WHEN** una tarea tiene `stage_id` y `personal_stage_type_id` con IDs diferentes
- **THEN** `stages/` SHALL contener ambos ficheros

#### Scenario: Etiqueta deja de usarse
- **WHEN** una etiqueta ya no está referenciada por ninguna tarea exportada
- **THEN** su fichero en `tags/` MUST eliminarse del snapshot

### Requirement: Propagación de errores de índice y borrado
Los errores al leer `index.json` o al eliminar tareas/catálogos obsoletos MUST propagarse o registrarse de forma visible; un borrado fallido MUST NOT incrementar `removed` como si hubiera tenido éxito ni dejar el índice incoherente.

#### Scenario: Error al borrar fichero de tarea
- **WHEN** `os.Remove` falla al eliminar una tarea obsoleta
- **THEN** el snapshot SHALL devolver error o registrar el fallo sin contabilizarla como eliminada

### Requirement: Serialización de operaciones sobre el repositorio
Las operaciones que modifican el repositorio de backup (`CreateSnapshot`, guard de primera escritura y escritura de pre-mutación) SHALL serializarse con un mutex para evitar corrupción de ficheros, índice git o commits concurrentes.

#### Scenario: Dos snapshots concurrentes
- **WHEN** dos llamadas solicitan snapshot al mismo tiempo en el mismo Store
- **THEN** se ejecutarán secuencialmente sin corromper el repo
- **AND** cada una SHALL devolver un resultado consistente

### Requirement: Validación de commit en get_snapshot_task
El parámetro `commit` de `get_snapshot_task` SHALL validarse como SHA hexadecimal de 7 a 64 caracteres antes de pasarlo a `git show`. Cualquier valor con opciones (`--...`), espacios o caracteres no hexadecimales MUST rechazarse sin invocar git.

#### Scenario: Commit válido
- **WHEN** el cliente solicita una tarea con un SHA de 40 caracteres hexadecimales
- **THEN** el sistema SHALL ejecutar `git show` con ese commit

#### Scenario: Commit con opciones
- **WHEN** el cliente envía un commit como `--output=/tmp/x`
- **THEN** la tool MUST devolver error de validación y MUST NOT ejecutar git

### Requirement: Directorio de backup seguro
Antes de inicializar un repositorio git en `backup.dir`, el sistema SHALL comprobar que el directorio no existe, está vacío o ya es un repositorio de backup con `.git`. Si contiene ficheros ajenos sin `.git`, MUST devolver error y MUST NOT ejecutar `git init` ni `git add -A`.

#### Scenario: Directorio vacío o nuevo
- **WHEN** `backup.dir` no existe o está vacío
- **THEN** el sistema SHALL crear/inicializar el repo y continuar

#### Scenario: Directorio con ficheros ajenos
- **WHEN** `backup.dir` existe con ficheros y sin `.git`
- **THEN** el sistema MUST devolver error sin inicializar git ni versionar esos ficheros

### Requirement: Tratamiento explícito de .pre-mutation
`.pre-mutation/` SHALL estar excluido del control de versiones del repo de backup (`.gitignore`) o, si se decide versionarlo, MUST documentarse y probarse explícitamente. Por defecto no SHALL commitearse en los snapshots.

#### Scenario: Snapshot tras un update_task
- **WHEN** se escribe `.pre-mutation/<id>.json` y después se ejecuta `create_snapshot`
- **THEN** el commit del snapshot MUST NOT incluir `.pre-mutation/`

### Requirement: Anotación MCP correcta para create_snapshot
La tool `create_snapshot` SHALL declarar `ReadOnlyHint: false` (o no declarar solo lectura), ya que escribe ficheros y crea commits en el repositorio local.

#### Scenario: Metadatos de tool
- **WHEN** el cliente lista las tools MCP disponibles
- **THEN** `create_snapshot` MUST NOT aparecer como solo lectura
