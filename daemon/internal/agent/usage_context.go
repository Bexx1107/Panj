package agent

import (
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"sync"

	"panj-daemon/internal/memory"
	"panj-daemon/internal/tools"
)

var (
	cachedCoreToolsTokensOnce sync.Once
	cachedCoreToolsTokens     int
	cachedChatToolsTokensOnce sync.Once
	cachedChatToolsTokens     int
)

func coreToolsSchemaTokens() int {
	cachedCoreToolsTokensOnce.Do(func() {
		if b, err := json.Marshal(tools.CoreToolDefinitions()); err == nil {
			cachedCoreToolsTokens = len(b) / 4
		}
		if cachedCoreToolsTokens <= 0 {
			cachedCoreToolsTokens = 1850
		}
	})
	return cachedCoreToolsTokens
}

func chatToolsSchemaTokens() int {
	cachedChatToolsTokensOnce.Do(func() {
		if b, err := json.Marshal(buildActiveToolDefinitions("Chat", "", false, nil, nil, nil)); err == nil {
			cachedChatToolsTokens = len(b) / 4
		}
		if cachedChatToolsTokens <= 0 {
			cachedChatToolsTokens = 950
		}
	})
	return cachedChatToolsTokens
}

// GetContextUsage analyzes context window capacity and current breakdown.
func (hm *HarnessManager) GetContextUsage(convID string) map[string]any {
	return hm.GetContextUsageWithModel(convID, "")
}

