package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type listTaskTagsInput struct {
	Search string  `json:"search,omitempty" jsonschema:"Filtrar por nombre (ilike)"`
	Limit  float64 `json:"limit,omitempty" jsonschema:"Máximo de etiquetas (por defecto 50, tope 200)"`
}

func registerTagTools(server *mcp.Server, client OdooClient, opts Options) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_task_tags",
		Description: "Lista etiquetas de tarea existentes en Odoo (project.tags): id, name, color. Solo lectura; no crea etiquetas. Usar search para resolver nombres antes de tag_ids en list_tasks/create_task/update_task.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListTaskTags(client, opts))
}

func handleListTaskTags(client OdooClient, opts Options) mcp.ToolHandlerFor[listTaskTagsInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listTaskTagsInput) (*mcp.CallToolResult, any, error) {
		limit, err := nonNegativeInt(in.Limit, "limit")
		if err != nil {
			return toolError(err)
		}
		tags, err := client.ListTaskTags(ctx, in.Search, limit)
		if err != nil {
			return toolError(err)
		}
		return textResult(withScope(tags, opts.Scope, opts.SessionUser))
	}
}

func enrichTasksTags(ctx context.Context, client OdooClient, tasks []map[string]interface{}) error {
	seen := map[int]bool{}
	var ids []int
	for _, t := range tasks {
		for _, id := range userIDsFromRecord(t["tag_ids"]) {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	tags, err := client.ReadTaskTagsByIDs(ctx, ids)
	if err != nil {
		return err
	}
	names := map[int]string{}
	colors := map[int]int{}
	for _, tag := range tags {
		id := intFromRecordID(tag["id"])
		if id <= 0 {
			continue
		}
		if n, ok := tag["name"].(string); ok {
			names[id] = n
		}
		if c, ok := tag["color"].(float64); ok {
			colors[id] = int(c)
		}
	}
	for _, t := range tasks {
		tagIDs := userIDsFromRecord(t["tag_ids"])
		if len(tagIDs) == 0 {
			continue
		}
		rows := make([]map[string]interface{}, 0, len(tagIDs))
		for _, id := range tagIDs {
			row := map[string]interface{}{"id": id}
			if n := names[id]; n != "" {
				row["name"] = n
			}
			if c, ok := colors[id]; ok {
				row["color"] = c
			}
			rows = append(rows, row)
		}
		t["tags"] = rows
	}
	return nil
}

func enrichTaskTags(ctx context.Context, client OdooClient, task map[string]interface{}) error {
	return enrichTasksTags(ctx, client, []map[string]interface{}{task})
}
