// Package api implements the HTTP REST server and routes for Panj Desktop
// and Agentic Coding Harness.
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"panj-daemon/internal/agent"
	"panj-daemon/internal/config"
)

// Server encapsulates the HTTP API and static file server for Panj.
type Server struct {
	Port       int
	Host       string
	Settings   *config.Settings
	Harness    *agent.HarnessManager
	StartTime  time.Time
	httpServer *http.Server
}

// NewServer initializes a new Server instance.
func NewServer(port int, host string, settings *config.Settings, harness *agent.HarnessManager) *Server {
	if port <= 0 {
		port = 9758
	}
	if host == "" {
		host = "127.0.0.1"
	}
	s := &Server{
		Port:      port,
		Host:      host,
		Settings:  settings,
		Harness:   harness,
		StartTime: time.Now(),
	}
	return s
}

// corsMiddleware provides Cross-Origin Resource Sharing headers for web, desktop, and mobile companion clients,
// while strictly rejecting untrusted external browser origins on localhost to prevent CSRF / DNS rebinding RCE.
func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		referer := r.Header.Get("Referer")

		// On local interfaces (127.0.0.1 / localhost), reject external web origins/referers
		if s.Host == "127.0.0.1" || s.Host == "localhost" {
			if origin != "" && !isLocalOrigin(origin) {
				http.Error(w, "Forbidden: Cross-origin access from untrusted external origin rejected", http.StatusForbidden)
				return
			}
			if referer != "" && !isLocalReferer(referer) {
				http.Error(w, "Forbidden: Cross-origin access from untrusted external referer rejected", http.StatusForbidden)
				return
			}
		}

		if origin != "" {
			if s.Host == "127.0.0.1" || s.Host == "localhost" {
				if isLocalOrigin(origin) {
					w.Header().Set("Access-Control-Allow-Origin", origin)
				}
			} else {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			}
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Pin, X-Session-Token")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isLocalOrigin(origin string) bool {
	if origin == "" {
		return true
	}
	if strings.HasPrefix(origin, "tauri://") || strings.HasPrefix(origin, "wry://") || strings.HasPrefix(origin, "vscode-webview://") {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	h := u.Hostname()
	return h == "127.0.0.1" || h == "localhost"
}

func isLocalReferer(referer string) bool {
	u, err := url.Parse(referer)
	if err != nil {
		return false
	}
	h := u.Hostname()
	return h == "127.0.0.1" || h == "localhost"
}

// authMiddleware enforces PIN authentication if configured, exempting public UI and iframe endpoints.
func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		// Exempt UI and health endpoints that cannot pass custom headers
		if path == "/" || path == "/desktop" || path == "/mobile" ||
			path == "/app" || strings.HasPrefix(path, "/app/") ||
			strings.HasPrefix(path, "/matte-material/") ||
			path == "/api/health" || path == "/api/status" ||
			path == "/api/harness/raw" || path == "/api/panj/provider-models" ||
			path == "/api/panj/llama-health" || path == "/api/panj/onboarding" {
			next.ServeHTTP(w, r)
			return
		}

		if s.Settings != nil && s.Settings.EnablePinAuth && s.Settings.MobilePin != "" {
			pin := r.Header.Get("X-Pin")
			if pin == "" {
				pin = r.URL.Query().Get("pin")
			}
			if pin != s.Settings.MobilePin {
				writeError(w, http.StatusUnauthorized, "Invalid or missing PIN")
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

// Routes constructs the main http.ServeMux routing table for all Panj endpoints.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	// 1. Panj Web UI & Static Assets
	mux.Handle("GET /app/", s.handlePanjUI())
	mux.Handle("GET /matte-material/", s.handleMatteMaterial())
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/app" || r.URL.Path == "/desktop" {
			http.Redirect(w, r, "/app/", http.StatusFound)
			return
		}
		http.NotFound(w, r)
	})

	// 2. Health & Status
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/status", s.handleStatus)

	// 3. Settings & Models
	mux.HandleFunc("GET /api/studio/settings", s.handleGetSettings)
	mux.HandleFunc("POST /api/studio/settings", s.handleSaveSettings)
	mux.HandleFunc("GET /api/config", s.handleGetSettings)
	mux.HandleFunc("PUT /api/config", s.handleSaveSettings)
	mux.HandleFunc("GET /api/studio/models", s.handleModels)
	mux.HandleFunc("GET /api/harness/models", s.handleModels)
	mux.HandleFunc("GET /api/harness/network-info", s.handleNetworkInfo)
	mux.HandleFunc("GET /api/studio/network-info", s.handleNetworkInfo)
	mux.HandleFunc("POST /api/panj/provider-models", s.handleProviderModels)
	mux.HandleFunc("GET /api/panj/llama-health", s.handleLlamaHealth)
	mux.HandleFunc("POST /api/panj/llama-health", s.handleLlamaHealth)
	mux.HandleFunc("GET /api/panj/onboarding", s.handleOnboardingProbe)
	mux.HandleFunc("POST /api/panj/onboarding/apply", s.handleApplyOnboarding)
	mux.HandleFunc("GET /api/panj/model-presets", s.handleListModelPresets)
	mux.HandleFunc("POST /api/panj/model-presets/apply", s.handleApplyModelPreset)

	// 4. State & Turn Control
	mux.HandleFunc("GET /api/harness/state", s.handleGetState)
	mux.HandleFunc("GET /api/harness/live", s.handleGetLive)
	mux.HandleFunc("GET /api/harness/usage", s.handleGetUsage)
	mux.HandleFunc("DELETE /api/harness/usage", s.handleClearUsage)
	mux.HandleFunc("GET /api/harness/context", s.handleGetContext)
	mux.HandleFunc("POST /api/harness/abort", s.handleAbort)
	mux.HandleFunc("POST /api/harness/undo", s.handleUndoTurn)

	// 5. Conversations
	mux.HandleFunc("POST /api/harness/conversations", s.handleCreateConversation)
	mux.HandleFunc("DELETE /api/harness/conversations/{id}", s.handleDeleteConversation)
	mux.HandleFunc("POST /api/harness/conversations/{id}/clear", s.handleClearConversation)
	mux.HandleFunc("POST /api/harness/conversations/{id}/rename", s.handleRenameConversation)
	mux.HandleFunc("PATCH /api/harness/conversations/{id}", s.handleRenameConversation)
	mux.HandleFunc("DELETE /api/harness/conversations/", s.handleDeleteConversation)
	mux.HandleFunc("POST /api/harness/conversations/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/clear") {
			s.handleClearConversation(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/rename") {
			s.handleRenameConversation(w, r)
			return
		}
		s.handleCreateConversation(w, r)
	})

	// 6. Workspaces
	mux.HandleFunc("POST /api/harness/workspaces", s.handleAddWorkspace)
	mux.HandleFunc("DELETE /api/harness/workspaces", s.handleRemoveWorkspace)
	mux.HandleFunc("POST /api/harness/workspaces/remove", s.handleRemoveWorkspace)
	mux.HandleFunc("POST /api/harness/workspaces/select", s.handleSelectWorkspace)
	mux.HandleFunc("POST /api/harness/workspaces/rename", s.handleRenameWorkspace)
	mux.HandleFunc("POST /api/harness/workspaces/group", s.handleSetWorkspaceGroup)
	mux.HandleFunc("POST /api/harness/workspaces/reorder", s.handleReorderWorkspaces)
	mux.HandleFunc("POST /api/harness/workspace-groups", s.handleCreateWorkspaceGroup)
	mux.HandleFunc("POST /api/harness/workspace-groups/rename", s.handleRenameWorkspaceGroup)
	mux.HandleFunc("POST /api/harness/workspace-groups/delete", s.handleDeleteWorkspaceGroup)
	mux.HandleFunc("POST /api/harness/workspace-groups/reorder", s.handleReorderWorkspaceGroups)
	mux.HandleFunc("DELETE /api/harness/workspace-groups", s.handleDeleteWorkspaceGroup)
	mux.HandleFunc("PUT /api/harness/workspace", s.handleSelectWorkspace)
	mux.HandleFunc("POST /api/harness/workspaces/browse", s.handleBrowseWorkspace)

	// 7. Workspace Files & Raw Delivery
	mux.HandleFunc("GET /api/harness/files", s.handleListFiles)
	mux.HandleFunc("GET /api/harness/file", s.handleReadFile)
	mux.HandleFunc("POST /api/harness/file", s.handleWriteFile)
	mux.HandleFunc("DELETE /api/harness/file", s.handleDeleteFile)
	mux.HandleFunc("GET /api/harness/raw", s.handleRawFile)

	// 8. Command Execution & Chat Turns
	mux.HandleFunc("POST /api/harness/exec", s.handleExec)
	mux.HandleFunc("POST /api/harness/chat", s.handleChat)
	mux.HandleFunc("POST /api/chat", s.handleChat)
	mux.HandleFunc("POST /api/harness/mode", s.handleSetAgentMode)
	mux.HandleFunc("POST /api/harness/command/approve", s.handleApproveCommand)
	mux.HandleFunc("POST /api/harness/command/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/approve") {
			s.handleApproveCommand(w, r)
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("POST /api/harness/question/answer", s.handleResolveQuestionApproval)
	mux.HandleFunc("POST /api/harness/question/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/answer") {
			s.handleResolveQuestionApproval(w, r)
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("POST /api/harness/plan/approve", s.handleResolvePlanApproval)
	mux.HandleFunc("POST /api/harness/plan/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/approve") {
			s.handleResolvePlanApproval(w, r)
			return
		}
		http.NotFound(w, r)
	})

	// 9. Workflows CRUD
	mux.HandleFunc("GET /api/harness/workflows", s.handleListWorkflows)
	mux.HandleFunc("POST /api/harness/workflows", s.handleSaveWorkflow)
	mux.HandleFunc("DELETE /api/harness/workflows/{id}", s.handleDeleteWorkflow)
	mux.HandleFunc("DELETE /api/harness/workflows/", s.handleDeleteWorkflow)

	// 10. Autonomous Subagents CRUD & Run
	mux.HandleFunc("GET /api/harness/agents", s.handleListAgents)
	mux.HandleFunc("POST /api/harness/agents", s.handleSaveAgent)
	mux.HandleFunc("DELETE /api/harness/agents/{id}", s.handleDeleteAgent)
	mux.HandleFunc("POST /api/harness/agents/{id}/run", s.handleRunAgent)
	mux.HandleFunc("DELETE /api/harness/agents/", s.handleDeleteAgent)
	mux.HandleFunc("POST /api/harness/agents/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/run") {
			s.handleRunAgent(w, r)
			return
		}
		s.handleSaveAgent(w, r)
	})

	// 10b. Parallel Subagent Engine & Live Transcript API
	mux.HandleFunc("GET /api/harness/subagents", s.handleListSubagents)
	mux.HandleFunc("POST /api/harness/subagents/spawn", s.handleSpawnSubagents)
	mux.HandleFunc("POST /api/harness/subagents/approve", s.handleApproveSubagents)
	mux.HandleFunc("GET /api/harness/subagents/{id}", s.handleGetSubagent)
	mux.HandleFunc("POST /api/harness/subagents/{id}/message", s.handleMessageSubagent)
	mux.HandleFunc("POST /api/harness/subagents/{id}/abort", s.handleAbortSubagent)
	mux.HandleFunc("GET /api/harness/subagents/", s.handleListSubagents)
	mux.HandleFunc("POST /api/harness/subagents/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/spawn") {
			s.handleSpawnSubagents(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/approve") {
			s.handleApproveSubagents(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/message") {
			s.handleMessageSubagent(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/abort") {
			s.handleAbortSubagent(w, r)
			return
		}
		http.NotFound(w, r)
	})

	// 11. MCP Servers CRUD & Live Tool Discovery
	mux.HandleFunc("GET /api/harness/mcp", s.handleListMCP)
	mux.HandleFunc("POST /api/harness/mcp", s.handleSaveMCP)
	mux.HandleFunc("DELETE /api/harness/mcp/{name}", s.handleDeleteMCP)
	mux.HandleFunc("DELETE /api/harness/mcp/", s.handleDeleteMCP)
	mux.HandleFunc("POST /api/harness/mcp/refresh", s.handleRefreshMCP)

	// 12. Skills Library CRUD & GitHub Installer
	mux.HandleFunc("GET /api/harness/skills", s.handleListSkills)
	mux.HandleFunc("POST /api/harness/skills", s.handleSaveSkill)
	mux.HandleFunc("DELETE /api/harness/skills/{name}", s.handleDeleteSkills)
	mux.HandleFunc("DELETE /api/harness/skills", s.handleDeleteSkills)
	mux.HandleFunc("DELETE /api/harness/skills/", s.handleDeleteSkills)
	mux.HandleFunc("POST /api/harness/skills/install-github", s.handleInstallGitHubSkill)

	// 13. Auto-Updater & Release Changelog Engine
	mux.HandleFunc("GET /api/harness/updates", s.handleGetUpdates)
	mux.HandleFunc("GET /api/harness/updates/", s.handleGetUpdates)
	mux.HandleFunc("POST /api/harness/updates/check", s.handleCheckUpdates)
	mux.HandleFunc("POST /api/harness/updates/apply", s.handleApplyUpdate)
	mux.HandleFunc("POST /api/harness/updates/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/check") {
			s.handleCheckUpdates(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/apply") {
			s.handleApplyUpdate(w, r)
			return
		}
		http.NotFound(w, r)
	})

	// 14. Persistent Cross-Session Memory
	mux.HandleFunc("GET /api/harness/memories", s.handleListMemories)
	mux.HandleFunc("GET /api/harness/memories/", s.handleListMemories)
	mux.HandleFunc("POST /api/harness/memories", s.handleSaveMemory)
	mux.HandleFunc("POST /api/harness/memories/", s.handleSaveMemory)
	mux.HandleFunc("DELETE /api/harness/memories/{key}", s.handleDeleteMemory)
	mux.HandleFunc("DELETE /api/harness/memories", s.handleDeleteMemory)
	mux.HandleFunc("DELETE /api/harness/memories/", s.handleDeleteMemory)

	// 15. Context Compaction, Background Tasks & Prompt Modifiers
	mux.HandleFunc("POST /api/harness/compact", s.handleCompact)
	mux.HandleFunc("GET /api/harness/tasks", s.handleListBackgroundTasks)
	mux.HandleFunc("POST /api/harness/tasks/cancel", s.handleCancelBackgroundTask)
	mux.HandleFunc("GET /api/harness/modifiers", s.handlePromptModifiers)
	mux.HandleFunc("POST /api/harness/modifiers", s.handlePromptModifiers)

	return mux
}

