#!/usr/bin/env bash
# Instala o actualiza el binario odoo-mcp desde GitHub Releases (artefactos de GoReleaser).
#
#   curl -fsSL https://raw.githubusercontent.com/OWNER/odoo_mcp/main/scripts/install-binary.sh | sh
#
# Variables opcionales:
#   ODOO_MCP_GITHUB_REPO  (por defecto escribanoruben/odoo_mcp)
#   ODOO_MCP_VERSION      latest | v1.2.3 | 1.2.3
#   INSTALL_DIR           (por defecto ~/.local/bin)
set -euo pipefail

REPO="${ODOO_MCP_GITHUB_REPO:-escribanoruben/odoo_mcp}"
VERSION="${ODOO_MCP_VERSION:-latest}"
INSTALL_DIR="${INSTALL_DIR:-${HOME}/.local/bin}"
API="https://api.github.com/repos/${REPO}/releases"

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m)"
case "$arch" in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*)
		echo "ERROR: arquitectura no soportada: $(uname -m)" >&2
		exit 1
		;;
esac
case "$os" in
	linux) ;;
	darwin) ;;
	*)
		echo "ERROR: sistema no soportado por este script: $os (usa GitHub Releases para Windows)" >&2
		exit 1
		;;
esac

if [ "$VERSION" = "latest" ]; then
	release_json="$(curl -fsSL "${API}/latest")"
	tag="$(printf '%s' "$release_json" | grep -Eo '"tag_name"[[:space:]]*:[[:space:]]*"[^"]+"' | head -1 | sed -E 's/.*"([^"]+)"$/\1/')"
	ver="${tag#v}"
	pattern="\"browser_download_url\"[[:space:]]*:[[:space:]]*\"[^\"]+odoo-mcp_${ver}_${os}_${arch}\\.tar\\.gz\""
else
	ver="${VERSION#v}"
	tag="v${ver}"
	release_json="$(curl -fsSL "${API}/tags/${tag}")"
	pattern="\"browser_download_url\"[[:space:]]*:[[:space:]]*\"[^\"]+odoo-mcp_${ver}_${os}_${arch}\\.tar\\.gz\""
fi

if [ -z "${tag:-}" ] || [ -z "${ver:-}" ]; then
	echo "ERROR: no pude resolver la versión/tag de la release (${VERSION})." >&2
	exit 1
fi

asset_url="$(printf '%s' "$release_json" | grep -Eo "$pattern" | head -1 | sed -E 's/.*"browser_download_url"[[:space:]]*:[[:space:]]*"([^"]+)".*/\1/')"

if [ -z "${asset_url:-}" ]; then
	echo "ERROR: no encontré release para ${os}/${arch} (repo=${REPO}, version=${VERSION})." >&2
	exit 1
fi

tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT

asset_name="$(basename "$asset_url")"
archive="$tmpdir/$asset_name"
checksums_url="https://github.com/${REPO}/releases/download/${tag}/checksums-${ver}.txt"

echo "==> Descargando ${asset_url}"
curl -fsSL "$asset_url" -o "$archive"
curl -fsSL "$checksums_url" -o "$tmpdir/checksums.txt"

expected="$(awk -v f="$asset_name" '$2 == f { print $1; exit }' "$tmpdir/checksums.txt")"
if [ -z "$expected" ]; then
	echo "ERROR: ${asset_name} no aparece en checksums-${ver}.txt." >&2
	exit 1
fi

if command -v sha256sum >/dev/null 2>&1; then
	actual="$(sha256sum "$archive" | awk '{print $1}')"
elif command -v shasum >/dev/null 2>&1; then
	actual="$(shasum -a 256 "$archive" | awk '{print $1}')"
else
	echo "ERROR: necesito sha256sum o shasum para verificar el checksum." >&2
	exit 1
fi

expected="$(printf '%s' "$expected" | tr '[:upper:]' '[:lower:]')"
actual="$(printf '%s' "$actual" | tr '[:upper:]' '[:lower:]')"
if [ "$actual" != "$expected" ]; then
	echo "ERROR: checksum SHA-256 no coincide para ${asset_name}." >&2
	echo "  esperado: ${expected}" >&2
	echo "  obtenido: ${actual}" >&2
	exit 1
fi
echo "==> Checksum verificado"

tar -xzf "$archive" -C "$tmpdir"
mkdir -p "$INSTALL_DIR"
install -m 0755 "$tmpdir/odoo-mcp" "$INSTALL_DIR/odoo-mcp"

echo "==> Instalado: $INSTALL_DIR/odoo-mcp"
"$INSTALL_DIR/odoo-mcp" -version

if ! echo ":$PATH:" | grep -q ":${INSTALL_DIR}:"; then
	echo ""
	echo "Añade ${INSTALL_DIR} al PATH (p. ej. en ~/.bashrc):"
	echo "  export PATH=\"\${PATH}:${INSTALL_DIR}\""
fi