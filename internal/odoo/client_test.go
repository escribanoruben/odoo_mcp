package odoo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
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

type capturedRPC struct {
	Method string
	Args   []json.RawMessage
}

func newCaptureServer(t *testing.T) (*httptest.Server, func() []capturedRPC) {
	t.Helper()
	var mu sync.Mutex
	var calls []capturedRPC
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Params struct {
				Method string            `json:"method"`
				Args   []json.RawMessage `json:"args"`
			} `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if req.Params.Method == "authenticate" {
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":7}`))
			return
		}
		if req.Params.Method == "execute_kw" {
			mu.Lock()
			calls = append(calls, capturedRPC{Method: req.Params.Method, Args: req.Params.Args})
			mu.Unlock()
			var modelMethod string
			if len(req.Params.Args) > 4 {
				_ = json.Unmarshal(req.Params.Args[4], &modelMethod)
			}
			if modelMethod == "write" || modelMethod == "create" {
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":true}`))
				return
			}
		}
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":[]}`))
	}))
	t.Cleanup(srv.Close)
	return srv, func() []capturedRPC {
		mu.Lock()
		defer mu.Unlock()
		out := make([]capturedRPC, len(calls))
		copy(out, calls)
		return out
	}
}

func executeKWArgs(t *testing.T, call capturedRPC) (method string, argsAny []interface{}, kwargs map[string]interface{}) {
	t.Helper()
	if len(call.Args) < 6 {
		t.Fatalf("execute_kw con args insuficientes: %d", len(call.Args))
	}
	if err := json.Unmarshal(call.Args[4], &method); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(call.Args[5], &argsAny); err != nil {
		t.Fatal(err)
	}
	if len(call.Args) > 6 {
		if err := json.Unmarshal(call.Args[6], &kwargs); err != nil {
			t.Fatal(err)
		}
	}
	return method, argsAny, kwargs
}

func TestClientListTasksUsesProjectIDsDomain(t *testing.T) {
	srv, getCalls := newCaptureServer(t)
	c := NewClient(srv.URL, "db", "user", "pass")
	if _, err := c.ListTasks(context.Background(), ListTasksParams{ProjectIDs: []int{42, 57}, Limit: 10}); err != nil {
		t.Fatal(err)
	}
	calls := getCalls()
	if len(calls) != 1 {
		t.Fatalf("llamadas = %d", len(calls))
	}
	method, argsAny, kwargs := executeKWArgs(t, calls[0])
	if method != "search_read" {
		t.Fatalf("método = %q", method)
	}
	domain := argsAny[0]
	wantDomain := []interface{}{
		[]interface{}{"project_id", "in", []interface{}{float64(42), float64(57)}},
	}
	if !reflect.DeepEqual(domain, wantDomain) {
		t.Fatalf("domain = %#v, want %#v", domain, wantDomain)
	}
	if kwargs["limit"] != float64(10) {
		t.Fatalf("limit = %#v", kwargs["limit"])
	}
}

func TestClientListProjectsFiltersByIDs(t *testing.T) {
	srv, getCalls := newCaptureServer(t)
	c := NewClient(srv.URL, "db", "user", "pass")
	if _, err := c.ListProjects(context.Background(), 20, 42, 57); err != nil {
		t.Fatal(err)
	}
	calls := getCalls()
	if len(calls) != 1 {
		t.Fatalf("llamadas = %d", len(calls))
	}
	_, argsAny, _ := executeKWArgs(t, calls[0])
	domain := argsAny[0]
	wantDomain := []interface{}{
		[]interface{}{"id", "in", []interface{}{float64(42), float64(57)}},
	}
	if !reflect.DeepEqual(domain, wantDomain) {
		t.Fatalf("domain = %#v, want %#v", domain, wantDomain)
	}
}

func TestClientSearchTaskTimestampsIncludesArchived(t *testing.T) {
	srv, getCalls := newCaptureServer(t)
	c := NewClient(srv.URL, "db", "user", "pass")
	if _, err := c.SearchTaskTimestamps(context.Background(), 42); err != nil {
		t.Fatal(err)
	}
	calls := getCalls()
	if len(calls) != 1 {
		t.Fatalf("llamadas = %d", len(calls))
	}
	_, _, kwargs := executeKWArgs(t, calls[0])
	ctx, ok := kwargs["context"].(map[string]interface{})
	if !ok || ctx["active_test"] != false {
		t.Fatalf("context = %#v, se esperaba active_test=false", kwargs["context"])
	}
}

func TestClientUpdateTaskClearsDateDeadline(t *testing.T) {
	srv, getCalls := newCaptureServer(t)
	c := NewClient(srv.URL, "db", "user", "pass")
	empty := ""
	if err := c.UpdateTask(context.Background(), 42, UpdateTaskValues{DateDeadline: &empty}); err != nil {
		t.Fatal(err)
	}
	calls := getCalls()
	if len(calls) != 1 {
		t.Fatalf("llamadas = %d", len(calls))
	}
	_, argsAny, _ := executeKWArgs(t, calls[0])
	vals, ok := argsAny[1].(map[string]interface{})
	if !ok {
		t.Fatalf("vals = %#v", argsAny)
	}
	if vals["date_deadline"] != false {
		t.Fatalf("date_deadline = %#v, want false", vals["date_deadline"])
	}
}
