package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"panj-daemon/internal/workspace"
)

// validateWorkspacePathChars rejects strings that cannot be a real filesystem
// path or display name: NUL bytes and other ASCII control characters. Without
// this check a path like "/tmp/proj\n" would create a directory whose name
// contains a newline, and a NUL byte would only fail deep inside os.MkdirAll
// with a leaked absolute host path in the error message.
func validateWorkspacePathChars(value string) error {
	for _, r := range value {
		if r == 0 || r < 0x20 || r == 0x7f {
			return fmt.Errorf("contains invalid control character %q", r)
		}
	}
	return nil
}

func (s *Server) handleAddWorkspace(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if !decodeJSONBody(w, r, &body) {
		return
	}
	wsPath, _ := body["path"].(string)
	if wsPath == "" {
		wsPath, _ = body["name"].(string)
	}
	wsPath = strings.TrimSpace(wsPath)
	if wsPath == "" {
		writeError(w, http.StatusBadRequest, "path or name is required")
		return
	}
	if err := validateWorkspacePathChars(wsPath); err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "invalid workspace path", err)
		return
	}
	name, _ := body["name"].(string)
	if err := validateWorkspacePathChars(name); err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "invalid workspace name", err)
		return
	}
	res, err := s.Harness.AddWorkspace(wsPath, name)
	if err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "failed adding workspace", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleRemoveWorkspace(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	wsPath, _ := body["path"].(string)
	if wsPath == "" {
		wsPath, _ = body["workspace"].(string)
	}
	if wsPath == "" {
		wsPath, _ = body["id"].(string)
	}
	if wsPath == "" {
		wsPath, _ = body["name"].(string)
	}
	if wsPath == "" {
		wsPath = r.URL.Query().Get("path")
	}
	if wsPath == "" {
		wsPath = r.URL.Query().Get("workspace")
	}
	wsPath = strings.TrimSpace(wsPath)
	if wsPath == "" {
		writeError(w, http.StatusBadRequest, "workspace path or id is required")
		return
	}
	if err := validateWorkspacePathChars(wsPath); err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "invalid workspace path", err)
		return
	}
	res := s.Harness.RemoveWorkspace(wsPath)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleSelectWorkspace(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if !decodeJSONBody(w, r, &body) {
		return
	}
	wsPath, _ := body["workspace"].(string)
	if wsPath == "" {
		wsPath, _ = body["path"].(string)
	}
	if wsPath == "" {
		wsPath, _ = body["name"].(string)
	}
	wsPath = strings.TrimSpace(wsPath)
	if wsPath == "" {
		writeError(w, http.StatusBadRequest, "workspace path is required")
		return
	}
	if err := validateWorkspacePathChars(wsPath); err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "invalid workspace path", err)
		return
	}
	res, err := s.Harness.SelectWorkspace(wsPath)
	if err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "failed selecting workspace", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleRenameWorkspace(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if !decodeJSONBody(w, r, &body) {
		return
	}
	target, _ := body["path"].(string)
	if target == "" {
		target, _ = body["id"].(string)
	}
	if target == "" {
		target, _ = body["workspace"].(string)
	}
	target = strings.TrimSpace(target)
	if target == "" {
		writeError(w, http.StatusBadRequest, "workspace path or id is required")
		return
	}
	if err := validateWorkspacePathChars(target); err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "invalid workspace path", err)
		return
	}
	newName, _ := body["name"].(string)
	if err := validateWorkspacePathChars(newName); err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "invalid workspace name", err)
		return
	}
	res, err := s.Harness.RenameWorkspace(target, newName)
	if err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "failed renaming workspace", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleSetWorkspaceGroup(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if !decodeJSONBody(w, r, &body) {
		return
	}
	target, _ := body["path"].(string)
	if target == "" {
		target, _ = body["id"].(string)
	}
	if target == "" {
		target, _ = body["workspace"].(string)
	}
	target = strings.TrimSpace(target)
	if target == "" {
		writeError(w, http.StatusBadRequest, "workspace path or id is required")
		return
	}
	if err := validateWorkspacePathChars(target); err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "invalid workspace path", err)
		return
	}
	group, _ := body["group"].(string)
	if err := validateWorkspacePathChars(group); err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "invalid workspace group name", err)
		return
	}
	res, err := s.Harness.SetWorkspaceGroup(target, group)
	if err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "failed setting workspace group", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleCreateWorkspaceGroup(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if !decodeJSONBody(w, r, &body) {
		return
	}
	name, _ := body["name"].(string)
	if err := validateWorkspacePathChars(name); err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "invalid workspace group name", err)
		return
	}
	res, err := s.Harness.CreateWorkspaceGroup(name)
	if err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "failed creating workspace group", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleRenameWorkspaceGroup(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if !decodeJSONBody(w, r, &body) {
		return
	}
	oldName, _ := body["old_name"].(string)
	newName, _ := body["new_name"].(string)
	if err := validateWorkspacePathChars(oldName); err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "invalid workspace group name", err)
		return
	}
	if err := validateWorkspacePathChars(newName); err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "invalid workspace group name", err)
		return
	}
	res, err := s.Harness.RenameWorkspaceGroup(oldName, newName)
	if err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "failed renaming workspace group", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleDeleteWorkspaceGroup(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	name, _ := body["name"].(string)
	if name == "" {
		name = r.URL.Query().Get("name")
	}
	if err := validateWorkspacePathChars(name); err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "invalid workspace group name", err)
		return
	}
	res, err := s.Harness.DeleteWorkspaceGroup(name)
	if err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "failed deleting workspace group", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleReorderWorkspaces(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Paths []string `json:"paths"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}
	writeJSON(w, http.StatusOK, s.Harness.ReorderWorkspaces(body.Paths))
}

func (s *Server) handleReorderWorkspaceGroups(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Groups []string `json:"groups"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}
	writeJSON(w, http.StatusOK, s.Harness.ReorderWorkspaceGroups(body.Groups))
}

func (s *Server) handleBrowseWorkspace(w http.ResponseWriter, r *http.Request) {
	chosen, err := workspace.BrowseNativeFolder()
	if err != nil {
		writeWrappedError(w, http.StatusInternalServerError, ErrCodeInternal, "failed opening native folder picker", err)
		return
	}
	if strings.TrimSpace(chosen) == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "cancelled",
			"path":   "",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"path":   chosen,
	})
}
