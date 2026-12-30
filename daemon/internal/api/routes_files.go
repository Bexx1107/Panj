package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"panj-daemon/internal/tools"
	"panj-daemon/internal/workspace"
)

func (s *Server) handleListFiles(w http.ResponseWriter, r *http.Request) {
	ws := r.URL.Query().Get("workspace")
	if strings.TrimSpace(ws) == "" {
		ws = s.Harness.ActiveWorkspace()
	}
	if strings.TrimSpace(ws) == "" {
		ws = "."
	}
	files := workspace.ListWorkspaceFiles(ws, 400)
	gitInfo := workspace.GetGitInfo(ws)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":    "ok",
		"workspace": ws,
		"files":     files,
		"git_info":  gitInfo,
	})
}

func (s *Server) handleReadFile(w http.ResponseWriter, r *http.Request) {
	ws := r.URL.Query().Get("workspace")
	if strings.TrimSpace(ws) == "" {
		ws = s.Harness.ActiveWorkspace()
	}
	relPath := r.URL.Query().Get("path")
	if strings.TrimSpace(relPath) == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	safePath, err := workspace.ResolveSafePath(ws, relPath)
	if err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, fmt.Sprintf("invalid path %q", relPath), err)
		return
	}
	data, err := os.ReadFile(safePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeErrorCode(w, http.StatusNotFound, ErrCodeNotFound, fmt.Sprintf("File not found: %s", relPath))
			return
		}
		writeWrappedError(w, http.StatusInternalServerError, ErrCodeInternal, fmt.Sprintf("failed reading file %q", relPath), err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"path":    relPath,
		"content": string(data),
		"size":    len(data),
	})
}

func (s *Server) handleWriteFile(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if !decodeJSONBody(w, r, &body) {
		return
	}
	ws, _ := body["workspace"].(string)
	if strings.TrimSpace(ws) == "" {
		ws = s.Harness.ActiveWorkspace()
	}
	relPath, _ := body["path"].(string)
	relPath = strings.TrimSpace(relPath)
	if relPath == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	content, _ := body["content"].(string)
	safePath, err := workspace.ResolveSafePath(ws, relPath)
	if err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, fmt.Sprintf("invalid path %q", relPath), err)
		return
	}
	if err := os.MkdirAll(filepath.Dir(safePath), 0755); err != nil {
		writeWrappedError(w, http.StatusInternalServerError, ErrCodeInternal, fmt.Sprintf("failed creating directory for %q", relPath), err)
		return
	}
	if err := os.WriteFile(safePath, []byte(content), 0644); err != nil {
		writeWrappedError(w, http.StatusInternalServerError, ErrCodeInternal, fmt.Sprintf("failed writing file %q", relPath), err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"path":   relPath,
		"size":   len(content),
	})
}

func (s *Server) handleDeleteFile(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)

	ws, _ := body["workspace"].(string)
	if strings.TrimSpace(ws) == "" {
		ws = r.URL.Query().Get("workspace")
	}
	if strings.TrimSpace(ws) == "" {
		ws = s.Harness.ActiveWorkspace()
	}
	relPath, _ := body["path"].(string)
	if strings.TrimSpace(relPath) == "" {
		relPath = r.URL.Query().Get("path")
	}
	relPath = strings.TrimSpace(relPath)
	if relPath == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	safePath, err := workspace.ResolveSafePath(ws, relPath)
	if err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, fmt.Sprintf("invalid path %q", relPath), err)
		return
	}
	if err := os.RemoveAll(safePath); err != nil {
		writeWrappedError(w, http.StatusInternalServerError, ErrCodeInternal, fmt.Sprintf("failed deleting %q", relPath), err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "deleted",
		"path":   relPath,
	})
}

func (s *Server) handleRawFile(w http.ResponseWriter, r *http.Request) {
	ws := r.URL.Query().Get("workspace")
	if strings.TrimSpace(ws) == "" {
		ws = s.Harness.ActiveWorkspace()
	}
	relPath := r.URL.Query().Get("path")
	if strings.TrimSpace(relPath) == "" {
		relPath = "index.html"
	}
	safePath, err := workspace.ResolveSafePath(ws, relPath)
	if err != nil {
		writeHTMLMessage(w, http.StatusNotFound, fmt.Sprintf("Access denied: %v", err))
		return
	}
	fi, err := os.Stat(safePath)
	if err != nil {
		// On Windows, illegal filename characters (such as '<' and '>' in probe/XSS
		// paths) fail os.Stat with ERROR_INVALID_NAME rather than os.ErrNotExist.
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrInvalid) || strings.ContainsAny(relPath, "<>:\"|?*") {
			writeHTMLMessage(w, http.StatusNotFound, fmt.Sprintf("File not found in workspace: %s", relPath))
			return
		}
		writeHTMLMessage(w, http.StatusInternalServerError, fmt.Sprintf("Error reading file: %v", err))
		return
	}
	if fi.IsDir() {
		writeHTMLMessage(w, http.StatusNotFound, fmt.Sprintf("File not found in workspace: %s", relPath))
		return
	}
	data, err := os.ReadFile(safePath)
	if err != nil {
		writeHTMLMessage(w, http.StatusInternalServerError, fmt.Sprintf("Error reading file: %v", err))
		return
	}
	contentType := getMimeType(safePath, data)
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// writeHTMLMessage writes a minimal HTML error page with escaped message content.
func writeHTMLMessage(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, "<h3>%s</h3>", html.EscapeString(msg))
}

func (s *Server) handleExec(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if !decodeJSONBody(w, r, &body) {
		return
	}
	cmd, _ := body["command"].(string)
	ws, _ := body["workspace"].(string)
	if strings.TrimSpace(ws) == "" {
		ws = s.Harness.ActiveWorkspace()
	}
	if strings.TrimSpace(ws) == "" {
		ws = "."
	}
	timeout := s.Settings.CommandTimeout
	if timeout <= 0 {
		timeout = 120
	}
	executor := tools.NewToolExecutor(ws, timeout)
	if s.Settings != nil && s.Settings.StrictWorkspaceSandbox {
		executor.StrictWorkspaceSandbox = true
	}
	out, success := executor.Execute(r.Context(), "run_command", map[string]any{"command": cmd})
	rc := 0
	if !success {
		rc = 1
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":     "ok",
		"command":    cmd,
		"stdout":     out,
		"stderr":     "",
		"output":     out,
		"returncode": rc,
		"cwd":        ws,
	})
}
