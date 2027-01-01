package agent

import (
	"os"
	"panj-daemon/internal/config"
	"panj-daemon/internal/mcp"
	"panj-daemon/internal/skills"
	"panj-daemon/internal/tools"
	"panj-daemon/internal/workspace"
	"path/filepath"
	"strings"
	"time"
)

// NewHarnessManager initializes a HarnessManager instance, loading or seeding state.
func NewHarnessManager(settings *config.Settings) *HarnessManager {
	if settings == nil {
		settings = config.NewDefaultSettings()
	}

	statePath := os.Getenv("PANJ_STATE_PATH")
	if statePath == "" {
		exeName := strings.ToLower(filepath.Base(os.Args[0]))
		if strings.HasSuffix(exeName, ".test.exe") || strings.HasSuffix(exeName, ".test") || strings.Contains(exeName, "_test") {
			tmpDir, _ := os.MkdirTemp("", "panj_test_state_*")
			statePath = filepath.Join(tmpDir, "harness_state.json")
		} else {
			stateDir := config.DefaultConfigDir
			if stateDir == "" {
				home, err := os.UserHomeDir()
				if err != nil {
					home = "."
				}
				stateDir = filepath.Join(home, ".panj")
			}
			_ = os.MkdirAll(stateDir, 0755)
			statePath = filepath.Join(stateDir, "harness_state.json")
		}
	}

	hm := &HarnessManager{
		settings:     settings,
		statePath:    statePath,
		state:        make(map[string]any),
		subagentRuns: make([]*SubagentRun, 0),
	}

	hm.loadOrCreateState()
	return hm
}

// UpdateSettings updates the runtime configuration thread-safely.
func (hm *HarnessManager) UpdateSettings(settings *config.Settings) {
	if settings == nil {
		return
	}
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.settings = settings
	if strings.TrimSpace(settings.Model) != "" {
		activeID, _ := hm.state["active_conversation_id"].(string)
		if convs, ok := hm.state["conversations"].([]any); ok {
			for _, c := range convs {
				if cm, ok := c.(map[string]any); ok && cm["id"] == activeID {
					cm["model"] = strings.TrimSpace(settings.Model)
					_ = hm.saveStateLocked()
					break
				}
			}
		}
	}
}

// GetSettings returns current runtime settings thread-safely.
func (hm *HarnessManager) GetSettings() *config.Settings {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	return hm.settings
}

// getAPIKeysSnapshot returns a thread-safe copy of configured API keys, refreshing from disk if any key is missing.
func (hm *HarnessManager) getAPIKeysSnapshot() map[string]string {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	out := make(map[string]string)
	if hm.settings != nil && hm.settings.APIKeys != nil {
		for k, v := range hm.settings.APIKeys {
			if strings.TrimSpace(v) != "" {
				out[k] = strings.TrimSpace(v)
			}
		}
	}
	if len(out) == 0 {
		loaded := config.LoadConfig()
		if loaded != nil && loaded.APIKeys != nil {
			if hm.settings != nil {
				if hm.settings.APIKeys == nil {
					hm.settings.APIKeys = make(map[string]string)
				}
				for k, v := range loaded.APIKeys {
					hm.settings.APIKeys[k] = v
					out[k] = v
				}
			} else {
				for k, v := range loaded.APIKeys {
					out[k] = v
				}
			}
		}
	}
	return out
}

// ActiveWorkspace returns the currently selected active workspace directory.
func (hm *HarnessManager) ActiveWorkspace() string {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	ws, _ := hm.state["active_workspace"].(string)
	if ws == "" {
		if def, err := workspace.DefaultQuickWorkspace(); err == nil {
			return def
		}
	}
	return ws
}

// ActiveConversationID returns the active conversation ID.
func (hm *HarnessManager) ActiveConversationID() string {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	cid, _ := hm.state["active_conversation_id"].(string)
	return cid
}

