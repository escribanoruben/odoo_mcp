# Instalación en un comando de odoo-mcp (vía Docker) en Windows:
#
#   irm https://raw.githubusercontent.com/OWNER/odoo_mcp/main/scripts/setup.ps1 | iex
#
# Equivalente Windows de scripts/setup.sh: verifica Docker/Podman → baja la
# imagen → asistente interactivo (odoo-mcp -setup) → registra en los clientes
# detectados vía sus CLIs. Los prompts funcionan con `irm | iex` porque
# Read-Host lee del terminal, no del pipeline.
#Requires -Version 5.1
$ErrorActionPreference = "Stop"

$Image = $env:ODOO_MCP_IMAGE
if (-not $Image) { $Image = "ghcr.io/escribanoruben/odoo_mcp:latest" }
$ConfigDir = $env:ODOO_MCP_CONFIG_DIR
if (-not $ConfigDir) { $ConfigDir = Join-Path $env:USERPROFILE ".config\odoo-mcp" }

Write-Host "== Instalación de odoo-mcp =="

# --- 1. Runtime de contenedores -------------------------------------------------
$runtime = $null
foreach ($rt in @("docker", "podman")) {
    if (Get-Command $rt -ErrorAction SilentlyContinue) { $runtime = $rt; break }
}
if (-not $runtime) {
    [Console]::Error.WriteLine("ERROR: no encuentro 'docker' ni 'podman' en el PATH.")
    exit 1
}
& $runtime info *> $null
if ($LASTEXITCODE -ne 0) {
    [Console]::Error.WriteLine("ERROR: '$runtime' está instalado pero no responde (¿daemon/arrancado?).")
    exit 1
}
Write-Host "-- runtime: $runtime"

# --- 2. Imagen ------------------------------------------------------------------
Write-Host "-- descargando imagen $Image…"
& $runtime pull $Image *> $null
if ($LASTEXITCODE -ne 0) {
    [Console]::Error.WriteLine("ERROR: no pude descargar la imagen. ¿Existe la release? ¿Está el repo público?")
    exit 1
}

# --- 3. Asistente (escribe config.toml en el host) -------------------------------
New-Item -ItemType Directory -Force -Path $ConfigDir | Out-Null
& $runtime run -it --rm `
    -v "${ConfigDir}:/config" `
    -e "ODOO_MCP_HOST_CONFIG=$ConfigDir" `
    -e "ODOO_MCP_IMAGE=$Image" `
    $Image -setup -config /config/config.toml

Write-Host ""
Write-Host "== Registrar en clientes =="

function Ask($msg) {
    $r = Read-Host "$msg [s/n]"
    return $r -match '^[sSyY]'
}

$serverArgs = @("run", "--cap-drop=ALL", "--security-opt", "no-new-privileges", "-i", "--rm", "--env-file", (Join-Path $ConfigDir "odoo-mcp.env"), $Image)

# Kiro CLI
if (Get-Command kiro-cli -ErrorAction SilentlyContinue) {
    if (Ask "Kiro CLI detectado. ¿Registrar?") {
        $joined = ($serverArgs | ForEach-Object { $_ -replace ",", "\," }) -join ","
        kiro-cli mcp add --name odoo --scope global --command $runtime --args $joined
        if ($LASTEXITCODE -eq 0) { Write-Host "   ✔ kiro-cli: registrado" }
    }
}

# Claude Code
if (Get-Command claude -ErrorAction SilentlyContinue) {
    if (Ask "Claude Code detectado. ¿Registrar?") {
        claude mcp remove odoo 2>$null
        claude mcp add odoo -- $runtime @serverArgs
        if ($LASTEXITCODE -eq 0) { Write-Host "   ✔ claude: registrado" }
    }
}

# Codex
if (Get-Command codex -ErrorAction SilentlyContinue) {
    if (Ask "Codex detectado. ¿Registrar?") {
        codex mcp remove odoo 2>$null
        codex mcp add odoo -- $runtime @serverArgs
        if ($LASTEXITCODE -eq 0) { Write-Host "   ✔ codex: registrado" }
    }
}

# OpenCode
if (Get-Command opencode -ErrorAction SilentlyContinue) {
    if (Ask "OpenCode detectado. ¿Registrar?") {
        $joined = ($serverArgs | ForEach-Object { $_ -replace ",", "\," }) -join ","
        opencode mcp add odoo --command $runtime --args $joined
        if ($LASTEXITCODE -eq 0) { Write-Host "   ✔ opencode: registrado" }
    }
}

# Cursor: deep link oficial (genera y muestra el enlace)
if ((Get-Command cursor -ErrorAction SilentlyContinue) -or (Test-Path "$env:USERPROFILE\.cursor")) {
    if (Ask "Cursor detectado. ¿Generar su enlace de instalación?") {
        # En el JSON las rutas van con barras forward (válido para Docker Desktop en Windows)
        $cfgJson = ($ConfigDir -replace '\\', '/') + "/odoo-mcp.env"
        $json = '{"name":"odoo","command":"' + $runtime + '","args":["run","--cap-drop=ALL","--security-opt","no-new-privileges","-i","--rm","--env-file","' + $cfgJson + '","' + $Image + '"]}'
        $b64 = [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($json))
        Write-Host "Abre este enlace (o cópialo en el navegador):"
        Write-Host "  cursor://anysphere.cursor-deeplink/mcp/install?name=odoo&config=$b64"
    }
}

Write-Host ""
Write-Host "Listo. Recuerda reiniciar/recargar el cliente para ver el servidor 'odoo'."
