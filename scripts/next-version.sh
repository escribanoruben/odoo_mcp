#!/usr/bin/env bash
# Próxima versión semver.
# - Sin BUMP: la calcula svu (https://svu.js.org) desde Conventional Commits
#   (fix/perf/revert → patch, feat → minor, ! o BREAKING CHANGE → major).
#   Si no hay commits que disparen release, falla: usa BUMP= o VERSION=.
# - Con BUMP=patch|minor|major: fuerza el bump sobre el último tag.
#   (svu no soporta forzar minor/major: el intento debe ir en los commits.)
set -euo pipefail

case "${BUMP:-}" in
	""|patch|minor|major) ;;
	*) echo "BUMP debe ser patch|minor|major" >&2; exit 1 ;;
esac

cur="$(go tool svu current | sed 's/^v//')"

if [[ -n "${BUMP:-}" ]]; then
	awk -v b="$BUMP" -v v="$cur" 'BEGIN {
		split(v, a, ".")
		if (b == "major") printf "%d.0.0\n", a[1]+1
		else if (b == "minor") printf "%d.%d.0\n", a[1], a[2]+1
		else printf "%d.%d.%d\n", a[1], a[2], a[3]+1
	}'
	exit 0
fi

next="$(go tool svu next)"
if [[ "$next" == "v$cur" ]]; then
	echo "Sin cambios que publiquen versión. Usa BUMP=patch|minor|major o VERSION=x.y.z" >&2
	exit 1
fi
echo "$next" | sed 's/^v//'
