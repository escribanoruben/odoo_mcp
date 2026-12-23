package backup

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

type fakeOdoo struct {
	tasksByProject map[int][]map[string]interface{}
}

func (f *fakeOdoo) ListProjects(ctx context.Context, limit int, projectIDs ...int) ([]map[string]interface{}, error) {
	allowed := map[int]bool{}
	for _, id := range projectIDs {
		allowed[id] = true
	}
	var out []map[string]interface{}
	for pid := range f.tasksByProject {
		if len(allowed) > 0 && !allowed[pid] {
			continue
		}
		out = append(out, map[string]interface{}{"id": float64(pid), "name": fmt.Sprintf("P%d", pid)})
	}
	return out, nil
}

func (f *fakeOdoo) SearchTaskTimestamps(ctx context.Context, projectID int) ([]map[string]interface{}, error) {
	return f.tasksByProject[projectID], nil
}

func (f *fakeOdoo) ReadTasks(ctx context.Context, ids []int, fields []string) ([]map[string]interface{}, error) {
	wanted := map[int]bool{}
	for _, id := range ids {
		wanted[id] = true
	}
	var out []map[string]interface{}
	for pid, rows := range f.tasksByProject {
		for _, row := range rows {
			id := intFromAny(row["id"])
			if !wanted[id] {
				continue
			}
			active := true
			if v, ok := row["active"].(bool); ok {
				active = v
			}
			userIDs := row["user_ids"]
			if userIDs == nil {
				userIDs = []interface{}{float64(10)}
			}
			tagIDs := row["tag_ids"]
			if tagIDs == nil {
				tagIDs = []interface{}{float64(20)}
			}
			stageID := row["stage_id"]
			if stageID == nil {
				stageID = []interface{}{float64(5), "Todo"}
			}
			task := map[string]interface{}{
				"id": float64(id), "name": "task", "write_date": row["write_date"],
				"project_id": []interface{}{float64(pid), fmt.Sprintf("P%d", pid)},
				"active":     active, "user_ids": userIDs, "tag_ids": tagIDs, "stage_id": stageID,
				"description": row["description"],
			}
			if v, ok := row["personal_stage_type_id"]; ok {
				task["personal_stage_type_id"] = v
			}
			out = append(out, task)
		}
	}
	return out, nil
}

func (f *fakeOdoo) ReadProject(ctx context.Context, projectID int) (map[string]interface{}, error) {
	return map[string]interface{}{"id": float64(projectID), "name": fmt.Sprintf("P%d", projectID)}, nil
}

func (f *fakeOdoo) ReadUsers(ctx context.Context, ids []int) ([]map[string]interface{}, error) {
	out := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		out = append(out, map[string]interface{}{"id": float64(id), "name": fmt.Sprintf("User %d", id)})
	}
	return out, nil
}

func (f *fakeOdoo) ReadTaskStagesByIDs(ctx context.Context, ids []int) ([]map[string]interface{}, error) {
	out := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		out = append(out, map[string]interface{}{"id": float64(id), "name": fmt.Sprintf("Stage %d", id)})
	}
	return out, nil
}

func (f *fakeOdoo) ReadTaskTagsByIDs(ctx context.Context, ids []int) ([]map[string]interface{}, error) {
	out := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		out = append(out, map[string]interface{}{"id": float64(id), "name": fmt.Sprintf("Tag %d", id), "color": float64(1)})
	}
	return out, nil
}

func TestDeltaSyncOnlyChangedTask(t *testing.T) {
	requireGit(t)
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
	if res2.Stats.Unchanged != 1 {
		t.Fatalf("unexpected unchanged: %+v", res2.Stats)
	}

	taskPath := filepath.Join(dir, "projects", "1", "tasks", "101.json")
	if _, err := os.Stat(taskPath); err != nil {
		t.Fatal(err)
	}
}

func TestSyncStatsRemovedAndUnchanged(t *testing.T) {
	requireGit(t)
	dir := t.TempDir()
	client := &fakeOdoo{tasksByProject: map[int][]map[string]interface{}{
		1: {
			{"id": float64(100), "write_date": "2025-01-01 10:00:00"},
			{"id": float64(101), "write_date": "2025-01-01 10:00:00"},
		},
	}}
	store := NewStore(dir, "https://test", "db", []int{1}, 20, "off", client)
	if _, err := store.CreateSnapshot(context.Background()); err != nil {
		t.Fatal(err)
	}

	// Desaparece la tarea 101; la 100 sigue sin cambios.
	client.tasksByProject[1] = client.tasksByProject[1][:1]
	res, err := store.CreateSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := SyncStats{Removed: 1, Unchanged: 1}
	if res.Stats != want {
		t.Fatalf("stats = %+v, want %+v", res.Stats, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "projects", "1", "tasks", "101.json")); !os.IsNotExist(err) {
		t.Fatalf("la tarea eliminada sigue existiendo: %v", err)
	}
}

