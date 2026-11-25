package backup

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"odoo_mcp/internal/config"
)

type Store struct {
	dir         string
	url         string
	database    string
	projectIDs  []int
	keep        int
	guardWrites string
	client      OdooClient

	mu              sync.Mutex
	firstWriteGuard bool
}

type CreateResult struct {
	Commit    string    `json:"commit"`
	Path      string    `json:"path"`
	Committed bool      `json:"committed"`
	Stats     SyncStats `json:"stats"`
}

func NewStore(dir, url, database string, projectIDs []int, keep int, guardWrites string, client OdooClient) *Store {
	return &Store{
		dir:           dir,
		url:           url,
		database:      database,
		projectIDs:    append([]int(nil), projectIDs...),
		keep:          keep,
		guardWrites:   guardWrites,
		client:        client,
	}
}

func NewStoreFromConfig(configPath string, cfg *config.Config, client OdooClient) (*Store, error) {
	if !cfg.Backup.IsEnabled() {
		return nil, nil
	}
	dir, err := config.BackupRoot(configPath, cfg.Backup, cfg.Odoo.URL, cfg.Odoo.Database, cfg.Server.ProjectIDs)
	if err != nil {
		return nil, err
	}
	return NewStore(dir, cfg.Odoo.URL, cfg.Odoo.Database, cfg.Server.ProjectIDs, cfg.Backup.Keep, cfg.Backup.GuardWrites, client), nil
}

func (s *Store) Dir() string {
	return s.dir
}

func (s *Store) CreateSnapshot(ctx context.Context) (*CreateResult, error) {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return nil, err
	}
	if err := ensureGitRepo(s.dir); err != nil {
		return nil, err
	}

	projectIDs, err := resolveProjectIDs(ctx, s.client, s.projectIDs)
	if err != nil {
		return nil, err
	}
	if len(projectIDs) == 0 {
		return nil, fmt.Errorf("no hay proyectos para exportar en el scope actual")
	}

	stats := SyncStats{}
	for _, pid := range projectIDs {
		if err := syncProject(ctx, s.client, s.dir, pid, &stats); err != nil {
			return nil, err
		}
	}
	if err := syncCatalogs(ctx, s.client, s.dir, projectIDs); err != nil {
		return nil, err
	}

	projects, err := projectNames(ctx, s.client, projectIDs)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	manifest := Manifest{
		CreatedAt: now.Format(time.RFC3339),
		URL:       s.url,
		Database:  s.database,
		Projects:  projects,
		Stats:     stats,
	}
	if err := writeJSON(filepath.Join(s.dir, "manifest.json"), manifest); err != nil {
		return nil, err
	}

	msg := commitMessage(stats, now)
	commit, committed, err := gitCommitAll(s.dir, msg)
	if err != nil {
		return nil, err
	}

	return &CreateResult{
		Commit:    commit,
		Path:      s.dir,
		Committed: committed,
		Stats:     stats,
	}, nil
}

func (s *Store) ListSnapshots() ([]SnapshotInfo, error) {
	return gitListSnapshots(s.dir, s.keep)
}

func (s *Store) GetTask(projectID, taskID int, commit string) (map[string]interface{}, error) {
	rel := filepath.Join("projects", strconv.Itoa(projectID), "tasks", strconv.Itoa(taskID)+".json")
	rel = filepath.ToSlash(rel)
	if commit != "" {
		data, err := gitShowFile(s.dir, commit, rel)
		if err != nil {
			return nil, err
		}
		return parseTaskJSON(data)
	}
	path := filepath.Join(s.dir, rel)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("tarea %d del proyecto %d no encontrada en snapshot: %w", taskID, projectID, err)
	}
	return parseTaskJSON(data)
}

// GuardBeforeCreate aplica guard_writes=full (delta en la primera mutación del proceso).
func (s *Store) GuardBeforeCreate(ctx context.Context) error {
	if s.guardWrites != "full" {
		return nil
	}
	return s.runFirstWriteGuard(ctx)
}

// GuardBeforeUpdate guarda pre-mutación (light/full) y opcionalmente delta (full).
func (s *Store) GuardBeforeUpdate(ctx context.Context, task map[string]interface{}) error {
	if s.guardWrites == "off" {
		return nil
	}
	if s.guardWrites == "full" {
		if err := s.runFirstWriteGuard(ctx); err != nil {
			return err
		}
	}
	id := intFromAny(task["id"])
	if id <= 0 {
		return fmt.Errorf("backup guard: task sin id")
	}
	dir := filepath.Join(s.dir, ".pre-mutation")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, strconv.Itoa(id)+".json")
	if err := writeJSON(path, task); err != nil {
		return fmt.Errorf("backup pre-mutation: %w", err)
	}
	return nil
}

func (s *Store) runFirstWriteGuard(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.firstWriteGuard {
		return nil
	}
	if _, err := s.CreateSnapshot(ctx); err != nil {
		return fmt.Errorf("backup guard snapshot: %w", err)
	}
	s.firstWriteGuard = true
	return nil
}