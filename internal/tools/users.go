package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type listUsersInput struct {
	Search string  `json:"search,omitempty" jsonschema:"Filtrar por nombre (ilike), p. ej. Jacek"`
	Limit  float64 `json:"limit,omitempty" jsonschema:"Máximo de usuarios (por defecto 50, tope 200)"`
}

func registerUserTools(server *mcp.Server, client OdooClient, opts Options) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_session_user",
		Description: "Usuario Odoo de la sesión MCP (res.users id de la API key configurada). Usar para «mis tareas»: combina con list_tasks y assigned_user_id = id devuelto.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleGetSessionUser(client, opts))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_users",
		Description: "Lista usuarios internos activos (res.users id y name) para resolver nombres antes de create_task/update_task con user_ids.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListUsers(client, opts))
}

func handleGetSessionUser(client OdooClient, opts Options) mcp.ToolHandlerFor[struct{}, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		user, err := client.GetSessionUser(ctx)
		if err != nil {
			return toolError(err)
		}
		return textResult(withScope(user, opts.Scope, opts.SessionUser))
	}
}

func handleListUsers(client OdooClient, opts Options) mcp.ToolHandlerFor[listUsersInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listUsersInput) (*mcp.CallToolResult, any, error) {
		limit, err := nonNegativeInt(in.Limit, "limit")
		if err != nil {
			return toolError(err)
		}
		users, err := client.ListUsers(ctx, in.Search, limit)
		if err != nil {
			return toolError(err)
		}
		return textResult(withScope(users, opts.Scope, opts.SessionUser))
	}
}

func enrichTaskAssignees(ctx context.Context, client OdooClient, task map[string]interface{}) error {
	ids := userIDsFromRecord(task["user_ids"])
	if len(ids) == 0 {
		return nil
	}
	users, err := client.ReadUsers(ctx, ids)
	if err != nil {
		return err
	}
	task["assignees"] = users
	return nil
}

func enrichTasksAssignees(ctx context.Context, client OdooClient, tasks []map[string]interface{}) error {
	seen := map[int]bool{}
	var ids []int
	for _, t := range tasks {
		for _, id := range userIDsFromRecord(t["user_ids"]) {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	users, err := client.ReadUsers(ctx, ids)
	if err != nil {
		return err
	}
	names := map[int]string{}
	for _, u := range users {
		id := intFromRecordID(u["id"])
		if id > 0 {
			if n, ok := u["name"].(string); ok {
				names[id] = n
			}
		}
	}
	for _, t := range tasks {
		assigneeIDs := userIDsFromRecord(t["user_ids"])
		if len(assigneeIDs) == 0 {
			continue
		}
		assignees := make([]map[string]interface{}, 0, len(assigneeIDs))
		for _, id := range assigneeIDs {
			row := map[string]interface{}{"id": id}
			if n := names[id]; n != "" {
				row["name"] = n
			}
			assignees = append(assignees, row)
		}
		t["assignees"] = assignees
	}
	return nil
}

func userIDsFromRecord(v interface{}) []int {
	switch t := v.(type) {
	case []interface{}:
		var out []int
		for _, item := range t {
			switch u := item.(type) {
			case float64:
				out = append(out, int(u))
			case int:
				out = append(out, u)
			case []interface{}:
				if len(u) > 0 {
					if n, ok := u[0].(float64); ok {
						out = append(out, int(n))
					}
				}
			}
		}
		return out
	}
	return nil
}

func intFromRecordID(v interface{}) int {
	if n, ok := v.(float64); ok {
		return int(n)
	}
	return 0
}
