#!/usr/bin/env bash
set -euo pipefail

URL="${1:-}"
if [[ -z "$URL" ]]; then
	echo "Uso: setup-github-remote.sh https://github.com/USER/odoo_mcp.git" >&2
	exit 1
fi

if git remote get-url github >/dev/null 2>&1; then
	current="$(git remote get-url github)"
	if [[ "$current" != "$URL" ]]; then
		echo "Actualizando remoto github: $current -> $URL"
		git remote set-url github "$URL"
	fi
else
	git remote add github "$URL"
	echo "Remoto github añadido: $URL"
fi

echo "Forgejo sigue siendo origin (principal). GitHub es el espejo para releases."
echo "Sincroniza con: make mirror-github"
