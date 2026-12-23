package tools

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"odoo_mcp/internal/odoo"
)

// errInputRequired indica que falta la confirmación del usuario y que el caller
// debe devolver un resultado con InputRequests (SEP-2322, multi round-trip).
var errInputRequired = errors.New("confirmación requerida")

// requireConfirmation aplica la política de escritura del servidor: toda
// operación de escritura exige confirmación del usuario y, si el cliente no
// soporta elicitation, se aborta con error (fallback seguro), salvo que
// opts.AllowUnconfirmed esté activo (server.confirm_writes = "optional").
//
// Devuelve nil si el usuario ya confirmó (respuestas presentes en la re-llamada)
// o si la política relajada permite ejecutar sin confirmación, errInputRequired
// si hay que pedir confirmación (el caller debe devolver confirmInputResult),
// u otro error para abortar la operación.
//
// Nota: no es una barrera de seguridad; la protección real son los permisos del
// usuario de Odoo. Un cliente malicioso puede responder la elicitation
// programáticamente.
func requireConfirmation(req *mcp.CallToolRequest, summary string, opts Options) error {
	if v, ok := req.Params.InputResponses["confirm"]; ok {
		res, ok := v.(*mcp.ElicitResult)
		if !ok {
			return fmt.Errorf("operación de escritura abortada: respuesta de confirmación con formato inválido")
		}
		return decisionFromResult(res)
	}
	if clientSupportsElicitation(req.Session) {
		return errInputRequired
	}
	if opts.AllowUnconfirmed {
		// Política relajada: el cliente no soporta elicitation, se ejecuta sin
		// confirmar. La confirmación sigue pidiéndose a clientes que sí la
		// soportan.
		return nil
	}
	return fmt.Errorf("operación de escritura abortada: el cliente no soporta elicitation, que este servidor exige para confirmar operaciones de escritura")
}

// confirmInputResult genera el resultado "input_required" que pide al cliente
// la confirmación de la operación descrita en summary.
//
// El middleware del SDK se encarga del round-trip según la versión de protocolo:
// en >= 2026-07-28 devuelve el resultado al cliente (que re-invoca la herramienta
// con InputResponses); en versiones anteriores el servidor envía la elicitation
// y re-invoca el handler de forma transparente.
func confirmInputResult(summary string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		InputRequests: mcp.InputRequestMap{
			"confirm": &mcp.ElicitParams{
				Message: summary,
				RequestedSchema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"confirm": map[string]any{
							"type":        "boolean",
							"title":       "Confirmar operación",
							"description": "Marca true para ejecutar la operación de escritura en Odoo",
						},
					},
					"required": []string{"confirm"},
				},
			},
		},
		RequestState: "confirm-write",
	}
}

// clientSupportsElicitation informa si el cliente declaró capability de elicitation.
func clientSupportsElicitation(ss *mcp.ServerSession) bool {
	if ss == nil {
		return false
	}
	ip := ss.InitializeParams()
	return ip != nil && ip.Capabilities != nil && ip.Capabilities.Elicitation != nil
}

// decisionFromResult interpreta la respuesta de elicitation de forma pura (testeable).
func decisionFromResult(res *mcp.ElicitResult) error {
	if res == nil {
		return fmt.Errorf("operación de escritura cancelada: respuesta de confirmación vacía")
	}
	if res.Action != "accept" {
		return fmt.Errorf("operación de escritura cancelada por el usuario (acción: %q)", res.Action)
	}
	confirm, ok := res.Content["confirm"].(bool)
	if !ok || !confirm {
		return fmt.Errorf("operación de escritura cancelada: se requiere confirm: true")
	}
	return nil
}

// guardWrite centraliza la lógica de confirmación en los handlers de escritura:
// devuelve el resultado a devolver (pedir confirmación o error) y true si la
// escritura NO debe ejecutarse.
func guardWrite(_ context.Context, req *mcp.CallToolRequest, summary string, opts Options) (*mcp.CallToolResult, bool) {
	err := requireConfirmation(req, summary, opts)
	switch {
	case err == nil:
		return nil, false // confirmado: ejecutar
	case errors.Is(err, errInputRequired):
		return confirmInputResult(summary), true // pedir confirmación
	default:
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
			IsError: true,
		}, true // abortar
	}
}

