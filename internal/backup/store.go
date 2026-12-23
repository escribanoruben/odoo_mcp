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
		dir:         dir,
		url:         url,
		database:    database,
		projectIDs:  append([]int(nil), projectIDs...),
		keep:        keep,
		guardWrites: guardWrites,
		client:      client,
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
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.createSnapshotLocked(ctx)
}

func (s *Store) createSnapshotLocked(ctx context.Context) (*CreateResult, error) {
	if err := prepareBackupDir(s.dir); err != nil {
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

// prepareBackupDir solo acepta un directorio nuevo/vacío, uno con .pre-mutation
// de un guard previo, o un repo de backup ya inicializado (.git). Así evitamos
// versionar ficheros ajenos si backup.dir apunta a un directorio existente.
func prepareBackupDir(dir string) error {
	info, err := os.Stat(dir)
	if os.IsNotExist(err) {
		return os.MkdirAll(dir, 0o755)
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("backup dir %q no es un directorio", dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return nil
	}
	allowed := true
	for _, e := range entries {
		switch e.Name() {
		case ".git":
			return nil
		case ".pre-mutation":
			continue
		default:
			allowed = false
		}
	}
	if allowed {
		return nil
	}
	return fmt.Errorf("directorio de backup %q no está vacío y no es un repo de backup (sin .git); usa un directorio dedicado", dir)
}

func (s *Store) ListSnapshots() ([]SnapshotInfo, error) {
	return gitListSnapshots(s.dir, s.keep)
}

func (s *Store) GetTask(projectID, taskID int, commit string) (map[string]interface{}, error) {
	rel := filepath.Join("projects", strconv.Itoa(projectID), "tasks", strconv.Itoa(taskID)+".json")
	rel = filepath.ToSlash(rel)
	if commit != "" {
		if !validCommit(commit) {
			return nil, fmt.Errorf("commit inválido %q: se espera un SHA hexadecimal de 7 a 64 caracteres", commit)
		}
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
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.runFirstWriteGuardLocked(ctx)
}

// GuardBeforeUpdate guarda pre-mutación (light/full) y opcionalmente delta (full).
func (s *Store) GuardBeforeUpdate(ctx context.Context, task map[string]interface{}) error {
	if s.guardWrites == "off" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.guardWrites == "full" {
		if err := s.runFirstWriteGuardLocked(ctx); err != nil {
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

func (s *Store) runFirstWriteGuardLocked(ctx context.Context) error {
	if s.firstWriteGuard {
		return nil
	}
	if _, err := s.createSnapshotLocked(ctx); err != nil {
		return fmt.Errorf("backup guard snapshot: %w", err)
	}
	s.firstWriteGuard = true
	return nil
}
