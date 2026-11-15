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
// runtime de contenedores usando la config del host en hostConfigDir. Incluye
// hardenizado de runtime: el proceso no necesita capabilities de Linux ni
// privilegios adicionales.
func ServerArgsDocker(hostConfigDir, image string) []string {
	return []string{
		"run",
		"--cap-drop=ALL",
		"--security-opt", "no-new-privileges",
		"-i", "--rm",
		"-v", hostConfigDir + ":/config:ro",
		image,
		"-config", "/config/config.toml",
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

// WorkspaceBinding devuelve el bloque JSON completo para el mcp.json del
// workspace: ejecuta el servidor Docker con la config global montada en
// solo lectura y enlaza los proyectos indicados vía ODOO_PROJECT_IDS.
// Sobrevive al merge global+workspace de los clientes y es commiteable.
func WorkspaceBinding(projectIDs []int, hostConfigDir, image string) (string, error) {
	if len(projectIDs) == 0 {
		return "", fmt.Errorf("hace falta al menos un id de proyecto")
	}
	s := MCPServerConfig{
		Command:  "docker",
		Args:     ServerArgsDocker(hostConfigDir, image),
		Env:      map[string]string{"ODOO_PROJECT_IDS": joinIDs(projectIDs)},
		Disabled: false,
	}
	data, err := json.MarshalIndent(map[string]map[string]MCPServerConfig{
		"mcpServers": {"odoo": s},
	}, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data) + "\n", nil
}

func joinIDs(ids []int) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = fmt.Sprintf("%d", id)
	}
	return strings.Join(parts, ",")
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