// GetFullStatePayload returns the exact JSON payload for GET /api/harness/state.
func (hm *HarnessManager) GetFullStatePayload() map[string]any {
	hm.PruneMissingWorkspaces()

	hm.mu.RLock()
	activeWS, _ := hm.state["active_workspace"].(string)
	model := ""
	provider := ""
	if hm.settings != nil {
		model = hm.settings.Model
		provider = hm.settings.Provider
	}
	mode := hm.agentMode
	if mode == "" {
		if hm.settings != nil && hm.settings.ConfirmCommands {
			mode = "Supervised"
		} else {
			mode = "Autonomous"
		}
	}
	cavemanMode := hm.cavemanMode
	ponytailMode := hm.ponytailMode
	slimState := slimStateForClient(hm.state)
	hm.mu.RUnlock()

	if activeWS == "" {
		if def, err := workspace.DefaultQuickWorkspace(); err == nil {
			activeWS = def
		}
	}

	// Run disk/git/MCP discovery outside hm.mu.RLock so slow filesystem I/O never stalls concurrent writes
	skillsCount := len(skills.DiscoverSkills(activeWS))
	mcpCount := 0
	if mcpCfgs, err := mcp.LoadMCPConfig(); err == nil {
		for _, cfg := range mcpCfgs {
			if cfg.Enabled {
				mcpCount++
			}
		}
	}

	return map[string]any{
		"status":          "ok",
		"state":           slimState,
		"workspace_files": workspace.ListWorkspaceFiles(activeWS, 400),
		"git_info":        workspace.GetGitInfo(activeWS),
		"skills_count":    skillsCount,
		"mcp_count":       mcpCount,
		"default_model":   model,
		"provider":        provider,
		"subagent_runs":   hm.ListSubagentRuns(""),
		"agent_mode":      mode,
		"caveman_mode":    cavemanMode,
		"ponytail_mode":   ponytailMode,
	}
}

// GetStateSnapshot returns a snapshot of full harness state for clients.
func (hm *HarnessManager) GetStateSnapshot() map[string]any {
	return hm.GetFullStatePayload()
}

