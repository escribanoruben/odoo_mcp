package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"odoo_mcp/internal/odoo"
)

// recordingClient implementa OdooClient y cuenta las llamadas de escritura.
type recordingClient struct {
	createCalls int
	updateCalls int
}

func (c *recordingClient) ListProjects(ctx context.Context, limit int, projectIDs ...int) ([]map[string]interface{}, error) {
	return nil, nil
}

func (c *recordingClient) ListTasks(ctx context.Context, p odoo.ListTasksParams) ([]map[string]interface{}, error) {
	return nil, nil
}

func (c *recordingClient) GetSessionUser(ctx context.Context) (map[string]interface{}, error) {
	return map[string]interface{}{"id": 7, "name": "Test", "username": "test@example.com"}, nil
}

func (c *recordingClient) ListUsers(ctx context.Context, search string, limit int) ([]map[string]interface{}, error) {
	return nil, nil
}

func (c *recordingClient) ReadUsers(ctx context.Context, ids []int) ([]map[string]interface{}, error) {
	return nil, nil
}

func (c *recordingClient) GetTask(ctx context.Context, taskID int, _ bool) (map[string]interface{}, error) {
	return nil, nil
}

func (c *recordingClient) CreateTask(ctx context.Context, v odoo.CreateTaskValues) (int, error) {
	c.createCalls++
	return 99, nil
}

func (c *recordingClient) UpdateTask(ctx context.Context, taskID int, v odoo.UpdateTaskValues) error {
	c.updateCalls++
	return nil
}

func (c *recordingClient) ListTaskStages(ctx context.Context, projectID int) ([]map[string]interface{}, error) {
	return nil, nil
}

func (c *recordingClient) ListTaskTags(ctx context.Context, search string, limit int) ([]map[string]interface{}, error) {
	return nil, nil
}

func (c *recordingClient) ReadTaskTagsByIDs(ctx context.Context, ids []int) ([]map[string]interface{}, error) {
	return nil, nil
}

// callCreateTask monta un servidor MCP con transporte en memoria y llama a create_task.
func callCreateTask(t *testing.T, handler func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error)) (*mcp.CallToolResult, *recordingClient) {
	t.Helper()
	return callCreateTaskWithOpts(t, handler, Options{})
}

func callCreateTaskWithOpts(t *testing.T, handler func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error), opts Options) (*mcp.CallToolResult, *recordingClient) {
	t.Helper()
	ctx := context.Background()
	rc := &recordingClient{}

	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	Register(server, rc, opts)

	ct, st := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, st, nil); err != nil {
		t.Fatalf("server connect: %v", err)
	}
	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "client", Version: "0"}, &mcp.ClientOptions{
		ElicitationHandler: handler,
	})
	cs, err := mcpClient.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	defer cs.Close()

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "create_task",
		Arguments: map[string]any{
			"name":       "Tarea de prueba",
			"project_id": 5,
		},
	})
	if err != nil {
		t.Fatalf("call tool: %v", err)
	}
	return res, rc
}

func TestCreateTaskConElicitationAceptada(t *testing.T) {
	res, rc := callCreateTask(t, func(ctx context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}}, nil
	})
	if res.IsError {
		t.Fatalf("esperaba éxito, obtuve error: %v", res.Content)
	}
	if rc.createCalls != 1 {
		t.Fatalf("esperaba 1 CreateTask, hubo %d", rc.createCalls)
	}
}

func TestCreateTaskConElicitationRechazada(t *testing.T) {
	for _, action := range []string{"decline", "cancel"} {
		action := action
		t.Run(action, func(t *testing.T) {
			res, rc := callCreateTask(t, func(ctx context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
				return &mcp.ElicitResult{Action: action}, nil
			})
			if !res.IsError {
				t.Fatalf("esperaba error para action=%q", action)
			}
			if rc.createCalls != 0 {
				t.Fatalf("no debió ejecutarse CreateTask; hubo %d llamadas", rc.createCalls)
			}
			text := res.Content[0].(*mcp.TextContent).Text
			if !strings.Contains(text, "cancelada por el usuario") {
				t.Errorf("texto inesperado: %q", text)
			}
		})
	}
}

// Fallback elegido: abortar con error si el cliente no soporta elicitation.
func TestCreateTaskSinSoporteElicitationAborta(t *testing.T) {
	res, rc := callCreateTask(t, nil)
	if !res.IsError {
		t.Fatal("esperaba error cuando el cliente no soporta elicitation")
	}
	if rc.createCalls != 0 {
		t.Fatalf("no debió ejecutarse CreateTask; hubo %d llamadas", rc.createCalls)
	}
	text := res.Content[0].(*mcp.TextContent).Text
	if !strings.Contains(text, "abortada") {
		t.Errorf("texto inesperado: %q", text)
	}
}

// Política relajada (server.confirm_writes = "optional"): sin soporte de
// elicitation la escritura se ejecuta sin confirmar.
func TestCreateTaskOpcionalEjecutaSinConfirmar(t *testing.T) {
	res, rc := callCreateTaskWithOpts(t, nil, Options{AllowUnconfirmed: true})
	if res.IsError {
		t.Fatalf("esperaba éxito con AllowUnconfirmed, obtuve error: %v", res.Content)
	}
	if rc.createCalls != 1 {
		t.Fatalf("esperaba 1 CreateTask, hubo %d", rc.createCalls)
	}
}

// Política relajada pero cliente con elicitation: la confirmación se sigue pidiendo.
func TestCreateTaskOpcionalPideConfirmacionSiSoporta(t *testing.T) {
	res, rc := callCreateTaskWithOpts(t, func(ctx context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		return &mcp.ElicitResult{Action: "decline"}, nil
	}, Options{AllowUnconfirmed: true})
	if !res.IsError {
		t.Fatal("esperaba error: el usuario declinó aunque la política sea opcional")
	}
	if rc.createCalls != 0 {
		t.Fatalf("no debió ejecutarse CreateTask; hubo %d llamadas", rc.createCalls)
	}
}