// createTaskSummary describe la operación de creación para la confirmación.
func createTaskSummary(in createTaskInput) string {
	var b strings.Builder
	fmt.Fprintf(&b, "¿Crear esta tarea en Odoo?\n")
	fmt.Fprintf(&b, "- name: %q\n", in.Name)
	fmt.Fprintf(&b, "- project_id: %d\n", int(in.ProjectID))
	if in.Description != "" {
		writeDescriptionSummary(&b, in.Description, in.DescriptionFormat)
	}
	if in.StageID > 0 {
		fmt.Fprintf(&b, "- stage_id: %d\n", int(in.StageID))
	}
	if in.Priority != "" {
		fmt.Fprintf(&b, "- priority: %s\n", in.Priority)
	}
	if in.DateDeadline != "" {
		fmt.Fprintf(&b, "- date_deadline: %s\n", in.DateDeadline)
	}
	if len(in.UserIDs) > 0 {
		fmt.Fprintf(&b, "- user_ids: %v\n", in.UserIDs)
	} else {
		fmt.Fprintf(&b, "- user_ids: (sin asignados)\n")
	}
	if len(in.TagIDs) > 0 {
		fmt.Fprintf(&b, "- tag_ids: %v\n", in.TagIDs)
	}
	if in.SetColor {
		fmt.Fprintf(&b, "- color: %d\n", in.Color)
	}
	return b.String()
}

// updateTaskSummary describe la operación de actualización para la confirmación.
func updateTaskSummary(in updateTaskInput) string {
	var b strings.Builder
	fmt.Fprintf(&b, "¿Modificar la tarea %d en Odoo? Campos afectados:\n", int(in.TaskID))
	if in.Name != "" {
		fmt.Fprintf(&b, "- name: %q\n", in.Name)
	}
	if in.Description != "" || in.SetDescription {
		if in.Description == "" {
			fmt.Fprintf(&b, "- description: (borrar descripción)\n")
		} else {
			writeDescriptionSummary(&b, in.Description, in.DescriptionFormat)
		}
	}
	if in.StageID > 0 {
		fmt.Fprintf(&b, "- stage_id: %d\n", int(in.StageID))
	}
	if in.Priority != "" {
		fmt.Fprintf(&b, "- priority: %s\n", in.Priority)
	}
	if in.DateDeadline != "" || in.SetDateDeadline {
		if in.DateDeadline == "" {
			fmt.Fprintf(&b, "- date_deadline: (borrar fecha límite)\n")
		} else {
			fmt.Fprintf(&b, "- date_deadline: %s\n", in.DateDeadline)
		}
	}
	if in.SetUserIDs {
		if len(in.UserIDs) == 0 {
			fmt.Fprintf(&b, "- user_ids: (quitar todos los asignados)\n")
		} else {
			fmt.Fprintf(&b, "- user_ids: %v\n", in.UserIDs)
		}
	}
	if in.SetTagIDs {
		if len(in.TagIDs) == 0 {
			fmt.Fprintf(&b, "- tag_ids: (quitar todas las etiquetas)\n")
		} else {
			fmt.Fprintf(&b, "- tag_ids: %v\n", in.TagIDs)
		}
	}
	if in.SetColor {
		fmt.Fprintf(&b, "- color: %d\n", in.Color)
	}
	if in.SetActive {
		if in.Active {
			fmt.Fprintf(&b, "- active: true (desarchivar)\n")
		} else {
			fmt.Fprintf(&b, "- active: false (ARCHIVAR la tarea)\n")
		}
	}
	return b.String()
}

func writeDescriptionSummary(b *strings.Builder, raw, format string) {
	fmt.Fprintf(b, "- description (%s): %q\n", descriptionFormatLabel(format), truncate(raw))
	if format != "" && !strings.EqualFold(format, "html") {
		if html, err := odoo.NormalizeDescription(raw, format); err == nil && html != raw {
			fmt.Fprintf(b, "  → HTML enviado a Odoo: %q\n", truncate(html))
		}
	}
}

func descriptionFormatLabel(format string) string {
	if strings.TrimSpace(format) == "" {
		return "html"
	}
	return strings.ToLower(strings.TrimSpace(format))
}

// truncate limita valores largos (descripciones) en el resumen de confirmación.
func truncate(s string) string {
	const max = 200
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max]) + "…"
}
