package backup

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type fakeOdoo struct {
	tasksByProject map[int][]map[string]interface{}
}

func (f *fakeOdoo) ListProjects(ctx context.Context, limit int) ([]map[string]interface{}, error) {
	return []map[string]interface{}{{"id": float64(1), "name": "P1"}}, nil
}

func (f *fakeOdoo) SearchTaskTimestamps(ctx context.Context, projectID int) ([]map[string]interface{}, error) {
	return f.tasksByProject[projectID], nil
}

func (f *fakeOdoo) ReadTasks(ctx context.Context, ids []int, fields []string) ([]map[string]interface{}, error) {
	var out []map[string]interface{}
	for _, id := range ids {
		for _, row := range f.tasksByProject[1] {
			if intFromAny(row["id"]) == id {
				out = append(out, map[string]interface{}{
					"id": id, "name": "task", "write_date": row["write_date"],
					"project_id": []interface{}{float64(1), "P1"}, "active": true,
					"user_ids": []interface{}{float64(10)}, "tag_ids": []interface{}{float64(20)},
					"stage_id": []interface{}{float64(5), "Todo"},
				})
			}
		}
	}
	return out, nil
}

func (f *fakeOdoo) ReadProject(ctx context.Context, projectID int) (map[string]interface{}, error) {
	return map[string]interface{}{"id": float64(projectID), "name": "P1"}, nil
}

func (f *fakeOdoo) ReadUsers(ctx context.Context, ids []int) ([]map[string]interface{}, error) {
	return []map[string]interface{}{{"id": float64(10), "name": "User"}}, nil
}

func (f *fakeOdoo) ReadTaskStagesByIDs(ctx context.Context, ids []int) ([]map[string]interface{}, error) {
	return []map[string]interface{}{{"id": float64(5), "name": "Todo"}}, nil
}

func (f *fakeOdoo) ReadTaskTagsByIDs(ctx context.Context, ids []int) ([]map[string]interface{}, error) {
	return []map[string]interface{}{{"id": float64(20), "name": "Bug", "color": float64(1)}}, nil
}

func TestDeltaSyncOnlyChangedTask(t *testing.T) {
	if _, err := execLookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}
	dir := t.TempDir()
	client := &fakeOdoo{tasksByProject: map[int][]map[string]interface{}{
		1: {
			{"id": float64(100), "write_date": "2025-01-01 10:00:00"},
			{"id": float64(101), "write_date": "2025-01-01 10:00:00"},
		},
	}}
	store := NewStore(dir, "https://test", "db", []int{1}, 20, "off", client)

	res1, err := store.CreateSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !res1.Committed {
		t.Fatal("expected first commit")
	}

	client.tasksByProject[1][1]["write_date"] = "2025-01-02 12:00:00"
	res2, err := store.CreateSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res2.Stats.Updated != 1 {
		t.Fatalf("stats: %+v", res2.Stats)
	}
	if res2.Stats.Added != 0 {
		t.Fatalf("unexpected added: %+v", res2.Stats)
	}

	taskPath := filepath.Join(dir, "projects", "1", "tasks", "101.json")
	if _, err := os.Stat(taskPath); err != nil {
		t.Fatal(err)
	}
}

func execLookPath(name string) (string, error) {
	return exec.LookPath(name)
}