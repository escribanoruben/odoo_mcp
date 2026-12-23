## Purpose

Permitir que un usuario Windows sin experiencia previa instale odoo-mcp con Scoop, obtenga su API key de Odoo, configure un proyecto concreto y verifique la conexión siguiendo el README sin depender de documentación dispersa.

## ADDED Requirements

### Requirement: Guía Windows con Scoop paso a paso
El `README.md` SHALL incluir una sección Windows-first que explique instalar Scoop desde PowerShell (incluyendo ExecutionPolicy), añadir el bucket `escribanoruben/scoop-bucket`, instalar `odoo-mcp`, actualizarlo y verificar la versión con `odoo-mcp -version`.

#### Scenario: Usuario Windows sin Scoop
- **WHEN** un usuario Windows sigue el README desde cero
- **THEN** encontrará los comandos copiables para instalar Scoop, añadir el bucket e instalar odoo-mcp
- **AND** podrá comprobar la versión instalada

#### Scenario: Actualización con Scoop
- **WHEN** el usuario quiere actualizar odoo-mcp
- **THEN** el README SHALL indicar `scoop update odoo-mcp` (y `scoop update` si corresponde actualizar el bucket)

### Requirement: Obtención de API key de Odoo
El `README.md` SHALL explicar cómo generar una API key en Odoo (Preferencias/Mi perfil → Seguridad de la cuenta → Claves API → Nueva clave), indicar que el usuario suele ser el email de login, que la API key se pega como `api_key` y que no debe commitearse.

#### Scenario: Usuario crea credenciales
- **WHEN** el usuario sigue la guía de credenciales
- **THEN** sabrá obtener la API key y rellenar `url`, `database`, `username` y `api_key` en `config.toml`

### Requirement: Configuración de un proyecto concreto
El `README.md` SHALL explicar cómo obtener el ID del proyecto deseado (con `odoo-mcp -list-projects`) y cómo limitar el workspace a ese proyecto mediante `ODOO_PROJECT_IDS` en el `mcp.json` del workspace o `server.project_ids` en TOML, con ejemplos Windows y la semántica de uno frente a varios proyectos.

#### Scenario: Workspace Windows con un proyecto
- **WHEN** el usuario quiere limitar su repo al proyecto 42 en Windows
- **THEN** el README SHALL mostrar cómo obtener el ID 42 y configurar `ODOO_PROJECT_IDS: "42"` en el workspace
- **AND** SHALL mostrar una ruta Windows de ejemplo para config y MCP

### Requirement: Rutas y credenciales en Windows
La documentación SHALL indicar que en Windows la configuración por defecto vive en `%USERPROFILE%\\.config\\odoo-mcp\\config.toml`, cómo escribir rutas en JSON (barras invertidas escapadas o `/`), y cómo restringir permisos del fichero de credenciales.

#### Scenario: Ruta de config en ejemplo JSON
- **WHEN** el usuario copia el ejemplo de configuración MCP para Windows
- **THEN** el ejemplo SHALL usar una ruta válida de Windows y no una ruta `/home/TU_USUARIO/...` sin avisar

### Requirement: Verificación y troubleshooting básico
El README SHALL indicar cómo probar la conexión antes de registrar el cliente (`odoo-mcp -list-projects`), qué hacer si falla (revisar URL/database/usuario/API key, barra final, proyecto no visible) y cómo recargar el cliente MCP tras cambiar la configuración.

#### Scenario: Primera prueba de conexión
- **WHEN** el usuario termina de configurar `config.toml`
- **THEN** el README SHALL indicarle cómo ejecutar `odoo-mcp -list-projects` y qué salida esperar

### Requirement: Documentación relacionada coherente
Los documentos `docs/CLIENTES.md`, `docs/INSTALL-MCP.md`, `docs/INSTALL-BINARY.md` y `docs/WORKSPACE-SCOPING.md` SHALL ser coherentes con el README en rutas Windows, Scoop, variables de entorno y pasos de verificación; la tabla de tools del README SHALL incluir las tools de backup cuando estén disponibles.

#### Scenario: Enlaces desde README
- **WHEN** el usuario navega desde el README a las guías de instalación y clientes
- **THEN** las rutas y comandos SHALL ser coherentes con la guía principal y no contradecirla
