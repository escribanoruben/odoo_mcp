#!/usr/bin/env bash
# Registra el servidor MCP odoo en clientes habituales (config global).
set -euo pipefail

CLIENT="${CLIENT:-all}"
SCOPE="${SCOPE:-global}"
REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"

if [[ -n "${ODOO_MCP_CONFIG:-}" ]]; then
	CONFIG="$ODOO_MCP_CONFIG"
else
	XDG="${XDG_CONFIG_HOME:-${HOME}/.config}"
	CONFIG="${XDG}/odoo-mcp/config.toml"
fi

usage() {
	cat <<EOF
Uso: CLIENT=cursor|kiro|cursor-project|opencode|codex|claude|copilot|all ./install-mcp.sh

Opciones por entorno:
  ODOO_MCP_CONFIG   Ruta al config.toml (defecto: ~/.config/odoo-mcp/config.toml)
  SCOPE             global (defecto) o project (solo .cursor / .vscode / .kiro en el cwd)
  SKIP_BINARY       1 = no intentar instalar odoo-mcp con install.sh

Pasos previos:
  1. Binario odoo-mcp en PATH (make install o scripts/install.sh)
  2. ~/.config/odoo-mcp/config.toml con credenciales Odoo
EOF
}

while [[ $# -gt 0 ]]; do
	case "$1" in
		-h|--help) usage; exit 0 ;;
		--client) CLIENT="$2"; shift 2 ;;
		*) CLIENT="$1"; shift ;;
	esac
done

ensure_config() {
	local dir
	dir="$(dirname "$CONFIG")"
	if [[ ! -f "$CONFIG" ]]; then
		mkdir -p "$dir"
		cp "${REPO_ROOT}/config.example.toml" "$CONFIG"
		chmod 600 "$CONFIG"
		echo "Creado $CONFIG — edítalo con URL, database, username y api_key de Odoo."
	fi
}

ensure_binary() {
	if command -v odoo-mcp >/dev/null 2>&1; then
		return 0
	fi
	if [[ "${SKIP_BINARY:-}" == "1" ]]; then
		echo "AVISO: odoo-mcp no está en PATH" >&2
		return 0
	fi
	if [[ -x "${REPO_ROOT}/odoo-mcp" ]]; then
		echo "AVISO: usa 'make install' o añade ${REPO_ROOT} al PATH" >&2
		return 0
	fi
	echo "ERROR: instala odoo-mcp primero (make install o scripts/install.sh)" >&2
	exit 1
}

mcp_entry_json() {
	python3 - "$CONFIG" <<'PY'
import json, sys
cfg = sys.argv[1]
print(json.dumps({
    "command": "odoo-mcp",
    "args": ["-config", cfg],
}))
PY
}

merge_mcp_servers() {
	local file="$1"
	local entry="$2"
	python3 - "$file" "$entry" <<'PY'
import json, os, re, sys

path, entry_json = sys.argv[1], sys.argv[2]
entry = json.loads(entry_json)
server = {"odoo": entry}

def load_jsonc(p):
    if not os.path.exists(p):
        return {}
    raw = open(p, encoding="utf-8").read()
    raw = re.sub(r"/\*.*?\*/", "", raw, flags=re.S)
    raw = re.sub(r"//.*?$", "", raw, flags=re.M)
    raw = raw.strip()
    if not raw:
        return {}
    return json.loads(raw)

def save_json(p, data):
    os.makedirs(os.path.dirname(p) or ".", exist_ok=True)
    with open(p, "w", encoding="utf-8") as f:
        json.dump(data, f, indent=2)
        f.write("\n")

data = load_jsonc(path)
if "mcpServers" not in data or not isinstance(data["mcpServers"], dict):
    data["mcpServers"] = {}
data["mcpServers"]["odoo"] = server["odoo"]
save_json(path, data)
print(path)
PY
}