func TestSyncStatsAcrossProjects(t *testing.T) {
	requireGit(t)
	dir := t.TempDir()
	client := &fakeOdoo{tasksByProject: map[int][]map[string]interface{}{
		1: {{"id": float64(100), "write_date": "2025-01-01 10:00:00"}},
		2: {{"id": float64(200), "write_date": "2025-01-01 10:00:00"}},
	}}
	store := NewStore(dir, "https://test", "db", []int{1, 2}, 20, "off", client)

	res1, err := store.CreateSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res1.Stats.Added != 2 || res1.Stats.Unchanged != 0 {
		t.Fatalf("primer snapshot stats = %+v", res1.Stats)
	}

	res2, err := store.CreateSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res2.Stats != (SyncStats{Unchanged: 2}) {
		t.Fatalf("segundo snapshot stats = %+v, want Unchanged=2", res2.Stats)
	}
}

func TestCatalogsBothStagesAndPrune(t *testing.T) {
	requireGit(t)
	dir := t.TempDir()
	client := &fakeOdoo{tasksByProject: map[int][]map[string]interface{}{
		1: {{
			"id":                     float64(100),
			"write_date":             "2025-01-01 10:00:00",
			"stage_id":               []interface{}{float64(5), "Todo"},
			"personal_stage_type_id": []interface{}{float64(9), "Bandeja"},
			"tag_ids":                []interface{}{float64(20)},
		}},
	}}
	store := NewStore(dir, "https://test", "db", []int{1}, 20, "off", client)
	if _, err := store.CreateSnapshot(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"stages/5.json", "stages/9.json", "tags/20.json", "users/10.json"} {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Fatalf("falta %s: %v", rel, err)
		}
	}

	// Cambian etapas/etiquetas: los catálogos antiguos deben podarse.
	client.tasksByProject[1][0]["write_date"] = "2025-01-02 10:00:00"
	client.tasksByProject[1][0]["stage_id"] = []interface{}{float64(6), "Doing"}
	client.tasksByProject[1][0]["personal_stage_type_id"] = nil
	client.tasksByProject[1][0]["tag_ids"] = []interface{}{float64(21)}
	if _, err := store.CreateSnapshot(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"stages/6.json", "tags/21.json"} {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Fatalf("falta %s: %v", rel, err)
		}
	}
	for _, rel := range []string{"stages/5.json", "stages/9.json", "tags/20.json"} {
		if _, err := os.Stat(filepath.Join(dir, rel)); !os.IsNotExist(err) {
			t.Fatalf("%s debería haberse podado: %v", rel, err)
		}
	}
}

func TestCommitValidation(t *testing.T) {
	requireGit(t)
	dir := t.TempDir()
	client := &fakeOdoo{tasksByProject: map[int][]map[string]interface{}{
		1: {{"id": float64(100), "write_date": "2025-01-01 10:00:00"}},
	}}
	store := NewStore(dir, "https://test", "db", []int{1}, 20, "off", client)
	res, err := store.CreateSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetTask(1, 100, res.Commit); err != nil {
		t.Fatalf("commit válido rechazado: %v", err)
	}
	for _, bad := range []string{"HEAD", "--output=/tmp/x", "main", "abc"} {
		if _, err := store.GetTask(1, 100, bad); err == nil {
			t.Fatalf("commit inválido %q aceptado", bad)
		}
	}
}

func TestBackupDirRejectsForeignFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ajeno.txt"), []byte("no es del backup"), 0o644); err != nil {
		t.Fatal(err)
	}
	client := &fakeOdoo{tasksByProject: map[int][]map[string]interface{}{
		1: {{"id": float64(100), "write_date": "2025-01-01 10:00:00"}},
	}}
	store := NewStore(dir, "https://test", "db", []int{1}, 20, "off", client)
	if _, err := store.CreateSnapshot(context.Background()); err == nil {
		t.Fatal("esperaba error con directorio no vacío sin .git")
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); !os.IsNotExist(err) {
		t.Fatalf("no debió inicializarse git: %v", err)
	}
}

func TestPreMutationNotCommitted(t *testing.T) {
	requireGit(t)
	dir := t.TempDir()
	client := &fakeOdoo{tasksByProject: map[int][]map[string]interface{}{
		1: {{"id": float64(100), "write_date": "2025-01-01 10:00:00", "description": "<p>original</p>"}},
	}}
	store := NewStore(dir, "https://test", "db", []int{1}, 20, "light", client)

	task := map[string]interface{}{"id": float64(100), "description": "<p>original</p>"}
	if err := store.GuardBeforeUpdate(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateSnapshot(context.Background()); err != nil {
		t.Fatal(err)
	}
	prePath := filepath.Join(dir, ".pre-mutation", "100.json")
	if _, err := os.Stat(prePath); err != nil {
		t.Fatalf("falta la copia pre-mutación: %v", err)
	}
	out, err := exec.Command("git", "-C", dir, "show", "--name-only", "--pretty=format:", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), ".pre-mutation") {
		t.Fatalf(".pre-mutation se commiteó:\n%s", out)
	}
	ignore, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil || !strings.Contains(string(ignore), ".pre-mutation") {
		t.Fatalf(".gitignore sin .pre-mutation: %q err=%v", ignore, err)
	}
}

func TestConcurrentSnapshotsSerialized(t *testing.T) {
	requireGit(t)
	dir := t.TempDir()
	client := &fakeOdoo{tasksByProject: map[int][]map[string]interface{}{
		1: {{"id": float64(100), "write_date": "2025-01-01 10:00:00"}},
	}}
	store := NewStore(dir, "https://test", "db", []int{1}, 20, "off", client)
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := store.CreateSnapshot(context.Background()); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("snapshot concurrente falló: %v", err)
	}
}

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}
}
