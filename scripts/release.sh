#!/usr/bin/env bash
# Crea tag semver, push a origin (Forgejo) y github (espejo). El tag en GitHub dispara .github/workflows/release.yml
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

VERSION="${1:-}"
ORIGIN_REMOTE="${ORIGIN_REMOTE:-origin}"
GITHUB_REMOTE="${GITHUB_REMOTE:-github}"

if [[ -z "$VERSION" ]]; then
	echo "Uso: release.sh VERSION   (ej. 0.1.1, sin prefijo v)" >&2
	exit 1
fi

if [[ ! "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9.]+)?$ ]]; then
	echo "VERSION debe ser semver (ej. 0.1.1)" >&2
	exit 1
fi

TAG="v${VERSION}"

if ! git remote get-url "$GITHUB_REMOTE" >/dev/null 2>&1; then
	echo "ERROR: no existe remoto '$GITHUB_REMOTE'. Ejecuta: make setup-github GITHUB_URL=..." >&2
	exit 1
fi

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
	git commit -m "release: v${VERSION}"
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

echo "==> Push espejo GitHub ($GITHUB_REMOTE)"
git push "$GITHUB_REMOTE" main
git push "$GITHUB_REMOTE" "$TAG"

GH_URL="$(git remote get-url "$GITHUB_REMOTE" | sed -E 's|git@github.com:|https://github.com/|; s|\.git$||')"
echo ""
echo "Release en curso en GitHub Actions:"
echo "  ${GH_URL}/actions"
echo "  ${GH_URL}/releases/tag/${TAG}"
