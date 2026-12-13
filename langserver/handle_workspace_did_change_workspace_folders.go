package langserver

import (
	"context"
	"encoding/json"

	"github.com/sourcegraph/jsonrpc2"
)

func (h *langHandler) handleDidChangeWorkspaceWorkspaceFolders(_ context.Context, _ *jsonrpc2.Conn, req *jsonrpc2.Request) (result any, err error) {
	if req.Params == nil {
		return nil, &jsonrpc2.Error{Code: jsonrpc2.CodeInvalidParams}
	}

	var params DidChangeWorkspaceFoldersParams
	if err := json.Unmarshal(*req.Params, &params); err != nil {
		return nil, err
	}

	return h.didChangeWorkspaceFolders(&params)
}

func (h *langHandler) didChangeWorkspaceFolders(params *DidChangeWorkspaceFoldersParams) (result any, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	folders := append([]string{}, h.folders...)
	for _, removed := range params.Event.Removed {
		kept := folders[:0]
		for _, folder := range folders {
			if toURI(folder) != removed.URI {
				kept = append(kept, folder)
			}
		}
		folders = kept
	}
	for _, added := range params.Event.Added {
		found := false
		for _, folder := range folders {
			if toURI(folder) == added.URI {
				found = true
				break
			}
		}
		if !found {
			if folder, err := fromURI(added.URI); err == nil {
				folders = append(folders, folder)
			}
		}
	}
	h.folders = folders
	return nil, nil
}
