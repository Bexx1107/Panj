package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"panj-daemon/internal/workspace"
	"path/filepath"
	"strings"
	"time"
)

func (hm *HarnessManager) loadOrCreateState() {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	defaultWS, _ := workspace.DefaultQuickWorkspace()
	if defaultWS == "" {
		home, _ := os.UserHomeDir()
		defaultWS = filepath.Join(home, ".panj", "workspaces", "quick-chat")
	}
	defaultWSEntry := map[string]any{
		"id":   "ws_quick_default",
		"name": "quick-chat",
		"path": defaultWS,
	}

	loaded := false
	for _, candidatePath := range []string{hm.statePath, hm.statePath + ".bak"} {
		if data, err := os.ReadFile(candidatePath); err == nil && len(data) > 0 {
			data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
			var s map[string]any
			if err := json.Unmarshal(data, &s); err == nil && s != nil {
				hm.state = s
				loaded = true
				break
			}
		}
	}

	if !loaded {
		if existingData, err := os.ReadFile(hm.statePath); err == nil && len(existingData) > 512 {
			_ = os.WriteFile(hm.statePath+".corrupt", existingData, 0644)
		}
		convID := "conv_" + generateID(8)
		conv := map[string]any{
			"id":         convID,
			"title":      "Quick Chat",
			"workspace":  defaultWS,
			"mode":       "quick",
			"model":      hm.settings.Model,
			"created_at": time.Now().Unix(),
			"updated_at": time.Now().Unix(),
			"turns":      make([]any, 0),
			"messages":   make([]any, 0),
		}

		wf := defaultWorkflows()
		ag := defaultAgents()

		hm.state = map[string]any{
			"active_workspace":       defaultWS,
			"active_conversation_id": convID,
			"workspaces":             []any{defaultWSEntry},
			"conversations":          []any{conv},
			"workflows":              wf,
			"custom_agents":          ag,
			"agents":                 ag,
			"total_tokens":           0,
			"total_cost":             0.0,
		}
		_ = hm.saveStateLocked()
		return
	}

	// 1. Filter out internal panj directories and auto-generated quick chat workspaces
	rawWorkspaces, _ := hm.state["workspaces"].([]any)
	filteredWS := make([]any, 0, len(rawWorkspaces))
	for _, w := range rawWorkspaces {
		if wm, ok := w.(map[string]any); ok {
			p := fmt.Sprint(wm["path"])
			name := fmt.Sprint(wm["name"])
			nameLower := strings.ToLower(strings.TrimSpace(name))
			isQuickOrTest := strings.HasPrefix(nameLower, "quick-20") || nameLower == "test-quick-chat"
			if p != "" && !workspace.IsInternalPanjDir(p) && !strings.Contains(nameLower, "panj_api_test") && !isQuickOrTest {
				filteredWS = append(filteredWS, wm)
			}
		}
	}
	// Keep the first existing workspace if everything was filtered out, unless none exists
	if len(filteredWS) == 0 {
		for _, w := range rawWorkspaces {
			if wm, ok := w.(map[string]any); ok {
				p := fmt.Sprint(wm["path"])
				if p != "" && !workspace.IsInternalPanjDir(p) {
					filteredWS = append(filteredWS, wm)
					break
				}
			}
		}
	}
	if len(filteredWS) == 0 {
		filteredWS = []any{defaultWSEntry}
	}
	hm.state["workspaces"] = filteredWS

	// 2. Ensure active_workspace is valid
	activeWS := fmt.Sprint(hm.state["active_workspace"])
	if activeWS == "" || activeWS == "<nil>" || workspace.IsInternalPanjDir(activeWS) || strings.Contains(strings.ToLower(activeWS), "panj_api_test") {
		firstWS, _ := filteredWS[0].(map[string]any)
		hm.state["active_workspace"] = firstWS["path"]
	}

	// 3. Workflows
	if wfs, ok := hm.state["workflows"].([]any); !ok || len(wfs) == 0 {
		hm.state["workflows"] = defaultWorkflows()
	}

	// 4. Custom Agents
	agents, ok1 := hm.state["custom_agents"].([]any)
	legacyAgents, ok2 := hm.state["agents"].([]any)
	if (!ok1 || len(agents) == 0) && (ok2 && len(legacyAgents) > 0) {
		agents = legacyAgents
	} else if (!ok2 || len(legacyAgents) == 0) && (ok1 && len(agents) > 0) {
		legacyAgents = agents
	} else if len(agents) == 0 {
		agents = defaultAgents()
		legacyAgents = agents
	}
	hm.state["custom_agents"] = agents
	hm.state["agents"] = legacyAgents

	// 5. Conversations
	convs, _ := hm.state["conversations"].([]any)
	if len(convs) == 0 {
		convID := "conv_" + generateID(8)
		conv := map[string]any{
			"id":         convID,
			"title":      "New Coding Session",
			"workspace":  hm.state["active_workspace"],
			"mode":       "workspace",
			"model":      hm.settings.Model,
			"created_at": time.Now().Unix(),
			"updated_at": time.Now().Unix(),
			"turns":      make([]any, 0),
			"messages":   make([]any, 0),
		}
		convs = []any{conv}
		hm.state["conversations"] = convs
		hm.state["active_conversation_id"] = convID
	} else {
		isQuickPath := func(pathStr string) bool {
			norm := strings.ToLower(filepath.ToSlash(strings.TrimSpace(pathStr)))
			if norm == "" || norm == "<nil>" {
				return true
			}
			base := strings.ToLower(filepath.Base(pathStr))
			if strings.HasPrefix(base, "quick-20") || base == "quick-chat" || base == "test-quick-chat" {
				return true
			}
			return strings.Contains(norm, "/.panj/workspaces/quick")
		}

		knownProjectWS := make(map[string]bool)
		for _, w := range filteredWS {
			if wm, ok := w.(map[string]any); ok {
				p := fmt.Sprint(wm["path"])
				if p != "" && p != "<nil>" && !isQuickPath(p) {
					knownProjectWS[strings.ToLower(filepath.Clean(p))] = true
				}
			}
		}

		for _, c := range convs {
			if cm, ok := c.(map[string]any); ok {
				p := fmt.Sprint(cm["workspace"])
				if workspace.IsInternalPanjDir(p) || strings.Contains(strings.ToLower(p), "panj_api_test") {
					cm["workspace"] = hm.state["active_workspace"]
					p = fmt.Sprint(cm["workspace"])
				}
				existingMode, _ := cm["mode"].(string)
				if isQuickPath(p) {
					cm["mode"] = "quick"
				} else if p != "" && p != "<nil>" && knownProjectWS[strings.ToLower(filepath.Clean(p))] {
					cm["mode"] = "workspace"
				} else if existingMode == "quick" {
					cm["mode"] = "quick"
				}
			}
		}
		activeConvID := fmt.Sprint(hm.state["active_conversation_id"])
		hasActive := false
		for _, c := range convs {
			if cm, ok := c.(map[string]any); ok && cm["id"] == activeConvID {
				hasActive = true
				break
			}
		}
		if !hasActive {
			firstConv, _ := convs[0].(map[string]any)
			hm.state["active_conversation_id"] = firstConv["id"]
		}
	}

	if _, ok := hm.state["total_tokens"]; !ok {
		hm.state["total_tokens"] = 0
	}
	if _, ok := hm.state["total_cost"]; !ok {
		hm.state["total_cost"] = 0.0
	}

	// 6. Rehydrate subagentRuns from conversations' turns
	hm.subagentsMu.Lock()
	seenSubIDs := make(map[string]bool)
	for _, sr := range hm.subagentRuns {
		if sr != nil && sr.ID != "" {
			seenSubIDs[sr.ID] = true
		}
	}
	for _, c := range convs {
		if cm, ok := c.(map[string]any); ok {
			cID := fmt.Sprint(cm["id"])
			if turns, ok := cm["turns"].([]any); ok {
				for _, t := range turns {
					if tm, ok := t.(map[string]any); ok {
						compactTurnInPlace(tm)
						if subList, ok := tm["subagents"].([]any); ok {
							for _, sItem := range subList {
								if sm, ok := sItem.(map[string]any); ok {
									st := fmt.Sprint(sm["status"])
									if st == "running" || st == "" || st == "<nil>" {
										sm["status"] = "completed"
										sm["current_action"] = "Completed"
									}
									if steps, ok := sm["steps"].([]any); ok {
										for _, stepItem := range steps {
											if stepMap, ok := stepItem.(map[string]any); ok {
												if fmt.Sprint(stepMap["status"]) == "running" {
													stepMap["status"] = "completed"
												}
											}
										}
									}
									sID := fmt.Sprint(sm["id"])
									if sID != "" && !seenSubIDs[sID] {
										seenSubIDs[sID] = true
										sr := subagentRunFromMap(sm, cID)
										if sr != nil {
											hm.subagentRuns = append(hm.subagentRuns, sr)
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	hm.subagentsMu.Unlock()

	_ = hm.saveStateLocked()
}

func (hm *HarnessManager) saveStateLocked() error {
	if hm.statePath == "" {
		return nil
	}
	_ = os.MkdirAll(filepath.Dir(hm.statePath), 0755)
	// Compact JSON marshaling is ~3x faster and ~40% smaller than MarshalIndent on large session histories
	data, err := json.Marshal(hm.state)
	if err != nil {
		return err
	}
	// Keep a backup of non-trivial state, throttled to at most once per 60s to avoid double-writing large files on rapid UI actions
	if convs, ok := hm.state["conversations"].([]any); ok && len(convs) > 1 {
		if hm.lastBackupAt.IsZero() || time.Since(hm.lastBackupAt) >= 60*time.Second {
			_ = os.WriteFile(hm.statePath+".bak", data, 0644)
			hm.lastBackupAt = time.Now()
		}
	}
	tmpPath := hm.statePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err == nil {
		if err := os.Rename(tmpPath, hm.statePath); err == nil {
			return nil
		}
	}
	return os.WriteFile(hm.statePath, data, 0644)
}

// normalizeWorkspaceKey canonicalizes workspace paths across Windows/POSIX separators.
func normalizeWorkspaceKey(ws string) string {
	clean := strings.TrimSpace(ws)
	if clean == "" {
		return ""
	}
	clean = strings.ReplaceAll(clean, "\\", "/")
	for strings.Contains(clean, "//") {
		clean = strings.ReplaceAll(clean, "//", "/")
	}
	for len(clean) > 1 && strings.HasSuffix(clean, "/") {
		if len(clean) == 3 && clean[1] == ':' {
			break
		}
		clean = strings.TrimSuffix(clean, "/")
	}
	return strings.ToLower(clean)
}

// buildRecentSessionsSummary builds a concise Markdown block of recent conversations
// scoped strictly to activeWorkspace so unrelated project context never leaks across workspaces.
func (hm *HarnessManager) buildRecentSessionsSummary(currentConvID, activeWorkspace string, maxSessions int) string {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	rawConvs, ok := hm.state["conversations"].([]any)
	if !ok || len(rawConvs) == 0 {
		return ""
	}
	if maxSessions <= 0 {
		maxSessions = 5
	}
	targetWS := normalizeWorkspaceKey(activeWorkspace)

	var lines []string
	for _, rc := range rawConvs {
		cm, ok := rc.(map[string]any)
		if !ok {
			continue
		}
		id, _ := cm["id"].(string)
		if id != "" && id == currentConvID {
			continue
		}

		ws, _ := cm["workspace"].(string)
		if normalizeWorkspaceKey(ws) != targetWS {
			continue
		}

		turns, _ := cm["turns"].([]any)
		if len(turns) == 0 {
			continue
		}

		title, _ := cm["title"].(string)
		if strings.TrimSpace(title) == "" {
			title = "Untitled Session"
		}

		lastSnippet := ""
		for i := len(turns) - 1; i >= 0; i-- {
			tm, ok := turns[i].(map[string]any)
			if !ok {
				continue
			}
			txt, _ := tm["text"].(string)
			txt = strings.TrimSpace(txt)
			if txt != "" {
				txt = strings.ReplaceAll(txt, "\r", " ")
				txt = strings.ReplaceAll(txt, "\n", " ")
				if len(txt) > 180 {
					txt = txt[:180] + "..."
				}
				role, _ := tm["role"].(string)
				if role == "" {
					role = "user"
				}
				lastSnippet = fmt.Sprintf("[%s] %s", role, txt)
				break
			}
		}

		wsStr := ""
		if ws != "" {
			wsStr = fmt.Sprintf(" (workspace: %s)", filepath.Base(ws))
		}
		if lastSnippet != "" {
			lines = append(lines, fmt.Sprintf("- Session '%s'%s: %s", title, wsStr, lastSnippet))
		} else {
			lines = append(lines, fmt.Sprintf("- Session '%s'%s", title, wsStr))
		}

		if len(lines) >= maxSessions {
			break
		}
	}

	if len(lines) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("<recent_sessions_context>\n")
	sb.WriteString("Recent sessions in this workspace:\n")
	for _, l := range lines {
		sb.WriteString(l + "\n")
	}
	sb.WriteString("</recent_sessions_context>\n\n")
	return sb.String()
}
