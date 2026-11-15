#!/usr/bin/env bash
# Instala odoo-mcp desde GitHub Releases en ~/.local/bin (o $INSTALL_DIR).
set -euo pipefail

REPO="${ODOO_MCP_GITHUB:-}"
VERSION="${ODOO_MCP_VERSION:-latest}"
INSTALL_DIR="${INSTALL_DIR:-${HOME}/.local/bin}"

usage() {
	cat <<'EOF'
Uso: install.sh [VERSION] [--repo OWNER/REPO]

Variables:
  ODOO_MCP_GITHUB   Repositorio en GitHub (p. ej. ruben/odoo_mcp)
  ODOO_MCP_VERSION  Tag sin 'v' o "latest"
  INSTALL_DIR       Destino del binario (defecto: ~/.local/bin)

Ejemplo:
  ODOO_MCP_GITHUB=ruben/odoo_mcp ./install.sh v0.1.0
EOF
}

while [[ $# -gt 0 ]]; do
	case "$1" in
		-h|--help) usage; exit 0 ;;
		--repo) REPO="$2"; shift 2 ;;
		v*) VERSION="${1#v}"; shift ;;
		*) VERSION="$1"; shift ;;
	esac
done

[[ -n "$REPO" ]] || { echo "ERROR: indica --repo OWNER/REPO o ODOO_MCP_GITHUB" >&2; exit 1; }

case "$(uname -s)" in
	Linux)  GOOS=linux ;;
	Darwin) GOOS=darwin ;;
	*) echo "ERROR: SO no soportado: $(uname -s)" >&2; exit 1 ;;
esac

case "$(uname -m)" in
	x86_64|amd64) GOARCH=amd64 ;;
	aarch64|arm64) GOARCH=arm64 ;;
	*) echo "ERROR: arquitectura no soportada: $(uname -m)" >&2; exit 1 ;;
esac

if [[ "$VERSION" == "latest" ]]; then
	API="https://api.github.com/repos/${REPO}/releases/latest"
	VERSION="$(curl -fsSL "$API" | python3 -c 'import json,sys; print(json.load(sys.stdin)["tag_name"].lstrip("v"))')"
fi

ARCHIVE="odoo-mcp-${GOOS}-${GOARCH}.tar.gz"
URL="https://github.com/${REPO}/releases/download/v${VERSION}/${ARCHIVE}"

tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT

curl -fsSL "$URL" -o "${tmpdir}/${ARCHIVE}"
tar -xzf "${tmpdir}/${ARCHIVE}" -C "$tmpdir"
mkdir -p "$INSTALL_DIR"
install -m 0755 "${tmpdir}/odoo-mcp-${GOOS}-${GOARCH}/odoo-mcp" "${INSTALL_DIR}/odoo-mcp"

echo "Instalado: ${INSTALL_DIR}/odoo-mcp (v${VERSION})"
if ! command -v odoo-mcp >/dev/null 2>&1; then
	echo "Añade a PATH: export PATH=\"${INSTALL_DIR}:\$PATH\""
fi
