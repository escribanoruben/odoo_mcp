#!/usr/bin/env bash
# Instalación en un comando de odoo-mcp (vía Docker):
#
#   curl -fsSL https://raw.githubusercontent.com/OWNER/odoo_mcp/main/scripts/setup.sh | sh
#
# Pasos: verifica docker/podman → baja la imagen → asistente interactivo
# (odoo-mcp -setup, con autodetección de base de datos y validación del login)
# → ofrece registrar el servidor en los clientes detectados (sus CLIs propias).
set -euo pipefail

# Si se ejecuta con `curl | sh`, stdin no es un TTY y el wizard no puede leer
# respuestas: guardamos el script y lo re-ejecutamos leyendo del terminal.
if [ ! -t 0 ]; then
	tmp="$(mktemp)"
	cat >"$tmp"
	if [ -e /dev/tty ]; then
		exec bash "$tmp" </dev/tty
	else
		echo "Este asistente necesita terminal interactivo. Ejecuta:" >&2
		echo "  sh -c \"\$(curl -fsSL URL-del-script)\"" >&2
		echo "o descarga setup.sh y ejecútalo directamente." >&2
		rm -f "$tmp"
		exit 1
	fi
fi

IMAGE="${ODOO_MCP_IMAGE:-ghcr.io/escribanoruben/odoo_mcp:latest}"
CONFIG_DIR="${ODOO_MCP_CONFIG_DIR:-${XDG_CONFIG_HOME:-$HOME/.config}/odoo-mcp}"

echo "== Instalación de odoo-mcp =="

# --- 1. Runtime de contenedores -------------------------------------------------
RUNTIME=""
for rt in docker podman; do
	if command -v "$rt" >/dev/null 2>&1; then RUNTIME="$rt"; break; fi
done
if [ -z "$RUNTIME" ]; then
	echo "ERROR: no encuentro 'docker' ni 'podman' en el PATH." >&2
	exit 1
fi
if ! "$RUNTIME" info >/dev/null 2>&1; then
	echo "ERROR: '$RUNTIME' está instalado pero no responde (¿daemon/arrancado?)." >&2
	exit 1
fi
echo "-- runtime: $RUNTIME"

# --- 1b. Usuario del contenedor para el asistente ---------------------------------
# El asistente escribe en CONFIG_DIR desde dentro del contenedor: necesita
# correr con el uid dueño del directorio. En runtimes rootless (podman, o
# docker rootless) el usuario del host mapea al uid 0 del contenedor.
is_rootless() {
	case "$RUNTIME" in
	podman) [ "$(podman info --format '{{.Host.Security.Rootless}}' 2>/dev/null)" = "true" ] ;;
	docker) docker info --format '{{.SecurityOptions}}' 2>/dev/null | grep -qi rootless ;;
	esac
}
RUN_USER=""
if is_rootless; then
	RUN_USER="--user 0:0"
else
	RUN_USER="--user $(id -u):$(id -g)"
fi

# --- 2. Imagen ------------------------------------------------------------------
echo "-- descargando imagen $IMAGE…"
$RUNTIME pull "$IMAGE" >/dev/null 2>&1 || { echo "ERROR: no pude descargar la imagen. ¿Existe la release? ¿Está el repo público?" >&2; exit 1; }

# --- 3. Asistente (escribe config.toml y odoo-mcp.env en CONFIG_DIR) --------------
# --security-opt label=disable: en Linux con SELinux activo (p. ej. Fedora con
# Podman) el contenedor confinado no puede escribir en el dir del usuario.
# Solo para esta ejecución interactiva de confianza; el servidor registrado no
# monta nada (usa --env-file) y mantiene todo el hardenizado.
mkdir -p "$CONFIG_DIR"
chmod 700 "$CONFIG_DIR" 2>/dev/null || true
$RUNTIME run -it --rm \
	$RUN_USER \
	--security-opt label=disable \
	-v "$CONFIG_DIR:/config" \
	-e ODOO_MCP_HOST_CONFIG="$CONFIG_DIR" \
	-e ODOO_MCP_IMAGE="$IMAGE" \
	"$IMAGE" -setup -config /config/config.toml

# El asistente ya imprimió el comando de prueba, el enlace Kiro y los snippets.
echo ""
echo "== Registrar en clientes =="

# --- 4. Registro en los CLIs de los clientes que haya instalados ----------------
SERVER_CMD="$RUNTIME run --cap-drop=ALL --security-opt no-new-privileges -i --rm --env-file $CONFIG_DIR/odoo-mcp.env $IMAGE"

ask() { # $1 pregunta; lee respuesta sí/no
	local r
	printf '%s ' "$1"
	read -r r
	case "$r" in [sSyY]*) return 0 ;; *) return 1 ;; esac
}

if command -v kiro-cli >/dev/null 2>&1; then
	if ask "Kiro CLI detectado. ¿Registrar? [s/n]"; then
		args=""
		for a in run --cap-drop=ALL --security-opt no-new-privileges -i --rm --env-file "$CONFIG_DIR/odoo-mcp.env" "$IMAGE"; do
			args="$args${args:+,}${a//,/\\,}"
		done
		kiro-cli mcp add --name odoo --scope global --command "$RUNTIME" --args "$args" \
			&& echo "   ✔ kiro-cli: registrado"
	fi
fi

if command -v claude >/dev/null 2>&1 && ask "Claude Code detectado. ¿Registrar? [s/n]"; then
	claude mcp remove odoo >/dev/null 2>&1 || true
	claude mcp add odoo -- $SERVER_CMD && echo "   ✔ claude: registrado"
fi

if command -v codex >/dev/null 2>&1 && ask "Codex detectado. ¿Registrar? [s/n]"; then
	codex mcp remove odoo >/dev/null 2>&1 || true
	codex mcp add odoo -- $SERVER_CMD && echo "   ✔ codex: registrado"
fi

if command -v opencode >/dev/null 2>&1 && ask "OpenCode detectado. ¿Registrar? [s/n]"; then
	args=""
	for a in run --cap-drop=ALL --security-opt no-new-privileges -i --rm --env-file "$CONFIG_DIR/odoo-mcp.env" "$IMAGE"; do
		args="$args${args:+,}${a//,/\\,}"
	done
	opencode mcp add odoo --command "$RUNTIME" --args "$args" && echo "   ✔ opencode: registrado"
fi

# Cursor no tiene CLI de registro: ofrecemos su deep link oficial.
if command -v cursor >/dev/null 2>&1 || [ -d "$HOME/.cursor" ]; then
	if ask "Cursor detectado. ¿Abrir su enlace de instalación? [s/n]"; then
		cfg=$(printf '{"name":"odoo","command":"%s","args":["run","--cap-drop=ALL","--security-opt","no-new-privileges","-i","--rm","--env-file","%s","%s"]}' "$RUNTIME" "$CONFIG_DIR/odoo-mcp.env" "$IMAGE" | base64 2>/dev/null | tr -d '\n')
		echo "Abre este enlace (o cópialo en el navegador):"
		echo "  cursor://anysphere.cursor-deeplink/mcp/install?name=odoo&config=$cfg"
	fi
fi

echo ""
echo "Listo. Recuerda reiniciar/recargar el cliente para ver el servidor 'odoo'."
