package langserver

import (
	"context"
	"path/filepath"

	"github.com/sourcegraph/jsonrpc2"
)

func (h *langHandler) handleWorkspaceWorkspaceFolders(_ context.Context, _ *jsonrpc2.Conn, req *jsonrpc2.Request) (result any, err error) {
	// workspace/workspaceFolders is sent with no params by spec-compliant clients.
	return h.workspaceFolders()
}

func (h *langHandler) workspaceFolders() (result any, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	workspaces := []WorkspaceFolder{}
	for _, workspace := range h.folders {
		workspaces = append(workspaces, WorkspaceFolder{
			URI:  toURI(workspace),
			Name: filepath.Base(workspace),
		})
	}
	return workspaces, nil
}
