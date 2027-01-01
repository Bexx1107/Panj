package agent

import (
	"context"
	"fmt"

	"panj-daemon/internal/llm"
)

func (st *turnRunState) buildChatOptions(messages []llm.Message, maxTokens int, effort string) llm.ChatOptions {
	s := st.hm.settings
	return llm.ChatOptions{
		Model:                 st.model,
		Provider:              st.provider,
		SystemPrompt:          st.systemPrompt,
		Messages:              messages,
		Tools:                 st.toolDefs,
		TimeoutSec:            s.LLMTimeout,
		ContextWindowOverride: st.ctxOverride,
		MaxTokens:             maxTokens,
		ReasoningEffort:       effort,
		Temperature:           s.Temperature,
		TopP:                  s.TopP,
		ThinkOpenTag:          s.ReasoningOpenTag,
		ThinkCloseTag:         s.ReasoningCloseTag,
		OllamaBaseURL:         s.OllamaBaseURL,
		OllamaAPIBaseURL:      s.OllamaAPIBaseURL,
		APIKeys:               st.hm.getAPIKeysSnapshot(),
		BaseURLs: map[string]string{
			"ollama":     s.OllamaBaseURL,
			"ollama-api": s.OllamaAPIBaseURL,
			"llamacpp":   s.LlamaCppBaseURL,
			"lmstudio":   s.LMStudioBaseURL,
			"openai":     s.OpenAIBaseURL,
			"kimi":       s.KimiBaseURL,
			"qwen":       s.QwenBaseURL,
		},
	}
}

func (st *turnRunState) maybePreTurnAutoCompact(convPtr *map[string]any) {
	if !st.enableCompaction {
		return
	}
	hm := st.hm
	hm.mu.RLock()
	cTurns, _ := (*convPtr)["turns"].([]any)
	cCompactedUpTo := getInt(*convPtr, "compacted_up_to")
	cCompactedTurnCount := getInt(*convPtr, "compacted_turn_count")
	if cCompactedTurnCount < 0 {
		cCompactedTurnCount = 0
	}
	uncompactedNow := len(cTurns) - cCompactedUpTo
	latestPostPrompt := 0
	for idx := cCompactedTurnCount; idx < len(cTurns); idx++ {
		if tm, ok := cTurns[idx].(map[string]any); ok {
			if lp := getInt(tm, "last_prompt_tokens"); lp > 0 {
				latestPostPrompt = lp
			}
		}
	}
	hm.mu.RUnlock()

	if uncompactedNow <= 3 {
		return
	}
	estInitial := estimateMessagesTokens(st.systemPrompt, st.messages)
	if latestPostPrompt > estInitial {
		estInitial = latestPostPrompt
	}
	if estInitial < st.autoCompactTokens {
		return
	}
	if _, cErr := hm.CompactConversation(st.convID); cErr != nil {
		return
	}

	hm.mu.RLock()
	if refreshed := hm.findConversationLocked(st.convID); refreshed != nil {
		*convPtr = refreshed
	}
	hm.mu.RUnlock()

	st.messages = buildConversationHistoryMessages(*convPtr, st.effectivePrompt, st.llmImages, !st.useXMLToolHistory)
	afterEst := estimateMessagesTokens(st.systemPrompt, st.messages)
	hm.liveMu.Lock()
	st.live.PlanningSteps = append(st.live.PlanningSteps, map[string]any{
		"id":     "step_precompact_" + generateID(6),
		"type":   "compaction",
		"text":   fmt.Sprintf("Samodejno strnjen starejši pogovor (~%dk → ~%dk žetonov)", estInitial/1000, afterEst/1000),
		"status": "completed",
	})
	hm.liveMu.Unlock()
}

func (st *turnRunState) prepareIterationContext(turnCtx context.Context) int {
	hm := st.hm

	// Refresh active tool surface if deferred tools were unlocked via tool_search
	if !st.isChatMode && !st.isFreehandMode && !st.isCvetkaModel && len(st.executor.UnlockedDeferredTools) > 0 {
		st.toolDefs = buildActiveToolDefinitions(st.turnMode, st.effectivePrompt, len(st.llmImages) > 0, st.executor.UnlockedDeferredTools, st.mcpTools, st.disabledTools)
	}

	modelLimit, _ := hm.ResolveModelContextLimit(st.provider, st.model, st.ctxOverride)
	if modelLimit <= 0 {
		modelLimit = 200000
	}
	st.autoCompactTokens, st.stage1Chars, st.stage2Chars = computeCompactionBudgetsForLimit(st.model, modelLimit, st.ctxOverride)

	if st.enableCompaction {
		compactMessagesSmartlyWithThresholds(st.messages, st.stage1Chars, st.stage2Chars)

		estTokens := estimateMessagesTokens(st.systemPrompt, st.messages)
		if st.lastPromptTokens > estTokens {
			estTokens = st.lastPromptTokens
		}
		if estTokens >= st.autoCompactTokens && len(st.messages) > 4 && st.autoCompactsThisTurn < 3 {
			compactBaseOpts := st.buildChatOptions(st.messages, 1800, "low")
			compacted, summaryUsed, beforeTok, afterTok := compactLiveLoopMessages(turnCtx, compactBaseOpts, st.messages, st.systemPrompt, false)
			if summaryUsed {
				st.messages = compacted
				st.autoCompactsThisTurn++
				st.lastPromptTokens = 0
				hm.liveMu.Lock()
				st.live.PlanningSteps = append(st.live.PlanningSteps, map[string]any{
					"id":     "step_compact_" + generateID(6),
					"type":   "compaction",
					"text":   fmt.Sprintf("Auto-compacted context (~%dk → ~%dk tokens, limit budget %dk)", beforeTok/1000, afterTok/1000, st.autoCompactTokens/1000),
					"status": "completed",
				})
				hm.liveMu.Unlock()
			}
		}
	}

	// Hard pre-flight safety ceiling: even on turn 1-2 (few messages), never allow a giant
	// tool output or attachment to exceed 80% of the model's context limit.
	if trimmed, beforeTok, afterTok := enforceHardContextBudget(st.systemPrompt, st.messages, int(float64(modelLimit)*0.80)); trimmed {
		hm.liveMu.Lock()
		st.live.PlanningSteps = append(st.live.PlanningSteps, map[string]any{
			"id":     "step_hardcap_" + generateID(6),
			"type":   "compaction",
			"text":   fmt.Sprintf("Trimmed oversized tool/context payload (~%dk → ~%dk tokens) to stay within model limit", beforeTok/1000, afterTok/1000),
			"status": "completed",
		})
		hm.liveMu.Unlock()
	}

	return modelLimit
}
