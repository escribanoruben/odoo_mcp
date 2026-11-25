# Instalar odoo-mcp en Kiro (Docker)

Guía paso a paso para otra máquina: **Kiro** lanza el servidor MCP dentro de **Docker** y se conecta a tu instancia Odoo por JSON-RPC.

Requisitos previos: [INSTALL-DOCKER.md](INSTALL-DOCKER.md). Limitar proyectos por workspace: [WORKSPACE-SCOPING.md](WORKSPACE-SCOPING.md).

## Requisitos en esa máquina

| Requisito | Comprobación |
|-----------|----------------|
| Docker (o Podman con alias `docker`) | `docker info` |
| Red hasta Odoo | Abrir la misma `ODOO_URL` en el navegador desde **ese** equipo |
| API key Odoo | Preferencias → Seguridad de la cuenta → Claves API |

Si la imagen en GHCR es **privada**, inicia sesión:

```bash
echo "TU_GITHUB_PAT" | docker login ghcr.io -u TU_USUARIO_GITHUB --password-stdin
```

El PAT necesita al menos el scope `read:packages`.

## 1. Fichero de credenciales

Copia la plantilla del repo: [`config/odoo-mcp.env.example`](../config/odoo-mcp.env.example).

```bash
cp config/odoo-mcp.env.example ~/odoo-mcp.env
chmod 600 ~/odoo-mcp.env
```

Edita `~/odoo-mcp.env`:

```env
ODOO_URL=https://tu-odoo.ejemplo.com
ODOO_DATABASE=nombre_base
ODOO_USERNAME=tu@email.com
ODOO_API_KEY=tu_api_key
```

| Escenario | `ODOO_URL` |
|-----------|------------|
| Odoo SaaS o servidor remoto | URL HTTPS, **sin** barra final |
| Odoo en el mismo PC (puerto 8069) | `http://host.docker.internal:8069` y en Kiro añade `--add-host=host.docker.internal:host-gateway` (ver §4) |
| Homelab / VPN (p. ej. Tailscale) | MagicDNS o host que resuelva **desde ese PC** |

Opcional:

```env
# ODOO_MCP_CONFIRM_WRITES=required
```

**No commitees** este fichero ni lo incluyas en repos git.

## 2. Probar la conexión (sin Kiro)

```bash
docker pull ghcr.io/escribanoruben/odoo_mcp:latest

docker run -i --rm \
  --cap-drop=ALL --security-opt no-new-privileges \
  --env-file "$HOME/odoo-mcp.env" \
  ghcr.io/escribanoruben/odoo_mcp:latest -list-projects
```

Debe imprimir JSON con proyectos. Si falla aquí, corrige URL, base, usuario o API key antes de configurar Kiro.

**Versión fija** (reproducible):

```text
ghcr.io/escribanoruben/odoo_mcp:0.3.0
```

Sustituye `0.3.0` por el [tag de release](https://github.com/escribanoruben/odoo_mcp/releases) que uses.

## 3. Ubicación de la configuración en Kiro

Fichero: **`~/.kiro/settings/mcp.json`**

El esquema es el mismo que en Cursor (`mcpServers` + `command` / `args`). Kiro arranca `docker run -i …` y habla con el proceso por **stdio**.

## 4. Ejemplo: todos los proyectos del usuario

Sustituye `/home/TU_USUARIO/odoo-mcp.env` por la ruta **absoluta** en tu sistema.

En **Windows** (Docker Desktop), algo como: `C:\\Users\\TU_USUARIO\\odoo-mcp.env` (comprueba cómo escapa Kiro las barras en JSON).

```json
{
  "mcpServers": {
    "odoo": {
      "command": "docker",
      "args": [
        "run",
        "-i",
        "--rm",
        "--cap-drop=ALL",
        "--security-opt",
        "no-new-privileges",
        "--env-file",
        "/home/TU_USUARIO/odoo-mcp.env",
        "ghcr.io/escribanoruben/odoo_mcp:latest"
      ]
    }
  }
}
```

## 5. Ejemplo: un proyecto por workspace (recomendado)

Con varios repos conviene acotar con `ODOO_PROJECT_IDS`. En Docker, pásalo con `-e` en `args` (más fiable que el bloque `env` del JSON):

```json
{
  "mcpServers": {
    "odoo": {
      "command": "docker",
      "args": [
        "run",
        "-i",
        "--rm",
        "--cap-drop=ALL",
        "--security-opt",
        "no-new-privileges",
        "--env-file",
        "/home/TU_USUARIO/odoo-mcp.env",
        "-e",
        "ODOO_PROJECT_IDS=42",
        "ghcr.io/escribanoruben/odoo_mcp:latest"
      ]
    }
  }
}
```

Varios proyectos: `"ODOO_PROJECT_IDS=42,57"`.

Obtener IDs: `docker run -i --rm --env-file ~/odoo-mcp.env ghcr.io/escribanoruben/odoo_mcp:latest -list-projects`.

## 6. Odoo en localhost (Linux)

Añade el host extra **antes** de `--env-file`:

```json
"--add-host",
"host.docker.internal:host-gateway",
```

y en `~/odoo-mcp.env`:

```env
ODOO_URL=http://host.docker.internal:8069
```

**Podman:** sustituye `docker` por `podman` y, si aplica, `http://host.containers.internal:8069` (ver [INSTALL-DOCKER.md](INSTALL-DOCKER.md)).

## 7. Activar en Kiro

1. Guarda `~/.kiro/settings/mcp.json`.
2. Reinicia Kiro o recarga la lista de servidores MCP.
3. Verifica herramientas: `list_projects`, `list_tasks`, `get_task`, `create_task`, etc.
4. Prueba en el chat: *lista las tareas del proyecto 42*.

## 8. Actualizar la imagen

```bash
docker pull ghcr.io/escribanoruben/odoo_mcp:latest
```

Reinicia Kiro para que los nuevos chats usen la imagen actualizada.

## Solución de problemas

| Síntoma | Qué revisar |
|---------|-------------|
| Cannot connect to the Docker daemon | Docker en marcha; usuario en grupo `docker` (Linux) |
| Timeout / connection refused hacia Odoo | `ODOO_URL` desde el **host**, no desde el contenedor; firewall; Tailscale/VPN |
| Error de autenticación Odoo | `ODOO_DATABASE`, `ODOO_USERNAME`, `ODOO_API_KEY` |
| `denied` al hacer `docker pull` | `docker login ghcr.io` o visibilidad **pública** del paquete |
| Scope / proyecto incorrecto | `-e ODOO_PROJECT_IDS=…` en `args` |
| Escrituras sin confirmar en el cliente | `ODOO_MCP_CONFIRM_WRITES` y soporte de elicitation del cliente |

## Referencias

- Imagen y variables: [INSTALL-DOCKER.md](INSTALL-DOCKER.md)
- Otros clientes MCP: [CLIENTES.md](CLIENTES.md)
- Plantilla Docker para Cursor (mismo `args`): [`.cursor/mcp.json.docker.example`](../.cursor/mcp.json.docker.example)