package backup

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"odoo_mcp/internal/odoo"
)

const taskBatchSize = 80

var taskReadFields = []string{
	"id", "name", "description", "project_id", "stage_id", "personal_stage_type_id",
	"priority", "date_deadline", "user_ids", "tag_ids", "color", "active", "write_date",
}

// OdooClient abstrae lecturas necesarias para exportar.
type OdooClient interface {
	ListProjects(ctx context.Context, limit int, projectIDs ...int) ([]map[string]interface{}, error)
	SearchTaskTimestamps(ctx context.Context, projectID int) ([]map[string]interface{}, error)
	ReadTasks(ctx context.Context, ids []int, fields []string) ([]map[string]interface{}, error)
	ReadProject(ctx context.Context, projectID int) (map[string]interface{}, error)
	ReadUsers(ctx context.Context, ids []int) ([]map[string]interface{}, error)
	ReadTaskStagesByIDs(ctx context.Context, ids []int) ([]map[string]interface{}, error)
	ReadTaskTagsByIDs(ctx context.Context, ids []int) ([]map[string]interface{}, error)
}

func syncProject(ctx context.Context, client OdooClient, root string, projectID int, stats *SyncStats) error {
	projectDir := filepath.Join(root, "projects", strconv.Itoa(projectID))
	tasksDir := filepath.Join(projectDir, "tasks")
	indexPath := filepath.Join(projectDir, "index.json")

	remote, err := client.SearchTaskTimestamps(ctx, projectID)
	if err != nil {
		return fmt.Errorf("project %d: list tasks: %w", projectID, err)
	}

	index := ProjectIndex{}
	if _, err := os.Stat(indexPath); err == nil {
		if err := readJSON(indexPath, &index); err != nil {
			return fmt.Errorf("project %d: leer index.json: %w", projectID, err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("project %d: stat index.json: %w", projectID, err)
	}

	remoteIDs := make(map[int]string, len(remote))
	for _, row := range remote {
		id := intFromAny(row["id"])
		if id <= 0 {
			continue
		}
		remoteIDs[id] = stringFromAny(row["write_date"])
	}

	var toRead []int
	projectUnchanged := 0
	for id, wd := range remoteIDs {
		key := strconv.Itoa(id)
		prev, ok := index[key]
		if !ok || prev.WriteDate != wd {
			toRead = append(toRead, id)
		} else {
			projectUnchanged++
		}
	}

	projectRemoved := 0
	for key := range index {
		id, err := strconv.Atoi(key)
		if err != nil {
			continue
		}
		if _, still := remoteIDs[id]; !still {
			taskPath := filepath.Join(tasksDir, key+".json")
			if err := os.Remove(taskPath); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("project %d: eliminar tarea %s: %w", projectID, key, err)
			}
			delete(index, key)
			projectRemoved++
		}
	}

	projectAdded, projectUpdated := 0, 0
	for i := 0; i < len(toRead); i += taskBatchSize {
		end := i + taskBatchSize
		if end > len(toRead) {
			end = len(toRead)
		}
		batch := toRead[i:end]
		tasks, err := client.ReadTasks(ctx, batch, taskReadFields)
		if err != nil {
			return err
		}
		for _, t := range tasks {
			id := intFromAny(t["id"])
			if id <= 0 {
				continue
			}
			key := strconv.Itoa(id)
			wd := stringFromAny(t["write_date"])
			_, existed := index[key]
			if err := writeJSON(filepath.Join(tasksDir, key+".json"), t); err != nil {
				return err
			}
			active := true
			if v, ok := t["active"].(bool); ok {
				active = v
			}
			index[key] = TaskIndexEntry{WriteDate: wd, Active: active}
			if existed {
				projectUpdated++
			} else {
				projectAdded++
			}
		}
	}

	stats.Added += projectAdded
	stats.Updated += projectUpdated
	stats.Removed += projectRemoved
	stats.Unchanged += projectUnchanged

	if err := writeJSON(indexPath, index); err != nil {
		return err
	}

	proj, err := client.ReadProject(ctx, projectID)
	if err != nil {
		return err
	}
	return writeJSON(filepath.Join(projectDir, "project.json"), proj)
}

func syncCatalogs(ctx context.Context, client OdooClient, root string, projectIDs []int) error {
	stageIDs := map[int]struct{}{}
	userIDs := map[int]struct{}{}
	tagIDs := map[int]struct{}{}

	for _, pid := range projectIDs {
		projectDir := filepath.Join(root, "projects", strconv.Itoa(pid), "tasks")
		entries, err := os.ReadDir(projectDir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
				continue
			}
			var task map[string]interface{}
			if err := readJSON(filepath.Join(projectDir, e.Name()), &task); err != nil {
				return fmt.Errorf("leer tarea exportada %s: %w", filepath.Join(projectDir, e.Name()), err)
			}
			for _, field := range []string{"stage_id", "personal_stage_type_id"} {
				if sid, _, ok := odoo.StagePair(task[field]); ok && sid > 0 {
					stageIDs[sid] = struct{}{}
				}
			}
			for _, uid := range intSliceFromAny(task["user_ids"]) {
				userIDs[uid] = struct{}{}
			}
			for _, tid := range intSliceFromAny(task["tag_ids"]) {
				tagIDs[tid] = struct{}{}
			}
		}
	}

	if len(stageIDs) > 0 {
		stages, err := client.ReadTaskStagesByIDs(ctx, mapKeys(stageIDs))
		if err != nil {
			return err
		}
		for _, st := range stages {
			id := intFromAny(st["id"])
			if id <= 0 {
				continue
			}
			if err := writeJSON(filepath.Join(root, "stages", strconv.Itoa(id)+".json"), st); err != nil {
				return err
			}
		}
	}
	if err := pruneCatalogDir(filepath.Join(root, "stages"), stageIDs); err != nil {
		return err
	}

	if len(userIDs) > 0 {
		users, err := client.ReadUsers(ctx, mapKeys(userIDs))
		if err != nil {
			return err
		}
		for _, u := range users {
			id := intFromAny(u["id"])
			if id <= 0 {
				continue
			}
			if err := writeJSON(filepath.Join(root, "users", strconv.Itoa(id)+".json"), u); err != nil {
				return err
			}
		}
	}
	if err := pruneCatalogDir(filepath.Join(root, "users"), userIDs); err != nil {
		return err
	}

	if len(tagIDs) > 0 {
		tags, err := client.ReadTaskTagsByIDs(ctx, mapKeys(tagIDs))
		if err != nil {
			return err
		}
		for _, tag := range tags {
			id := intFromAny(tag["id"])
			if id <= 0 {
				continue
			}
			if err := writeJSON(filepath.Join(root, "tags", strconv.Itoa(id)+".json"), tag); err != nil {
				return err
			}
		}
	}
	if err := pruneCatalogDir(filepath.Join(root, "tags"), tagIDs); err != nil {
		return err
	}
	return nil
}

