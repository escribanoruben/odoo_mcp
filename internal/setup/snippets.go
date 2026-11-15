package setup

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// MCPServerConfig es el objeto que admiten los ficheros mcpServers de los
// clientes (y el esquema de install links de Kiro).
type MCPServerConfig struct {
	Command     string            `json:"command"`
	Args        []string          `json:"args"`
	Env         map[string]string `json:"env,omitempty"`
	Disabled    bool              `json:"disabled"`
	AutoApprove []string          `json:"autoApprove"`
}

// ServerArgsDocker construye los argumentos para ejecutar el servidor con el
// runtime de contenedores usando el fichero de entorno del asistente
// (hostConfigDir/odoo-mcp.env). El runtime lo lee en el host con los permisos
// del usuario (600): sin montajes ni dependencia del uid del contenedor, y el
// servidor arranca en modo solo-entorno. Incluye hardenizado de runtime: el
// proceso no necesita capabilities de Linux ni privilegios adicionales.
func ServerArgsDocker(hostConfigDir, image string) []string {
	return []string{
		"run",
		"--cap-drop=ALL",
		"--security-opt", "no-new-privileges",
		"-i", "--rm",
		"--env-file", hostConfigDir + "/" + EnvFileName,
		image,
	}
}

// TestCommand devuelve el comando docker/podman para probar la conexión.
func TestCommand(hostConfigDir, image string) string {
	args := ServerArgsDocker(hostConfigDir, image)
	// El primer elemento es "run"; anteponemos el runtime.
	return "docker " + strings.Join(args, " ") + " -list-projects"
}

// MCPServersSnippet devuelve el bloque JSON {"mcpServers":{"odoo":…}} para
// Cursor/Kiro/VS Code.
func MCPServersSnippet(hostConfigDir, image string) (string, error) {
	cfg := MCPServerConfig{
		Command:     "docker",
		Args:        ServerArgsDocker(hostConfigDir, image),
		Disabled:    false,
		AutoApprove: []string{},
	}
	data, err := json.MarshalIndent(map[string]map[string]MCPServerConfig{
		"mcpServers": {"odoo": cfg},
	}, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// OpenCodeSnippet devuelve el JSON para opencode.json.
func OpenCodeSnippet(hostConfigDir, image string) (string, error) {
	cfg := MCPServerConfig{
		Command:     "docker",
		Args:        ServerArgsDocker(hostConfigDir, image),
		Disabled:    false,
		AutoApprove: []string{},
	}
	data, err := json.MarshalIndent(map[string]any{
		"mcp": map[string]any{
			"odoo": map[string]any{
				"type":    "local",
				"command": append([]string{cfg.Command}, cfg.Args...),
				"enabled": true,
			},
		},
	}, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// CodexSnippet devuelve el bloque TOML para ~/.codex/config.toml.
func CodexSnippet(hostConfigDir, image string) string {
	args := ServerArgsDocker(hostConfigDir, image)
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = fmt.Sprintf("%q", a)
	}
	return fmt.Sprintf("[mcp_servers.odoo]\ncommand = %q\nargs = [%s]\n", "docker", strings.Join(quoted, ", "))
}

// KiroInstallLink genera el enlace one-click oficial de Kiro:
// https://kiro.dev/launch/mcp/add?name=<name>&config=<json-url-encoded>
func KiroInstallLink(hostConfigDir, image, name string) (string, error) {
	srv := MCPServerConfig{
		Command:     "docker",
		Args:        ServerArgsDocker(hostConfigDir, image),
		Disabled:    false,
		AutoApprove: []string{},
	}
	data, err := json.Marshal(srv)
	if err != nil {
		return "", err
	}
	q := url.Values{}
	q.Set("name", name)
	q.Set("config", string(data))
	return "https://kiro.dev/launch/mcp/add?" + q.Encode(), nil
}

// KiroCLICommand genera el comando kiro-cli mcp add equivalente.
func KiroCLICommand(hostConfigDir, image string) string {
	args := ServerArgsDocker(hostConfigDir, image)
	joined := make([]string, len(args))
	for i, a := range args {
		joined[i] = strings.ReplaceAll(a, ",", "\\,")
	}
	return fmt.Sprintf("kiro-cli mcp add --name odoo --scope global --command docker --args %s",
		strings.Join(joined, ","))
}

// ClientCLIs son los registros vía CLI de cada cliente, en orden de preferencia.
func ClientCLIs(hostConfigDir, image string) []string {
	args := ServerArgsDocker(hostConfigDir, image)
	serverCmd := "docker " + strings.Join(args, " ")
	return []string{
		"claude mcp add odoo -- " + serverCmd,
		"codex mcp add odoo -- " + serverCmd,
		KiroCLICommand(hostConfigDir, image),
		"opencode mcp add odoo --command docker --args " + strings.Join(
			quoteArgs(ServerArgsDocker(hostConfigDir, image)), ","),
	}
}

func quoteArgs(args []string) []string {
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = `"` + strings.ReplaceAll(a, `"`, `\"`) + `"`
	}
	return quoted
}
