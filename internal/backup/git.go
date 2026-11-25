package backup

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func ensureGitRepo(dir string) error {
	gitDir := filepath.Join(dir, ".git")
	if _, err := os.Stat(gitDir); err == nil {
		return ensureGitIdentity(dir)
	}
	if err := runGit(dir, "init"); err != nil {
		return fmt.Errorf("git init: %w", err)
	}
	return ensureGitIdentity(dir)
}

func ensureGitIdentity(dir string) error {
	if hasGitConfig(dir, "user.email") && hasGitConfig(dir, "user.name") {
		return nil
	}
	if !hasGitConfig(dir, "user.email") {
		if err := runGit(dir, "config", "user.email", "odoo-mcp@local"); err != nil {
			return err
		}
	}
	if !hasGitConfig(dir, "user.name") {
		if err := runGit(dir, "config", "user.name", "odoo-mcp"); err != nil {
			return err
		}
	}
	return nil
}

func hasGitConfig(dir, key string) bool {
	out, err := exec.Command("git", "-C", dir, "config", "--get", key).Output()
	return err == nil && len(bytes.TrimSpace(out)) > 0
}

func gitCommitAll(dir, message string) (string, bool, error) {
	if err := runGit(dir, "add", "-A"); err != nil {
		return "", false, err
	}
	diff := exec.Command("git", "-C", dir, "diff", "--cached", "--quiet")
	if err := diff.Run(); err == nil {
		head, err := gitHEAD(dir)
		return head, false, err
	}
	if err := runGit(dir, "commit", "-m", message); err != nil {
		return "", false, err
	}
	head, err := gitHEAD(dir)
	return head, true, err
}

func gitHEAD(dir string) (string, error) {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse HEAD: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

type SnapshotInfo struct {
	Commit    string           `json:"commit"`
	CreatedAt string           `json:"created_at,omitempty"`
	Path      string           `json:"path"`
	Projects  []ManifestProject `json:"projects,omitempty"`
	Stats     *SyncStats       `json:"stats,omitempty"`
}

func gitListSnapshots(dir string, limit int) ([]SnapshotInfo, error) {
	if limit <= 0 {
		limit = 20
	}
	out, err := exec.Command(
		"git", "-C", dir, "log",
		"--grep="+gitCommitPrefix,
		"--format=%H%x00%ci%x00%s",
		"-n", strconv.Itoa(limit),
	).Output()
	if err != nil {
		if _, statErr := os.Stat(filepath.Join(dir, ".git")); os.IsNotExist(statErr) {
			return nil, nil
		}
		return nil, fmt.Errorf("git log: %w", err)
	}

	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	var snapshots []SnapshotInfo
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\x00", 3)
		if len(parts) < 2 {
			continue
		}
		commit := parts[0]
		createdAt := parts[1]
		projects, stats := manifestAtCommit(dir, commit)
		snapshots = append(snapshots, SnapshotInfo{
			Commit:    commit,
			CreatedAt: createdAt,
			Path:      dir,
			Projects:  projects,
			Stats:     stats,
		})
	}
	return snapshots, nil
}

func manifestAtCommit(dir, commit string) ([]ManifestProject, *SyncStats) {
	cmd := exec.Command("git", "-C", dir, "show", commit+":manifest.json")
	out, err := cmd.Output()
	if err != nil {
		return nil, nil
	}
	var manifest Manifest
	if err := json.Unmarshal(out, &manifest); err != nil {
		return nil, nil
	}
	return manifest.Projects, &manifest.Stats
}

func gitShowFile(dir, commit, relPath string) ([]byte, error) {
	spec := relPath
	if commit != "" {
		spec = commit + ":" + relPath
	}
	out, err := exec.Command("git", "-C", dir, "show", spec).Output()
	if err != nil {
		return nil, fmt.Errorf("git show %q: %w", spec, err)
	}
	return out, nil
}

func runGit(dir string, args ...string) error {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return fmt.Errorf("%w: %s", err, msg)
		}
		return err
	}
	return nil
}