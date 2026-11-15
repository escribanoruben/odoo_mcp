package setup

import (
	"bufio"
	"strings"
	"testing"
)

func TestRenderConfig(t *testing.T) {
	out := RenderConfig(Config{
		URL:      "https://odoo.example.com/",
		Database: "db con espacios",
		Username: "a@b.c",
		Secret:   "key\"123",
	})
	for _, want := range []string{
		`url = "https://odoo.example.com"`,
		`database = "db con espacios"`,
		`username = "a@b.c"`,
		`api_key = "key\"123"`,
		"[odoo]",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("RenderConfig no contiene %q:\n%s", want, out)
		}
	}
}

func TestServerArgsDocker(t *testing.T) {
	args := ServerArgsDocker("/home/u/.config/odoo-mcp", "ghcr.io/x/y:latest")
	want := `run --cap-drop=ALL --security-opt no-new-privileges -i --rm -v /home/u/.config/odoo-mcp:/config:ro ghcr.io/x/y:latest -config /config/config.toml`
	if got := strings.Join(args, " "); got != want {
		t.Errorf("ServerArgsDocker = %q, want %q", got, want)
	}
}

func TestTestCommand(t *testing.T) {
	got := TestCommand("/c", "img:1")
	if !strings.HasPrefix(got, "docker run") || !strings.HasSuffix(got, "-list-projects") {
		t.Errorf("TestCommand inesperado: %q", got)
	}
}

func TestKiroInstallLink(t *testing.T) {
	link, err := KiroInstallLink("/c", "img:1", "odoo")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"https://kiro.dev/launch/mcp/add?",
		"name=odoo",
		"config=%7B%22command%22%3A%22docker%22",
	} {
		if !strings.Contains(link, want) {
			t.Errorf("KiroInstallLink no contiene %q: %s", want, link)
		}
	}
}

func TestMCPServersSnippet(t *testing.T) {
	s, err := MCPServersSnippet("/c", "img:1")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"mcpServers"`, `"odoo"`, `"command": "docker"`, `"/c:/config:ro"`} {
		if !strings.Contains(s, want) {
			t.Errorf("snippet no contiene %q:\n%s", want, s)
		}
	}
}

func TestClientCLIs(t *testing.T) {
	cmds := ClientCLIs("/c", "img:1")
	if len(cmds) != 4 {
		t.Fatalf("esperaba 4 comandos, hay %d", len(cmds))
	}
	if !strings.HasPrefix(cmds[0], "claude mcp add odoo -- docker run") {
		t.Errorf("claude: %q", cmds[0])
	}
	if !strings.HasPrefix(cmds[2], "kiro-cli mcp add") {
		t.Errorf("kiro-cli: %q", cmds[2])
	}
}

func TestAskInt(t *testing.T) {
	in := bufio.NewReader(strings.NewReader("3\n"))
	if got := askInt(in, "elige", 1, 5); got != 3 {
		t.Errorf("askInt = %d, want 3", got)
	}
	in = bufio.NewReader(strings.NewReader("9\n0\n2\n"))
	if got := askInt(in, "elige", 1, 5); got != 2 {
		t.Errorf("askInt con fuera de rango = %d, want 2", got)
	}
}

func TestAskLineDefaults(t *testing.T) {
	in := bufio.NewReader(strings.NewReader("\n"))
	got, err := askLine(in, "campo", "defecto")
	if err != nil {
		t.Fatal(err)
	}
	if got != "defecto" {
		t.Errorf("askLine vacío = %q, want %q", got, "defecto")
	}
	in = bufio.NewReader(strings.NewReader("  valor  \n"))
	if got, err = askLine(in, "campo", "defecto"); err != nil || got != "valor" {
		t.Errorf("askLine = %q, err=%v", got, err)
	}
}

func TestAskLineEOF(t *testing.T) {
	// Sin TTY y con stdin cerrado: no debe colgarse en bucle.
	in := bufio.NewReader(strings.NewReader("\n")) // una respuesta vacía y luego EOF
	if _, err := askLine(in, "obligatorio", ""); err == nil {
		t.Fatal("esperaba error de EOF")
	}
}

func TestWorkspaceBinding(t *testing.T) {
	out, err := WorkspaceBinding([]int{42, 43}, "/c", "img:1")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"mcpServers"`,
		`"ODOO_PROJECT_IDS": "42,43"`,
		`"/c:/config:ro"`,
		`"--cap-drop=ALL"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("WorkspaceBinding no contiene %q:\n%s", want, out)
		}
	}
	if _, err := WorkspaceBinding(nil, "/c", "img"); err == nil {
		t.Error("sin ids debió fallar")
	}
}

func TestChooseProjectIDs(t *testing.T) {
	projects := []map[string]interface{}{
		{"id": 42.0, "name": "Web"},
		{"id": 43.0, "name": "App"},
	}
	ids, err := chooseProjectIDs(bufio.NewReader(strings.NewReader("2\n")), projects)
	if err != nil || len(ids) != 1 || ids[0] != 43 {
		t.Errorf("choose '2' = %v, %v", ids, err)
	}
	ids, err = chooseProjectIDs(bufio.NewReader(strings.NewReader("1,2\n")), projects)
	if err != nil || len(ids) != 2 {
		t.Errorf("choose '1,2' = %v, %v", ids, err)
	}
	// vacío = sin binding
	ids, err = chooseProjectIDs(bufio.NewReader(strings.NewReader("\n")), projects)
	if err != nil || len(ids) != 0 {
		t.Errorf("choose '' = %v, %v", ids, err)
	}
	if _, err = chooseProjectIDs(bufio.NewReader(strings.NewReader("9\n")), projects); err == nil {
		t.Error("opción fuera de rango debió fallar")
	}
}

func TestIndent(t *testing.T) {
	got := indent("a\nb", ">> ")
	if got != ">> a\n>> b" {
		t.Errorf("indent = %q", got)
	}
}
