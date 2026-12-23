## Purpose

Hacer que la configuración TOML y las variables de entorno se carguen de forma coherente con la documentación, rechazando errores de configuración en lugar de ignorarlos silenciosamente y evitando sobrescrituras accidentales del scope.

## ADDED Requirements

### Requirement: Variables de entorno de backup completas
`ODOO_MCP_BACKUP_ENABLED`, `ODOO_MCP_BACKUP_DIR`, `ODOO_MCP_BACKUP_KEEP` y `ODOO_MCP_BACKUP_GUARD_WRITES` SHALL tener efecto sobre la configuración efectiva y coincidir con lo documentado en `docs/BACKUP-SNAPSHOTS.md` y `config/odoo-mcp.env.example`.

#### Scenario: Keep por entorno
- **WHEN** `ODOO_MCP_BACKUP_KEEP=7` está definido
- **THEN** `cfg.Backup.Keep` SHALL ser 7

#### Scenario: Guard writes por entorno
- **WHEN** `ODOO_MCP_BACKUP_GUARD_WRITES=full` está definido
- **THEN** `cfg.Backup.GuardWrites` SHALL ser `"full"` y validarse

#### Scenario: Guard writes inválido por entorno
- **WHEN** `ODOO_MCP_BACKUP_GUARD_WRITES=maybe`
- **THEN** `Load` MUST devolver error de validación

### Requirement: Validación de booleanos de entorno
Si `ODOO_MCP_BACKUP_ENABLED` está definido con un valor que no es booleano válido, `Load` MUST devolver error indicando la variable y el valor.

#### Scenario: Booleano inválido
- **WHEN** `ODOO_MCP_BACKUP_ENABLED=quizas`
- **THEN** `Load` MUST devolver error y MUST NOT continuar con backup desactivado silenciosamente

### Requirement: ODOO_PROJECT_IDS vacío no borra el scope TOML
Si `ODOO_PROJECT_IDS` está definida pero vacía, `Load` SHALL ignorarla y conservar `server.project_ids`/`server.project_id` del TOML. Un valor no vacío SHALL seguir sobrescribiendo el scope como hasta ahora.

#### Scenario: Env vacía con scope TOML
- **WHEN** el TOML define `project_ids = [42]` y el entorno define `ODOO_PROJECT_IDS=""`
- **THEN** el scope efectivo SHALL seguir siendo `[42]`

#### Scenario: Env con valor
- **WHEN** el TOML define `project_ids = [42]` y el entorno define `ODOO_PROJECT_IDS=57`
- **THEN** el scope efectivo SHALL ser `[57]`

### Requirement: TOML estricto
La carga del TOML SHALL rechazar claves desconocidas con un error que indique la clave o el problema, para evitar que typos como `confirm_write` o `gurd_writes` se ignoren y apliquen defaults no deseados.

#### Scenario: Clave desconocida en server
- **WHEN** el TOML contiene `confirm_write = "optional"` en lugar de `confirm_writes`
- **THEN** `Load` MUST devolver error de parseo

#### Scenario: TOML válido con claves conocidas
- **WHEN** el TOML contiene todas las claves documentadas
- **THEN** `Load` SHALL completar sin error

### Requirement: Permisos de credenciales documentados
La documentación de configuración (`README.md`, `config.example.toml` y ejemplos de `config/`) SHALL indicar que el fichero con API key debe ser privado del usuario (`chmod 600` en Unix; restringir herencia/ACL en Windows) y no debe commitearse.

#### Scenario: Usuario sigue la guía
- **WHEN** un usuario crea `config.toml` siguiendo la documentación
- **THEN** la guía SHALL indicar cómo restringir sus permisos y verificar que está en `.gitignore`
