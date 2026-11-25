package odoo

import (
	"bytes"
	"fmt"
	"html"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
)

var md = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	goldmark.WithRendererOptions(gmhtml.WithHardWraps()),
)

// DescriptionFormat indica cómo interpretar description antes de escribir en Odoo (campo Html).
type DescriptionFormat string

const (
	DescriptionHTML     DescriptionFormat = "html"
	DescriptionMarkdown   DescriptionFormat = "markdown"
	DescriptionPlain      DescriptionFormat = "plain"
)

// NormalizeDescription convierte el texto al HTML que espera Odoo.
func NormalizeDescription(text, format string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", nil
	}
	switch DescriptionFormat(strings.ToLower(strings.TrimSpace(format))) {
	case "", DescriptionHTML:
		return text, nil
	case DescriptionMarkdown:
		var buf bytes.Buffer
		if err := md.Convert([]byte(text), &buf); err != nil {
			return "", fmt.Errorf("description markdown: %w", err)
		}
		out := strings.TrimSpace(buf.String())
		if out == "" {
			return "<p></p>", nil
		}
		return out, nil
	case DescriptionPlain:
		return plainTextToHTML(text), nil
	default:
		return "", fmt.Errorf("description_format no válido: %q (usa html, markdown o plain)", format)
	}
}

func plainTextToHTML(text string) string {
	paras := strings.Split(text, "\n\n")
	var b strings.Builder
	for _, p := range paras {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		lines := strings.Split(p, "\n")
		for i, line := range lines {
			if i > 0 {
				b.WriteString("<br/>")
			}
			b.WriteString(html.EscapeString(line))
		}
		b.WriteString("</p><p>")
	}
	s := strings.TrimSuffix(b.String(), "</p><p>")
	if s == "" {
		return "<p></p>"
	}
	return "<p>" + s + "</p>"
}