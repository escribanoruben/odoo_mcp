#!/usr/bin/env bash
# Crea tag semver y push a origin (Forgejo). GitHub recibe el tag vía el push
# mirror de Forgejo, y el tag en GitHub dispara .github/workflows/release.yml.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

VERSION="${1:-}"
ORIGIN_REMOTE="${ORIGIN_REMOTE:-origin}"

if [[ -z "$VERSION" ]]; then
	echo "Uso: release.sh VERSION   (ej. 0.1.1, sin prefijo v)" >&2
	exit 1
fi

if [[ ! "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9.]+)?$ ]]; then
	echo "VERSION debe ser semver (ej. 0.1.1)" >&2
	exit 1
fi

if ! git diff --quiet || ! git diff --cached --quiet; then
	echo "ERROR: hay cambios sin commitear o staged; haz commit o stash antes de publicar" >&2
	exit 1
fi

TAG="v${VERSION}"

if git rev-parse "$TAG" >/dev/null 2>&1; then
	echo "ERROR: el tag $TAG ya existe" >&2
	exit 1
fi

echo "==> Tests"
go test ./...

MAIN_GO="main.go"
if grep -q 'serverVersion = ' "$MAIN_GO"; then
	sed -i "s/serverVersion = \"[^\"]*\"/serverVersion = \"${VERSION}\"/" "$MAIN_GO"
fi

if ! git diff --quiet "$MAIN_GO"; then
	git add "$MAIN_GO"
	git commit -m "release: v${VERSION}" -- "$MAIN_GO"
fi

echo "==> Tag $TAG"
git tag -a "$TAG" -m "Release ${TAG}"

echo "==> Push Forgejo ($ORIGIN_REMOTE)"
branch="$(git branch --show-current)"
if [[ "$branch" == "main" ]]; then
	git push "$ORIGIN_REMOTE" main
else
	git push "$ORIGIN_REMOTE" HEAD:main
fi
git push "$ORIGIN_REMOTE" "$TAG"

echo "==> Sincronizando espejo GitHub (push mirror de Forgejo)"
# El mirror sincroniza automáticamente al pushear commits; un push de solo
# tag puede no dispararlo: pide una sync manual vía API con las credenciales
# guardadas para el host de origin (~/.git-credentials o helper configurado).
origin_url="$(git remote get-url "$ORIGIN_REMOTE")"
host=""
repo_path=""
if [[ "$origin_url" =~ ssh://git@([^/]+)/([^?]+)$ ]]; then
	host="${BASH_REMATCH[1]}"
	repo_path="${BASH_REMATCH[2]}"
elif [[ "$origin_url" =~ git@([^:]+):([^?]+)$ ]]; then
	host="${BASH_REMATCH[1]}"
	repo_path="${BASH_REMATCH[2]}"
elif [[ "$origin_url" =~ https://([^/]+)/([^?]+)$ ]]; then
	host="${BASH_REMATCH[1]}"
	repo_path="${BASH_REMATCH[2]}"
fi
repo_path="${repo_path%.git}"

if [[ -n "$host" && -n "$repo_path" ]]; then
	creds="$(env GIT_TERMINAL_PROMPT=0 GIT_ASKPASS=/bin/true \
		git credential fill <<EOF 2>/dev/null || true
protocol=https
host=$host

EOF
)"
	token="$(sed -n 's/^password=//p' <<<"$creds")"
	if [[ -n "$token" ]]; then
		curl -sf -X POST \
			-H "Authorization: token $token" \
			-H "Content-Type: application/json" \
			"https://$host/api/v1/repos/$repo_path/push_mirrors-sync" >/dev/null \
			|| echo "AVISO: la sync manual del mirror falló; GitHub lo recibirá con el próximo push."
	else
		echo "AVISO: no hay token guardado para $host; GitHub se sincronizará con el próximo push de commits."
	fi
else
	echo "AVISO: no se pudo deducir el host de origin ($origin_url); GitHub se sincronizará con el próximo push."
fi

GH_URL="https://github.com/escribanoruben/odoo_mcp"
echo ""
echo "Release en curso en GitHub Actions:"
echo "  ${GH_URL}/actions"
echo "  ${GH_URL}/releases/tag/${TAG}"
