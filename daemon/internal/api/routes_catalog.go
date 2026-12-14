package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"panj-daemon/internal/mcp"
	"panj-daemon/internal/memory"
	"panj-daemon/internal/skills"
)

func (s *Server) handleListWorkflows(w http.ResponseWriter, r *http.Request) {
	workflows := s.Harness.ListWorkflows()
	if workflows == nil {
		workflows = []map[string]any{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":    "ok",
		"workflows": workflows,
	})
}

func (s *Server) handleSaveWorkflow(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}
	res := s.Harness.SaveWorkflow(body)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleDeleteWorkflow(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		p := strings.TrimPrefix(r.URL.Path, "/api/harness/workflows/")
		id = strings.Trim(p, "/")
	}
	if id == "" {
		writeError(w, http.StatusBadRequest, "workflow id is required")
		return
	}
	res := s.Harness.DeleteWorkflow(id)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleListAgents(w http.ResponseWriter, r *http.Request) {
	agentsList := s.Harness.ListAgents()
	if agentsList == nil {
		agentsList = []map[string]any{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"agents": agentsList,
	})
}

func (s *Server) handleSaveAgent(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}
	res := s.Harness.SaveAgent(body)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleDeleteAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		p := strings.TrimPrefix(r.URL.Path, "/api/harness/agents/")
		id = strings.Trim(p, "/")
	}
	if id == "" {
		writeError(w, http.StatusBadRequest, "agent id is required")
		return
	}
	res := s.Harness.DeleteAgent(id)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleRunAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		p := strings.TrimPrefix(r.URL.Path, "/api/harness/agents/")
		p = strings.TrimSuffix(p, "/run")
		id = strings.Trim(p, "/")
	}
	if id == "" {
		writeError(w, http.StatusBadRequest, "agent id is required")
		return
	}

	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}
	prompt, _ := body["prompt"].(string)
	if prompt == "" {
		prompt, _ = body["task"].(string)
	}
	model, _ := body["model"].(string)
	ws, _ := body["workspace"].(string)
	if strings.TrimSpace(ws) == "" {
		ws = s.Harness.ActiveWorkspace()
	}

	res, err := s.Harness.RunSubagentTask(r.Context(), id, prompt, model, ws)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleListMCP(w http.ResponseWriter, r *http.Request) {
	servers, err := mcp.ListMCPServers()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if servers == nil {
		servers = []mcp.ServerConfig{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"servers": servers,
		"presets": mcp.MCPPresets,
	})
}

func (s *Server) handleSaveMCP(w http.ResponseWriter, r *http.Request) {
	var cfg mcp.ServerConfig
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}
	if strings.TrimSpace(cfg.Name) == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if err := mcp.SaveMCPServer(cfg); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"server": cfg,
	})
}

func (s *Server) handleDeleteMCP(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		p := strings.TrimPrefix(r.URL.Path, "/api/harness/mcp/")
		name = strings.Trim(p, "/")
	}
	if name == "" {
		name = r.URL.Query().Get("name")
	}
	if name == "" && r.Body != nil {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
			name, _ = body["name"].(string)
		}
	}
	name = strings.TrimSpace(name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if err := mcp.DeleteMCPServer(name); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"deleted": name,
	})
}

func (s *Server) handleRefreshMCP(w http.ResponseWriter, r *http.Request) {
	res := mcp.RefreshMCPTools()
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleListSkills(w http.ResponseWriter, r *http.Request) {
	_ = skills.EnsureBuiltinSkillsSeeded()
	ws := r.URL.Query().Get("workspace")
	if strings.TrimSpace(ws) == "" {
		ws = s.Harness.ActiveWorkspace()
	}
	skillList := skills.DiscoverSkills(ws)
	if skillList == nil {
		skillList = []skills.SkillInfo{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"skills": skillList,
	})
}

func (s *Server) handleSaveSkill(w http.ResponseWriter, r *http.Request) {
	var raw map[string]any
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}
	var req skills.SkillSaveRequest
	if v, ok := raw["name"].(string); ok {
		req.Name = v
	}
	if v, ok := raw["description"].(string); ok {
		req.Description = v
	}
	if v, ok := raw["instructions"].(string); ok && v != "" {
		req.Instructions = v
	} else if v, ok := raw["content"].(string); ok && v != "" {
		req.Instructions = v
	} else if v, ok := raw["body"].(string); ok && v != "" {
		req.Instructions = v
	}
	if v, ok := raw["scope"].(string); ok {
		req.Scope = v
	}
	if v, ok := raw["repo_url"].(string); ok && v != "" {
		req.RepoURL = v
	} else if v, ok := raw["repo"].(string); ok && v != "" && v != "local" && v != "builtin" {
		req.RepoURL = v
	}
	if v, ok := raw["folder"].(string); ok && v != "" {
		req.Folder = v
	} else if v, ok := raw["category"].(string); ok && v != "" {
		req.Folder = v
	}
	if v, ok := raw["workspace"].(string); ok {
		req.Workspace = v
	}
	if trigArr, ok := raw["triggers"].([]any); ok {
		for _, item := range trigArr {
			if ts, ok := item.(string); ok && strings.TrimSpace(ts) != "" {
				req.Triggers = append(req.Triggers, strings.TrimSpace(ts))
			}
		}
	} else if trigStr, ok := raw["triggers"].(string); ok {
		for _, part := range strings.Split(trigStr, ",") {
			if strings.TrimSpace(part) != "" {
				req.Triggers = append(req.Triggers, strings.TrimSpace(part))
			}
		}
	}
	if req.Workspace == "" {
		req.Workspace = r.URL.Query().Get("workspace")
	}
	if req.Workspace == "" {
		req.Workspace = s.Harness.ActiveWorkspace()
	}
	saved, err := skills.SaveSkill(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"skill":  saved,
		"skills": skills.DiscoverSkills(req.Workspace),
	})
}

