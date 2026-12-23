package odoo

import (
	"strings"
	"testing"
)

func TestNormalizeDescription_HTMLPassthrough(t *testing.T) {
	in := "<p>Hola <strong>mundo</strong></p>"
	out, err := NormalizeDescription(in, "html")
	if err != nil || out != in {
		t.Fatalf("got %q err %v", out, err)
	}
}

func TestNormalizeDescription_Plain(t *testing.T) {
	out, err := NormalizeDescription("Línea 1\nLínea 2\n\nPárrafo 2", "plain")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Línea 1<br/>Línea 2") || !strings.Contains(out, "Párrafo 2") {
		t.Fatalf("unexpected: %s", out)
	}
	if strings.Contains(out, "&lt;") {
		t.Fatalf("should not double-escape: %s", out)
	}
}

func TestNormalizeDescription_Markdown(t *testing.T) {
	out, err := NormalizeDescription("## Título\n\n- uno\n- dos", "markdown")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Título", "<ul>", "<li>uno</li>"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %s", want, out)
		}
	}
}

func TestNormalizeDescription_Invalid(t *testing.T) {
	_, err := NormalizeDescription("x", "wiki")
	if err == nil {
		t.Fatal("expected error")
	}
}
