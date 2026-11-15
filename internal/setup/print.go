package setup

import (
	"fmt"
	"io"
	"strings"
)

// printNextSteps muestra, tras escribir la config, cómo probar y cómo registrar
// el servidor en los clientes. hostConfigDir es la ruta en el host (no la del
// contenedor), necesaria para que las rutas de los snippets sean correctas.
func printNextSteps(w io.Writer, hostConfigDir, image string) {
	fmt.Fprintf(w, "== Siguientes pasos ==\n\n")

	fmt.Fprintf(w, "1) Prueba la conexión:\n\n   %s\n\n", TestCommand(hostConfigDir, image))

	if link, err := KiroInstallLink(hostConfigDir, image, "odoo"); err == nil {
		fmt.Fprintf(w, "2) Kiro (IDE y CLI comparten config): abre este enlace y confirma:\n\n   %s\n\n", link)
		fmt.Fprintf(w, "   Equivalente en terminal:\n\n   %s\n\n", KiroCLICommand(hostConfigDir, image))
	}

	fmt.Fprintf(w, "3) Otros clientes (uno por línea):\n\n")
	for _, cmd := range ClientCLIs(hostConfigDir, image) {
		fmt.Fprintf(w, "   $ %s\n", cmd)
	}
	fmt.Fprintln(w)

	if json, err := MCPServersSnippet(hostConfigDir, image); err == nil {
		fmt.Fprintf(w, "   O el bloque JSON mcpServers (Cursor/Kiro/VS Code):\n\n%s\n\n", indent(json, "   "))
	}
	if json, err := OpenCodeSnippet(hostConfigDir, image); err == nil {
		fmt.Fprintf(w, "   OpenCode (opencode.json):\n\n%s\n\n", indent(json, "   "))
	}
	if toml := CodexSnippet(hostConfigDir, image); toml != "" {
		fmt.Fprintf(w, "   Codex (~/.codex/config.toml):\n\n%s\n", indent(toml, "   "))
	}
}

func indent(s, prefix string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i := range lines {
		lines[i] = prefix + lines[i]
	}
	return strings.Join(lines, "\n")
}