func (s *Server) handleDeleteSkills(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		p := strings.TrimPrefix(r.URL.Path, "/api/harness/skills/")
		if p != r.URL.Path && !strings.Contains(p, "/") {
			name = strings.Trim(p, "/")
		}
	}
	if name == "" {
		name = r.URL.Query().Get("name")
	}
	pathParam := r.URL.Query().Get("path")
	ws := r.URL.Query().Get("workspace")
	if strings.TrimSpace(ws) == "" {
		ws = s.Harness.ActiveWorkspace()
	}

	if name == "" && pathParam == "" && r.Body != nil {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
			if n, ok := body["name"].(string); ok {
				name = strings.TrimSpace(n)
			}
			if p, ok := body["path"].(string); ok {
				pathParam = strings.TrimSpace(p)
			}
		}
	}

	deleted, err := skills.DeleteSkill(name, pathParam, ws)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if deleted == nil {
		deleted = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"deleted": deleted,
	})
}

func (s *Server) handleInstallGitHubSkill(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}
	rawURL, _ := body["url"].(string)
	if strings.TrimSpace(rawURL) == "" {
		rawURL, _ = body["repo_url"].(string)
	}
	if strings.TrimSpace(rawURL) == "" {
		rawURL, _ = body["repo"].(string)
	}
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		writeError(w, http.StatusBadRequest, "url is required")
		return
	}
	res, err := skills.InstallFromGitHub(rawURL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// ---------------------------------------------------------------------------
// Persistent Cross-Session Memory Handlers
// ---------------------------------------------------------------------------

func (s *Server) handleListMemories(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		query = r.URL.Query().Get("query")
	}
	category := r.URL.Query().Get("category")
	workspace := r.URL.Query().Get("workspace")
	if workspace == "" && s.Harness != nil {
		workspace = s.Harness.ActiveWorkspace()
	}

	entries := memory.SearchMemories(query, category, workspace)
	if entries == nil {
		entries = make([]memory.MemoryEntry, 0)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ok",
		"count":    len(entries),
		"memories": entries,
	})
}

func (s *Server) handleSaveMemory(w http.ResponseWriter, r *http.Request) {
	if r.Body == nil {
		writeError(w, http.StatusBadRequest, "request body is required")
		return
	}

	var req struct {
		Key       string   `json:"key"`
		Category  string   `json:"category"`
		Content   string   `json:"content"`
		Workspace string   `json:"workspace"`
		Scope     string   `json:"scope"`
		Tags      []string `json:"tags"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid JSON body: %v", err))
		return
	}

	key := strings.TrimSpace(req.Key)
	if key == "" {
		writeError(w, http.StatusBadRequest, "key is required")
		return
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		writeError(w, http.StatusBadRequest, "content is required")
		return
	}

	ws := strings.TrimSpace(req.Workspace)
	if ws == "" && strings.EqualFold(req.Scope, "workspace") && s.Harness != nil {
		ws = s.Harness.ActiveWorkspace()
	}

	entry, err := memory.SaveMemory(key, req.Category, content, ws, req.Tags)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("failed saving memory: %v", err))
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"memory": entry,
	})
}

func (s *Server) handleDeleteMemory(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if key == "" {
		key = r.URL.Query().Get("key")
	}
	if key == "" {
		key = r.URL.Query().Get("id")
	}
	if key == "" && strings.HasPrefix(r.URL.Path, "/api/harness/memories/") {
		key = strings.TrimPrefix(r.URL.Path, "/api/harness/memories/")
		key = strings.TrimSuffix(key, "/")
	}

	if key == "" && r.Body != nil {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil && body != nil {
			if k, ok := body["key"].(string); ok {
				key = k
			} else if id, ok := body["id"].(string); ok {
				key = id
			}
		}
	}

	key = strings.TrimSpace(key)
	if key == "" {
		writeError(w, http.StatusBadRequest, "key or id is required")
		return
	}

	deleted, err := memory.DeleteMemory(key)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("failed deleting memory: %v", err))
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"deleted": deleted,
		"key":     key,
	})
}