// GetContextUsageWithModel analyzes context window capacity with an optional active model override.
func (hm *HarnessManager) GetContextUsageWithModel(convID string, modelOverride string) map[string]any {
	hm.mu.Lock()
	targetConvID := strings.TrimSpace(convID)
	if targetConvID == "" {
		if actID, ok := hm.state["active_conversation_id"].(string); ok {
			targetConvID = actID
		}
	}

	convs, _ := hm.state["conversations"].([]any)
	var targetConv map[string]any
	for _, c := range convs {
		if cm, ok := c.(map[string]any); ok && cm["id"] == targetConvID {
			targetConv = cm
			break
		}
	}
	if targetConv == nil && len(convs) > 0 && strings.TrimSpace(convID) == "" {
		if first, ok := convs[0].(map[string]any); ok {
			targetConv = first
			targetConvID = fmt.Sprint(first["id"])
		}
	}

	resolveLatestConvModel := func(cm map[string]any) string {
		if cm == nil {
			return ""
		}
		if turns, ok := cm["turns"].([]any); ok {
			for i := len(turns) - 1; i >= 0; i-- {
				if tm, ok := turns[i].(map[string]any); ok {
					m := strings.TrimSpace(fmt.Sprint(tm["model"]))
					if m != "" && m != "<nil>" && m != "system" {
						return m
					}
				}
			}
		}
		m := strings.TrimSpace(fmt.Sprint(cm["model"]))
		if m != "" && m != "<nil>" {
			return m
		}
		return ""
	}

	modelName := strings.TrimSpace(modelOverride)
	if modelName != "" && targetConv != nil {
		targetConv["model"] = modelName
	}
	wsPath := ""
	if targetConv != nil {
		if modelName == "" {
			// Prefer explicit conv["model"] if updated, or latest turn model
			cmModel := strings.TrimSpace(fmt.Sprint(targetConv["model"]))
			latestTurnModel := resolveLatestConvModel(targetConv)
			if latestTurnModel != "" && cmModel != latestTurnModel {
				// Update stale conv["model"] to match latest turn if user didn't override
				modelName = latestTurnModel
				targetConv["model"] = latestTurnModel
			} else {
				modelName = cmModel
			}
		}
		wsPath = fmt.Sprint(targetConv["workspace"])
	}
	provider := ""
	override := 0
	if hm.settings != nil {
		provider = strings.TrimSpace(hm.settings.Provider)
		override = hm.settings.ContextWindowOverride
		if modelName == "" || modelName == "<nil>" {
			modelName = strings.TrimSpace(hm.settings.Model)
		}
	}
	if modelName == "" || modelName == "<nil>" {
		modelName = "claude-sonnet-3-5"
	}
	if wsPath == "" || wsPath == "<nil>" {
		if actWS, ok := hm.state["active_workspace"].(string); ok {
			wsPath = actWS
		}
	}
	hm.mu.Unlock()

	// Probe live server outside hm.mu lock so slow/offline local endpoints never stall state locks.
	limit, limitSource := hm.ResolveModelContextLimit(provider, modelName, override)
	if limit <= 0 {
		limit = 32768
	}

	// Real system prompt & tool schemas size for the active mode/model
	isChatMode := wsPath == "" || wsPath == "__quick__" ||
		strings.HasSuffix(strings.ToLower(strings.ReplaceAll(wsPath, "\\", "/")), "/quick-chat")
	isCvetka := strings.Contains(strings.ToLower(modelName), "cvetka")
	sysPrompt := buildTurnSystemPrompt(hm, turnPromptParams{
		wsPath:        wsPath,
		model:         modelName,
		provider:      provider,
		isChatMode:    isChatMode,
		isCvetkaModel: isCvetka,
	})
	systemPromptTokens := len(sysPrompt) / 4
	if systemPromptTokens < 1 {
		systemPromptTokens = 1
	}
	toolsTokens := 0
	if isChatMode {
		if !isCvetka {
			toolsTokens = chatToolsSchemaTokens()
		}
	} else {
		toolsTokens = coreToolsSchemaTokens()
	}
	memoryTokens := len(memory.FormatForSystemPrompt(wsPath, 12)) / 4

	extractTurnToolTokens := func(tm map[string]any) int {
		var tok int
		tcs, ok := tm["tool_calls"].([]any)
		if !ok {
			tcs, _ = tm["toolCalls"].([]any)
		}
		for _, tc := range tcs {
			if b, err := json.Marshal(tc); err == nil {
				tok += len(b) / 4
			}
		}
		return tok
	}

	hm.mu.RLock()
	convs, _ = hm.state["conversations"].([]any)
	targetConv = nil
	for _, c := range convs {
		if cm, ok := c.(map[string]any); ok && cm["id"] == targetConvID {
			targetConv = cm
			break
		}
	}

	var historyUserTokens, historyAgentTokens, historyToolsTokens int
	var latestLastPrompt, latestOutTokens int
	if targetConv != nil {
		compactedUpTo := getInt(targetConv, "compacted_up_to")
		compactedTurnCount := getInt(targetConv, "compacted_turn_count")
		if compactedTurnCount < 0 {
			compactedTurnCount = 0
		}
		if turns, ok := targetConv["turns"].([]any); ok {
			if compactedUpTo < 0 {
				compactedUpTo = 0
			}
			if compactedUpTo > len(turns) {
				compactedUpTo = len(turns)
			}
			if compactedUpTo > 0 {
				if summary, _ := targetConv["compacted_summary"].(string); summary != "" {
					historyAgentTokens += len(summary) / 4
				}
			}
			for idx := compactedUpTo; idx < len(turns); idx++ {
				tm, ok := turns[idx].(map[string]any)
				if !ok {
					continue
				}
				role := fmt.Sprint(tm["role"])
				text := fmt.Sprint(tm["text"])
				thinking := fmt.Sprint(tm["thinking"])

				if role == "user" {
					historyUserTokens += len(text) / 4
				} else {
					historyAgentTokens += (len(text) + len(thinking)) / 4
					historyToolsTokens += extractTurnToolTokens(tm)
					if idx >= compactedTurnCount {
						if lp := getInt(tm, "last_prompt_tokens"); lp > 0 {
							latestLastPrompt = lp
							latestOutTokens = getInt(tm, "tokens_out")
						}
					}
				}
			}
		}
	}

	baseSysPlusTools := systemPromptTokens + toolsTokens
	totalActiveContext := baseSysPlusTools + memoryTokens + historyUserTokens + historyAgentTokens + historyToolsTokens
	measured := false
	if latestLastPrompt > 0 {
		measuredTotal := latestLastPrompt + latestOutTokens
		totalActiveContext = measuredTotal
		measured = true
		fixedSys := systemPromptTokens + toolsTokens + memoryTokens
		if measuredTotal < fixedSys {
			historyUserTokens = 0
			historyAgentTokens = 0
			historyToolsTokens = 0
			if systemPromptTokens > measuredTotal {
				systemPromptTokens = measuredTotal
			}
			remAfterSys := measuredTotal - systemPromptTokens
			if memoryTokens > remAfterSys {
				memoryTokens = remAfterSys
			}
			toolsTokens = remAfterSys - memoryTokens
			if toolsTokens < 0 {
				toolsTokens = 0
			}
		} else {
			remaining := measuredTotal - fixedSys
			if historyToolsTokens > remaining {
				historyToolsTokens = remaining
				historyUserTokens = 0
				historyAgentTokens = 0
			} else {
				remNonTools := remaining - historyToolsTokens
				if historyUserTokens > remNonTools {
					historyUserTokens = remNonTools
					historyAgentTokens = 0
				} else {
					historyAgentTokens = remNonTools - historyUserTokens
				}
			}
		}
	}
	usagePercent := (float64(totalActiveContext) / float64(limit)) * 100.0

	// Sessions list
	var sessionsList []map[string]any
	for _, c := range convs {
		cm, ok := c.(map[string]any)
		if !ok {
			continue
		}
		cID := fmt.Sprint(cm["id"])
		cTitle := fmt.Sprint(cm["title"])
		if strings.Contains(cTitle, "TestContextUsage_Analysis") {
			continue
		}
		cWS := fmt.Sprint(cm["workspace"])
		cModel := resolveLatestConvModel(cm)
		if cID == targetConvID && modelName != "" {
			cModel = modelName
		}
		if cModel == "" || cModel == "<nil>" {
			cModel = modelName
		}
		cLimit := GetModelContextLimit(cModel, override)
		if cID == targetConvID {
			cLimit = limit
		}

		var cUser, cAgent, cTools int
		var turnsCount int
		cCompactedUpTo := getInt(cm, "compacted_up_to")
		if turns, ok := cm["turns"].([]any); ok {
			turnsCount = len(turns)
			if cCompactedUpTo < 0 {
				cCompactedUpTo = 0
			}
			if cCompactedUpTo > len(turns) {
				cCompactedUpTo = len(turns)
			}
			if cCompactedUpTo > 0 {
				if summary, _ := cm["compacted_summary"].(string); summary != "" {
					cAgent += len(summary) / 4
				}
			}
			for idx := cCompactedUpTo; idx < len(turns); idx++ {
				tm, ok := turns[idx].(map[string]any)
				if !ok {
					continue
				}
				r := fmt.Sprint(tm["role"])
				txt := fmt.Sprint(tm["text"])
				th := fmt.Sprint(tm["thinking"])
				if r == "user" {
					cUser += len(txt) / 4
				} else {
					cAgent += (len(txt) + len(th)) / 4
					cTools += extractTurnToolTokens(tm)
				}
			}
		}
		cMem := len(memory.FormatForSystemPrompt(cWS, 12)) / 4
		cTotal := baseSysPlusTools + cMem + cUser + cAgent + cTools
		cPercent := (float64(cTotal) / float64(cLimit)) * 100.0

		sessionsList = append(sessionsList, map[string]any{
			"id":                   cID,
			"conv_id":              cID,
			"title":                cTitle,
			"workspace":            cWS,
			"model":                cModel,
			"turns_count":          turnsCount,
			"context_tokens":       cTotal,
			"total_context_tokens": cTotal,
			"context_limit":        cLimit,
			"pct":                  math.Round(cPercent*10) / 10,
			"usage_percent":        math.Round(cPercent*10) / 10,
			"updated_at":           cm["updated_at"],
		})
	}
	hm.mu.RUnlock()

	var sb strings.Builder
	sb.WriteString("# Context Window Analysis\n\n")
	sb.WriteString("### Active Session Context Breakdown\n")
	sb.WriteString(fmt.Sprintf("- System Prompt and Repo Map: %s tokens\n", formatNumber(systemPromptTokens)))
	sb.WriteString(fmt.Sprintf("- Tool Schemas: %s tokens\n", formatNumber(toolsTokens)))
	sb.WriteString(fmt.Sprintf("- Cross-Session Memory: %s tokens\n", formatNumber(memoryTokens)))
	sb.WriteString(fmt.Sprintf("- User History: %s tokens\n", formatNumber(historyUserTokens)))
	sb.WriteString(fmt.Sprintf("- Agent Thinking and Responses: %s tokens\n", formatNumber(historyAgentTokens)))
	sb.WriteString(fmt.Sprintf("- Tool Execution History: %s tokens\n", formatNumber(historyToolsTokens)))
	sb.WriteString(fmt.Sprintf("- Total Active Context: %s / %s tokens (%.1f%%)\n\n",
		formatNumber(totalActiveContext), formatNumber(limit), usagePercent))

	if len(sessionsList) > 0 {
		sb.WriteString("### Context Usage Across Sessions\n")
		sb.WriteString("| Conversation | Workspace | Model | Turns | Used Context | Limit | Usage % |\n")
		sb.WriteString("|---|---|---|---|---|---|---|\n")
		for _, s := range sessionsList {
			wsName := filepath.Base(fmt.Sprint(s["workspace"]))
			if wsName == "" || wsName == "." {
				wsName = "Default"
			}
			title := fmt.Sprint(s["title"])
			if len(title) > 28 {
				title = title[:25] + "..."
			}
			sb.WriteString(fmt.Sprintf("| %s | %s | `%s` | %d | %s | %s | %.1f%% |\n",
				title, wsName, s["model"], s["turns_count"],
				formatNumber(s["total_context_tokens"].(int)),
				formatNumber(s["context_limit"].(int)),
				s["usage_percent"].(float64)))
		}
	}

	return map[string]any{
		"conv_id":              targetConvID,
		"model":                modelName,
		"workspace":            wsPath,
		"system_prompt_tokens": systemPromptTokens,
		"tools_tokens":         toolsTokens,
		"memory_tokens":        memoryTokens,
		"history_user_tokens":  historyUserTokens,
		"history_agent_tokens": historyAgentTokens,
		"history_tools_tokens": historyToolsTokens,
		"components": map[string]any{
			"system_prompt":   systemPromptTokens,
			"tool_schemas":    toolsTokens,
			"memory":          memoryTokens,
			"user_prompts":    historyUserTokens,
			"agent_responses": historyAgentTokens,
			"tool_outputs":    historyToolsTokens,
		},
		"total_context_tokens": totalActiveContext,
		"context_limit":        limit,
		"context_limit_source": limitSource,
		"measured":             measured,
		"percentage":           math.Round(usagePercent*10) / 10,
		"usage_percent":        math.Round(usagePercent*10) / 10,
		"sessions":             sessionsList,
		"markdown_report":      sb.String(),
	}
}