install_opencode() {
	local file="${HOME}/.config/opencode/opencode.json"
	if [[ "$SCOPE" == "project" ]]; then
		file="${PWD}/opencode.json"
	fi
	python3 - "$file" "$CONFIG" <<'PY'
import json, os, re, sys
path, cfg = sys.argv[1], sys.argv[2]

def load_jsonc(p):
    if not os.path.exists(p):
        return {}
    raw = open(p, encoding="utf-8").read()
    raw = re.sub(r"/\*.*?\*/", "", raw, flags=re.S)
    raw = re.sub(r"//.*?$", "", raw, flags=re.M)
    raw = raw.strip()
    return json.loads(raw) if raw else {}

data = load_jsonc(path)
mcp = data.setdefault("mcp", {})
mcp["odoo"] = {
    "type": "local",
    "command": ["odoo-mcp", "-config", cfg],
    "enabled": True,
}
os.makedirs(os.path.dirname(path) or ".", exist_ok=True)
with open(path, "w", encoding="utf-8") as f:
    json.dump(data, f, indent=2)
    f.write("\n")
print(path)
PY
}

install_codex() {
	if command -v codex >/dev/null 2>&1; then
		codex mcp remove odoo 2>/dev/null || true
		codex mcp add odoo -- odoo-mcp -config "$CONFIG"
		echo "codex: registrado con CLI (codex mcp add)"
		return
	fi
	local file="${HOME}/.codex/config.toml"
	if [[ "$SCOPE" == "project" ]]; then
		file="${PWD}/.codex/config.toml"
	fi
	mkdir -p "$(dirname "$file")"
	if [[ -f "$file" ]] && grep -q '\[mcp_servers\.odoo\]' "$file"; then
		echo "codex: ya existe [mcp_servers.odoo] en $file"
		return
	fi
	cat >>"$file" <<EOF

[mcp_servers.odoo]
command = "odoo-mcp"
args = ["-config", "$CONFIG"]
EOF
	echo "codex: añadido a $file"
}

install_claude() {
	if ! command -v claude >/dev/null 2>&1; then
		echo "claude: CLI no encontrada; añade manualmente: claude mcp add odoo -- odoo-mcp -config $CONFIG"
		return
	fi
	claude mcp remove odoo 2>/dev/null || true
	claude mcp add odoo -- odoo-mcp -config "$CONFIG"
	echo "claude: registrado con claude mcp add"
}

install_json_client() {
	local name="$1"
	local file="$2"
	local entry
	entry="$(mcp_entry_json)"
	merge_mcp_servers "$file" "$entry"
	echo "${name}: actualizado $file"
}

run_client() {
	case "$1" in
		cursor)
			if [[ "$SCOPE" == "project" ]]; then
				install_json_client "cursor" "${PWD}/.cursor/mcp.json"
			else
				install_json_client "cursor" "${HOME}/.cursor/mcp.json"
			fi
			;;
		kiro)
			if [[ "$SCOPE" == "project" ]]; then
				install_json_client "kiro" "${PWD}/.kiro/settings/mcp.json"
			else
				install_json_client "kiro" "${HOME}/.kiro/settings/mcp.json"
			fi
			;;
		copilot|vscode)
			if [[ "$SCOPE" == "project" ]]; then
				install_json_client "copilot" "${PWD}/.vscode/mcp.json"
			else
				install_json_client "copilot" "${HOME}/.vscode/mcp.json"
			fi
			;;
		opencode) install_opencode ;;
		codex) install_codex ;;
		claude) install_claude ;;
		*)
			echo "Cliente desconocido: $1" >&2
			exit 1
			;;
	esac
}

ensure_config
ensure_binary

case "$CLIENT" in
	all)
		for c in cursor kiro opencode codex claude copilot; do
			run_client "$c" || true
		done
		;;
	*)
		run_client "$CLIENT"
		;;
esac

echo ""
echo "Reinicia el cliente o recarga MCP. Prueba: odoo-mcp -list-projects"