// pruneCatalogDir elimina ficheros .json de catálogo que ya no están referenciados.
func pruneCatalogDir(dir string, keep map[int]struct{}) error {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		id, err := strconv.Atoi(strings.TrimSuffix(e.Name(), ".json"))
		if err != nil {
			continue
		}
		if _, ok := keep[id]; ok {
			continue
		}
		if err := os.Remove(filepath.Join(dir, e.Name())); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("podar catálogo %s: %w", filepath.Join(dir, e.Name()), err)
		}
	}
	return nil
}

func resolveProjectIDs(ctx context.Context, client OdooClient, scoped []int) ([]int, error) {
	if len(scoped) > 0 {
		return scoped, nil
	}
	projects, err := client.ListProjects(ctx, 200)
	if err != nil {
		return nil, err
	}
	ids := make([]int, 0, len(projects))
	for _, p := range projects {
		if id := intFromAny(p["id"]); id > 0 {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func intFromAny(v interface{}) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case json.Number:
		i, _ := t.Int64()
		return int(i)
	}
	return 0
}

func stringFromAny(v interface{}) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func many2oneID(v interface{}) int {
	switch t := v.(type) {
	case []interface{}:
		if len(t) > 0 {
			return intFromAny(t[0])
		}
	case float64:
		return int(t)
	}
	return 0
}

func intSliceFromAny(v interface{}) []int {
	raw, ok := v.([]interface{})
	if !ok {
		return nil
	}
	out := make([]int, 0, len(raw))
	for _, x := range raw {
		if id := intFromAny(x); id > 0 {
			out = append(out, id)
		}
	}
	return out
}

func mapKeys(m map[int]struct{}) []int {
	out := make([]int, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func commitMessage(stats SyncStats, at time.Time) string {
	return fmt.Sprintf("%s (%s) +%d ~%d -%d",
		gitCommitPrefix, at.UTC().Format(time.RFC3339), stats.Added, stats.Updated, stats.Removed)
}

func projectNames(ctx context.Context, client OdooClient, ids []int) ([]ManifestProject, error) {
	var out []ManifestProject
	for _, id := range ids {
		p, err := client.ReadProject(ctx, id)
		if err != nil {
			out = append(out, ManifestProject{ID: id})
			continue
		}
		name, _ := p["name"].(string)
		out = append(out, ManifestProject{ID: id, Name: name})
	}
	return out, nil
}

func parseTaskJSON(data []byte) (map[string]interface{}, error) {
	var task map[string]interface{}
	if err := json.Unmarshal(data, &task); err != nil {
		return nil, err
	}
	return task, nil
}