// GetLiveTurnState returns the streaming state for GET /api/harness/live.
func (hm *HarnessManager) GetLiveTurnState() map[string]any {
	hm.liveMu.RLock()
	defer hm.liveMu.RUnlock()

	lt := hm.liveTurn
	if lt == nil {
		hm.mu.RLock()
		mode := hm.agentMode
		if mode == "" {
			if hm.settings != nil && hm.settings.ConfirmCommands {
				mode = "Supervised"
			} else {
				mode = "Autonomous"
			}
		}
		cMode := hm.cavemanMode
		pMode := hm.ponytailMode
		hm.mu.RUnlock()
		return map[string]any{
			"status":        "ok",
			"running":       false,
			"agent_mode":    mode,
			"caveman_mode":  cMode,
			"ponytail_mode": pMode,
		}
	}

	var toolCalls []tools.ToolCallRecord
	var filesTouched []tools.FileTouch
	var diffs []tools.FileDiff
	if lt.Executor != nil {
		toolCalls, filesTouched, diffs = lt.Executor.Snapshot()
	} else {
		toolCalls = lt.ToolCalls
		filesTouched = lt.FilesTouched
		diffs = lt.Diffs
	}
	if toolCalls == nil {
		toolCalls = make([]tools.ToolCallRecord, 0)
	}
	now := time.Now()
	slimToolCalls := make([]tools.ToolCallRecord, len(toolCalls))
	for i := range toolCalls {
		tc := toolCalls[i]
		if tc.Status == "running" && tc.StartedAt > 0 && tc.DurationSec == 0 {
			d := now.Sub(time.Unix(tc.StartedAt, 0)).Seconds()
			if d < 0 {
				d = 0
			}
			tc.DurationSec = d
		}
		// Keep live polling payload lightweight (full tool results are preserved in the final turn)
		if len(tc.Result) > 2000 {
			tc.Result = tc.Result[:2000] + "\n... [live preview truncated]"
		}
		if len(tc.Arguments) > 0 {
			slimArgs := make(map[string]any, len(tc.Arguments))
			isWidget := tc.Name == "render_ui_widget"
			for k, v := range tc.Arguments {
				sv, ok := v.(string)
				if !ok {
					slimArgs[k] = v
					continue
				}
				// Preserve full HTML markup for render_ui_widget so the inline sandboxed iframe renders cleanly.
				if isWidget && (k == "html" || k == "content" || k == "markup") {
					const maxWidgetBytes = 200 * 1024
					if len(sv) > maxWidgetBytes {
						slimArgs[k] = sv[:maxWidgetBytes]
					} else {
						slimArgs[k] = sv
					}
					continue
				}
				if len(sv) > 1000 {
					slimArgs[k] = sv[:1000] + "... [truncated]"
				} else {
					slimArgs[k] = sv
				}
			}
			tc.Arguments = slimArgs
		}
		slimToolCalls[i] = tc
	}
	toolCalls = slimToolCalls
	if filesTouched == nil {
		filesTouched = make([]tools.FileTouch, 0)
	}
	if diffs == nil {
		diffs = make([]tools.FileDiff, 0)
	} else if len(diffs) > 0 {
		slimDiffs := make([]tools.FileDiff, len(diffs))
		for i, d := range diffs {
			if len(d.Diff) > 3000 {
				d.Diff = d.Diff[:3000] + "\n... [live diff truncated]"
			}
			slimDiffs[i] = d
		}
		diffs = slimDiffs
	}

	planningSteps := make([]map[string]any, 0, len(lt.PlanningSteps))
	stepCount := len(lt.PlanningSteps)
	for idx, st := range lt.PlanningSteps {
		cp := make(map[string]any, len(st)+1)
		for k, v := range st {
			if k == "detail" {
				// Keep detail only on the newest 2 steps during live polling and cap at 2KB
				if idx < stepCount-2 {
					continue
				}
				if sv, ok := v.(string); ok && len(sv) > 2000 {
					cp[k] = "... [earlier detail truncated]\n" + sv[len(sv)-2000:]
					continue
				}
			}
			cp[k] = v
		}
		if cp["status"] == "running" {
			if ms, ok := cp["started_ms"].(int64); ok && ms > 0 {
				d := float64(now.UnixMilli()-ms) / 1000.0
				if d < 0 {
					d = 0
				}
				cp["duration_s"] = d
			} else if sec, ok := cp["started_at"].(int64); ok && sec > 0 {
				d := now.Sub(time.Unix(sec, 0)).Seconds()
				if d < 0 {
					d = 0
				}
				cp["duration_s"] = d
			}
		}
		planningSteps = append(planningSteps, cp)
	}

	var serializedSubagents []map[string]any
	if lt.Subagents != nil {
		serializedSubagents = make([]map[string]any, 0, len(lt.Subagents))
		for _, sr := range lt.Subagents {
			serializedSubagents = append(serializedSubagents, serializeSubagentRun(sr))
		}
	} else {
		serializedSubagents = make([]map[string]any, 0)
	}

	var pendingAppr any
	if lt.PendingSubagentApproval != nil {
		pendingAppr = lt.PendingSubagentApproval
	}

	var pendingCmdAppr any
	if lt.PendingCommandApproval != nil {
		pendingCmdAppr = lt.PendingCommandApproval
	}

	var pendingQuestion any
	if lt.PendingQuestion != nil {
		pendingQuestion = lt.PendingQuestion
	}

	var pendingPlan any
	if lt.PendingPlan != nil {
		pendingPlan = lt.PendingPlan
	}

	elapsedS := now.Sub(lt.StartedAt).Seconds()
	agentMode := "Autonomous"
	if lt.AgentMode != "" {
		agentMode = lt.AgentMode
	} else {
		hm.mu.RLock()
		if hm.agentMode != "" {
			agentMode = hm.agentMode
		} else if hm.settings != nil && hm.settings.ConfirmCommands {
			agentMode = "Supervised"
		}
		hm.mu.RUnlock()
	}

	hm.mu.RLock()
	cavemanMode := hm.cavemanMode
	ponytailMode := hm.ponytailMode
	hm.mu.RUnlock()
	if lt.CavemanMode {
		cavemanMode = true
	}
	if lt.PonytailMode {
		ponytailMode = true
	}

	liveThinking := lt.Thinking
	if len(liveThinking) > 12000 {
		liveThinking = "... [earlier thinking preserved in final turn]\n" + liveThinking[len(liveThinking)-12000:]
	}

	return map[string]any{
		"status":                    "ok",
		"running":                   lt.Running,
		"conv_id":                   lt.ConvID,
		"agent_mode":                agentMode,
		"reasoning_effort":          lt.ReasoningEffort,
		"caveman_mode":              cavemanMode,
		"ponytail_mode":             ponytailMode,
		"started_at":                lt.StartedAt.Unix(),
		"elapsed_s":                 elapsedS,
		"thinking":                  liveThinking,
		"text":                      lt.Text,
		"planningSteps":             planningSteps,
		"planning_steps":            planningSteps,
		"toolCalls":                 toolCalls,
		"tool_calls":                toolCalls,
		"filesCreated":              filesTouched,
		"files_touched":             filesTouched,
		"diffs":                     diffs,
		"subagents":                 serializedSubagents,
		"pending_subagent_approval": pendingAppr,
		"pending_command_approval":  pendingCmdAppr,
		"pending_question":          pendingQuestion,
		"pending_plan":              pendingPlan,
		"plan_approved":             lt.PlanApproved,
		"aborted":                   lt.Aborted,
	}
}

