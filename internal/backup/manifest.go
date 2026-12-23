package backup

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const gitCommitPrefix = "odoo-mcp: snapshot"

type Manifest struct {
	CreatedAt string            `json:"created_at"`
	URL       string            `json:"odoo_url"`
	Database  string            `json:"odoo_database"`
	Projects  []ManifestProject `json:"projects"`
	Stats     SyncStats         `json:"stats,omitempty"`
}

type ManifestProject struct {
	ID   int    `json:"id"`
	Name string `json:"name,omitempty"`
}

type SyncStats struct {
	Added     int `json:"added"`
	Updated   int `json:"updated"`
	Removed   int `json:"removed"`
	Unchanged int `json:"unchanged"`
}

type TaskIndexEntry struct {
	WriteDate string `json:"write_date"`
	Active    bool   `json:"active,omitempty"`
}

type ProjectIndex map[string]TaskIndexEntry

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func readJSON(path string, dest any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}
