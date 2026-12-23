## Purpose

Asegurar que el código esté formateado y verificado en CI, que una release no publique imágenes Docker si fallan los tests, y que los scripts de instalación y publicación reduzcan el riesgo de ejecutar artefactos corruptos o commits accidentales.

## ADDED Requirements

### Requirement: CI comprueba formato, vet y race
El workflow de CI SHALL ejecutar `gofmt -l` (fallando si hay ficheros sin formatear), `go vet ./...` y `go test -race ./...`, además de las comprobaciones existentes de `go mod tidy`, gitleaks y build Docker.

#### Scenario: Fichero sin gofmt
- **WHEN** un PR introduce un fichero Go sin formatear
- **THEN** el job de CI MUST fallar indicando el fichero

#### Scenario: PR correcto
- **WHEN** el código está formateado, vet limpio y tests con race pasan
- **THEN** CI SHALL completar con éxito

### Requirement: Docker de release depende de GoReleaser
En `release.yml`, el job que publica la imagen Docker SHALL depender del job `goreleaser` (o ejecutar los tests equivalentes) para que un fallo de tests/hook de GoReleaser impida publicar la imagen del tag.

#### Scenario: Tests fallan en un tag
- **WHEN** se empuja un tag `v*` y falla `go test ./...` en el hook de GoReleaser
- **THEN** el job Docker MUST NOT publicar la imagen

### Requirement: Instalador verifica checksum SHA-256
`scripts/install-binary.sh` SHALL descargar el fichero `checksums-<version>.txt` de la release correspondiente y verificar el SHA-256 del archivo descargado antes de extraerlo e instalarlo. Si no puede verificar o el hash no coincide, MUST abortar sin instalar.

#### Scenario: Hash correcto
- **WHEN** el usuario ejecuta el script y el checksum coincide con el archivo
- **THEN** el script SHALL extraer e instalar el binario

#### Scenario: Hash incorrecto
- **WHEN** el checksum descargado no coincide con el archivo
- **THEN** el script MUST salir con error y MUST NOT instalar el binario

### Requirement: release.sh falla con árbol de trabajo sucio
`scripts/release.sh` SHALL comprobar que no hay cambios sin commitear ni staged antes de modificar `main.go`, y al commitear la versión SHALL incluir únicamente `main.go` para no arrastrar cambios ajenos.

#### Scenario: Cambios locales sin commitear
- **WHEN** hay cambios en tracked files y se ejecuta `release.sh`
- **THEN** el script MUST abortar antes de crear tag o commit

#### Scenario: Release limpia
- **WHEN** el árbol tracked está limpio y los tests pasan
- **THEN** el script SHALL actualizar `main.go`, commitear solo ese fichero, crear el tag y hacer push

### Requirement: Repositorio limpio y .gitignore actualizado
El repositorio SHALL ignorar artefactos locales de escaneo como `.gitleaks-scan-comments/` (si no se eliminan) para que no aparezcan como cambios sin trackear en el flujo normal.

#### Scenario: Ejecución de gitleaks local
- **WHEN** una herramienta local crea `.gitleaks-scan-comments/`
- **THEN** `git status` MUST NOT mostrarlo como fichero pendiente de commit