// Start begins listening on Host:Port and serves HTTP requests.
func (s *Server) Start() error {
	addr := fmt.Sprintf("%s:%d", s.Host, s.Port)
	s.httpServer = &http.Server{
		Addr:              addr,
		Handler:           s.corsMiddleware(s.authMiddleware(s.Routes())),
		ReadHeaderTimeout: 30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully stops the HTTP server.
func (s *Server) Shutdown(ctx context.Context) error {
	if s.httpServer != nil {
		return s.httpServer.Shutdown(ctx)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// Structured API error codes returned alongside the human-readable "error" field.
// Clients should branch on "code" and may display "error" verbatim.
const (
	ErrCodeBadRequest   = "bad_request"
	ErrCodeInvalidJSON  = "invalid_json"
	ErrCodeUnauthorized = "unauthorized"
	ErrCodeNotFound     = "not_found"
	ErrCodeBadGateway   = "bad_gateway"
	ErrCodeInternal     = "internal_error"
)

// errorCodeForStatus derives a stable machine-readable error code from an HTTP status.
func errorCodeForStatus(status int) string {
	switch status {
	case http.StatusBadRequest, http.StatusMethodNotAllowed, http.StatusRequestEntityTooLarge:
		return ErrCodeBadRequest
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrCodeUnauthorized
	case http.StatusNotFound:
		return ErrCodeNotFound
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return ErrCodeBadGateway
	default:
		if status >= http.StatusInternalServerError {
			return ErrCodeInternal
		}
		return "error"
	}
}

// wrapError annotates err with the failing operation so the error chain stays inspectable via errors.Is/errors.As.
func wrapError(op string, err error) error {
	if err == nil {
		return nil
	}
	if op == "" {
		return err
	}
	return fmt.Errorf("%s: %w", op, err)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// writeError writes a structured JSON error response using the default code for status.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeErrorCode(w, status, errorCodeForStatus(status), msg)
}

// writeErrorCode writes a structured JSON error envelope: {"status":"error","error":...,"code":...}.
func writeErrorCode(w http.ResponseWriter, status int, code, msg string) {
	if code == "" {
		code = errorCodeForStatus(status)
	}
	writeJSON(w, status, map[string]any{
		"status": "error",
		"error":  msg,
		"code":   code,
	})
}

// writeWrappedError annotates err with the failing operation and writes a structured error response.
func writeWrappedError(w http.ResponseWriter, status int, code, op string, err error) {
	writeErrorCode(w, status, code, wrapError(op, err).Error())
}

// decodeJSONBody decodes the JSON request body into dst.
// On failure it writes a structured 400 response and returns false.
func decodeJSONBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r == nil || r.Body == nil {
		writeErrorCode(w, http.StatusBadRequest, ErrCodeInvalidJSON, "request body is required")
		return false
	}
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeErrorCode(w, http.StatusBadRequest, ErrCodeInvalidJSON, "Invalid JSON: "+err.Error())
		return false
	}
	return true
}

func getString(m map[string]any, keys ...string) string {
	if m == nil {
		return ""
	}
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			s := strings.TrimSpace(fmt.Sprint(v))
			if s != "" && s != "<nil>" {
				return s
			}
		}
	}
	return ""
}

func getInt(m map[string]any, keys ...string) int {
	if m == nil {
		return 0
	}
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			switch val := v.(type) {
			case int:
				return val
			case int64:
				return int(val)
			case float64:
				return int(val)
			case string:
				if n, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
					return n
				}
			}
		}
	}
	return 0
}
