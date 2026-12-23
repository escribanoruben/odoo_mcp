package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"odoo_mcp/internal/backup"
)

// BackupService expone snapshot y guards de escritura.
type BackupService interface {
	GuardBeforeCreate(ctx context.Context) error
	GuardBeforeUpdate(ctx context.Context, task map[string]interface{}) error
	CreateSnapshot(ctx context.Context) (*backup.CreateResult, error)
	ListSnapshots() ([]backup.SnapshotInfo, error)
	GetTask(projectID, taskID int, commit string) (map[string]interface{}, error)
}

type createSnapshotInput struct{}

type getSnapshotTaskInput struct {
	ProjectID float64 `json:"project_id" jsonschema:"ID del proyecto"`
	TaskID    float64 `json:"task_id" jsonschema:"ID de la tarea"`
	Commit    string  `json:"commit,omitempty" jsonschema:"Commit git (vacío = working tree / HEAD)"`
}

func registerBackupTools(server *mcp.Server, svc BackupService, opts Options) {
	if svc == nil {
		return
	}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_snapshot",
		Description: "Sincroniza tareas del scope con el repo git local y crea un commit (backup incremental).",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false},
	}, handleCreateSnapshot(svc, opts))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_snapshots",
		Description: "Lista commits recientes del backup git (más reciente primero).",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListSnapshots(svc, opts))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_snapshot_task",
		Description: "Lee una tarea exportada del snapshot local (commit opcional).",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleGetSnapshotTask(svc, opts))
}

func handleCreateSnapshot(svc BackupService, opts Options) mcp.ToolHandlerFor[createSnapshotInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, _ createSnapshotInput) (*mcp.CallToolResult, any, error) {
		result, err := svc.CreateSnapshot(ctx)
		if err != nil {
			return toolError(err)
		}
		return textResult(withScope(result, opts.Scope, opts.SessionUser))
	}
}

func handleListSnapshots(svc BackupService, opts Options) mcp.ToolHandlerFor[struct{}, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		snaps, err := svc.ListSnapshots()
		if err != nil {
			return toolError(err)
		}
		if snaps == nil {
			snaps = []backup.SnapshotInfo{}
		}
		return textResult(withScope(snaps, opts.Scope, opts.SessionUser))
	}
}

func handleGetSnapshotTask(svc BackupService, opts Options) mcp.ToolHandlerFor[getSnapshotTaskInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in getSnapshotTaskInput) (*mcp.CallToolResult, any, error) {
		pid, err := positiveInt(in.ProjectID, "project_id")
		if err != nil {
			return toolError(err)
		}
		tid, err := positiveInt(in.TaskID, "task_id")
		if err != nil {
			return toolError(err)
		}
		if opts.Scope.Bound() {
			if err := opts.Scope.CheckAccess(pid); err != nil {
				return toolError(err)
			}
		}
		task, err := svc.GetTask(pid, tid, in.Commit)
		if err != nil {
			return toolError(err)
		}
		return textResult(withScope(task, opts.Scope, opts.SessionUser))
	}
}
