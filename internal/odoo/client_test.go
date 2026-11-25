package odoo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestClient_ListTasksAndCreate(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req jsonRPCRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		switch calls.Load() {
		case 1:
			// authenticate
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      1,
				"result":  7,
			})
		case 2:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      1,
				"result": []map[string]interface{}{
					{"id": 10, "name": "Tarea demo", "project_id": []interface{}{1, "Proyecto A"}},
				},
			})
		default:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      1,
				"result":  99,
			})
		}
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "db", "user", "pass")
	ctx := context.Background()

	tasks, err := c.ListTasks(ctx, ListTasksParams{ProjectID: 1, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0]["id"] != float64(10) {
		t.Fatalf("unexpected tasks: %#v", tasks)
	}

	id, err := c.CreateTask(ctx, CreateTaskValues{Name: "Nueva", ProjectID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if id != 99 {
		t.Fatalf("expected id 99, got %d", id)
	}
}