// SetAgentMode switches the live and persistent agent mode between "Coding", "Chat", "Autonomous", "Supervised", "Plan", and "Duel".
// When switching to Coding, Autonomous, or Duel, any pending command approval or plan approval in the live turn is immediately approved and unblocked.
func (hm *HarnessManager) SetAgentMode(mode string) map[string]any {
	var normalized string
	m := strings.TrimSpace(mode)
	if strings.EqualFold(m, "chat") {
		normalized = "Chat"
	} else if strings.EqualFold(m, "coding") {
		normalized = "Coding"
	} else if strings.EqualFold(m, "supervised") {
		normalized = "Supervised"
	} else if strings.EqualFold(m, "plan") {
		normalized = "Plan"
	} else if strings.EqualFold(m, "duel") {
		normalized = "Duel"
	} else {
		normalized = "Autonomous"
	}

	hm.mu.Lock()
	hm.agentMode = normalized
	if hm.settings != nil {
		if normalized == "Supervised" {
			hm.settings.ConfirmCommands = true
			_ = config.SaveConfig(hm.settings)
		} else if normalized == "Autonomous" {
			hm.settings.ConfirmCommands = false
			_ = config.SaveConfig(hm.settings)
		}
	}
	confirmCmds := hm.settings != nil && hm.settings.ConfirmCommands
	hm.mu.Unlock()

	hm.liveMu.Lock()
	if hm.liveTurn != nil {
		hm.liveTurn.AgentMode = normalized
		if (normalized == "Autonomous" || normalized == "Coding" || normalized == "Duel") && hm.liveTurn.PendingCommandApproval != nil && hm.liveTurn.CommandApprovalCh != nil {
			select {
			case hm.liveTurn.CommandApprovalCh <- true:
			default:
			}
			hm.liveTurn.PendingCommandApproval = nil
		}
		if (normalized == "Autonomous" || normalized == "Coding" || normalized == "Duel") && hm.liveTurn.PendingPlan != nil && hm.liveTurn.PlanApprovalCh != nil {
			select {
			case hm.liveTurn.PlanApprovalCh <- map[string]any{"approved": true, "feedback": "Switched to " + normalized + " mode"}:
			default:
			}
			hm.liveTurn.PendingPlan = nil
			hm.liveTurn.PlanApproved = true
		}
	}
	hm.liveMu.Unlock()

	return map[string]any{
		"status":           "ok",
		"agent_mode":       normalized,
		"confirm_commands": confirmCmds,
	}
}

// AbortTurn cancels and flags any in-progress agent turn.
func (hm *HarnessManager) AbortTurn() map[string]any {
	hm.liveMu.Lock()
	defer hm.liveMu.Unlock()

	lt := hm.liveTurn
	if lt != nil && lt.Running {
		lt.Running = false
		lt.Aborted = true
		if lt.CancelFunc != nil {
			lt.CancelFunc()
		}
		if lt.SubagentApprovalCh != nil {
			select {
			case lt.SubagentApprovalCh <- nil:
			default:
			}
			lt.SubagentApprovalCh = nil
			lt.PendingSubagentApproval = nil
		}
		if lt.CommandApprovalCh != nil {
			select {
			case lt.CommandApprovalCh <- false:
			default:
			}
			lt.CommandApprovalCh = nil
			lt.PendingCommandApproval = nil
		}
		if lt.QuestionAnswerCh != nil {
			select {
			case lt.QuestionAnswerCh <- "":
			default:
			}
			lt.QuestionAnswerCh = nil
			lt.PendingQuestion = nil
		}
		if lt.PlanApprovalCh != nil {
			select {
			case lt.PlanApprovalCh <- nil:
			default:
			}
			lt.PlanApprovalCh = nil
			lt.PendingPlan = nil
		}
		for _, sr := range lt.Subagents {
			sr.mu.Lock()
			if sr.CancelFunc != nil {
				sr.CancelFunc()
			}
			if sr.Status == "running" {
				sr.Status = "aborted"
				sr.CurrentAction = "Aborted"
				if !sr.startedTime.IsZero() {
					sr.ElapsedSec = time.Since(sr.startedTime).Seconds()
				}
			}
			sr.mu.Unlock()
		}

		hm.subagentsMu.RLock()
		for _, sr := range hm.subagentRuns {
			if sr != nil {
				sr.mu.Lock()
				if sr.Status == "running" {
					if sr.CancelFunc != nil {
						sr.CancelFunc()
					}
					sr.Status = "aborted"
					sr.CurrentAction = "Aborted"
					if !sr.startedTime.IsZero() {
						sr.ElapsedSec = time.Since(sr.startedTime).Seconds()
					}
				}
				sr.mu.Unlock()
			}
		}
		hm.subagentsMu.RUnlock()

		return map[string]any{
			"status":  "ok",
			"aborted": true,
		}
	}

	return map[string]any{
		"status":  "ok",
		"aborted": false,
	}
}

// SetLiveTurnForTest sets liveTurn for testing purposes.
func (hm *HarnessManager) SetLiveTurnForTest(lt *LiveTurn) {
	hm.liveMu.Lock()
	defer hm.liveMu.Unlock()
	hm.liveTurn = lt
}
