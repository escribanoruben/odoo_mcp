package tools

import (
	"context"
	"sync"

	"odoo_mcp/internal/odoo"
)

type kanbanContext struct {
	client OdooClient
	mu     sync.Mutex
	cache  map[int]bool
}

func newKanbanContext(client OdooClient) *kanbanContext {
	return &kanbanContext{client: client, cache: make(map[int]bool)}
}

func (k *kanbanContext) projectUsesProjectKanban(ctx context.Context, projectID int) (bool, error) {
	if projectID <= 0 {
		return false, nil
	}
	k.mu.Lock()
	if v, ok := k.cache[projectID]; ok {
		k.mu.Unlock()
		return v, nil
	}
	k.mu.Unlock()

	stages, err := k.client.ListTaskStages(ctx, projectID)
	if err != nil {
		return false, err
	}
	uses := odoo.ProjectUsesProjectKanban(stages, projectID)

	k.mu.Lock()
	k.cache[projectID] = uses
	k.mu.Unlock()
	return uses, nil
}
