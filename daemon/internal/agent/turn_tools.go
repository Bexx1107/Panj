package agent

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"panj-daemon/internal/llm"
	"panj-daemon/internal/tools"
)

func (st *turnRunState) executeTurnToolBatch(turnCtx context.Context, iter int, res *llm.ChatResult) {
	hm := st.hm
	live := st.live
	executor := st.executor

	// Normalize tool call names & coerce/repair arguments before recording or executing
	for i := range res.ToolCalls {
		if normName, normArgs, normErr := tools.NormalizeToolCall(res.ToolCalls[i].Name, res.ToolCalls[i].Arguments); normErr == nil {
			res.ToolCalls[i].Name = normName
			res.ToolCalls[i].Arguments = normArgs
		}
	}

	st.messages = append(st.messages, llm.Message{
		Role:             "assistant",
		Content:          res.Content,
		Thinking:         res.Thinking,
		ToolCalls:        res.ToolCalls,
		ThoughtSignature: res.ThoughtSignature,
		RawParts:         res.RawParts,
	})
	st.consecutiveTextNudges = 0

	for _, tc := range res.ToolCalls {
		if turnCtx.Err() != nil || live.Aborted {
			break
		}

		hm.liveMu.RLock()
		currentlySupervised := strings.EqualFold(live.AgentMode, "Supervised")
		hm.liveMu.RUnlock()

		toolStart := time.Now()
		stepTitle := formatToolStepTitle(tc.Name, tc.Arguments)
		prevDiffCount := len(executor.Diffs)

		hm.liveMu.Lock()
		live.PlanningSteps = append(live.PlanningSteps, map[string]any{
			"id":         "step_tool_" + generateID(6),
			"type":       "tool",
			"tool":       tc.Name,
			"text":       stepTitle,
			"status":     "running",
			"started_at": toolStart.Unix(),
			"started_ms": toolStart.UnixMilli(),
		})
		toolStepIdx := len(live.PlanningSteps) - 1
		hm.liveMu.Unlock()

		var toolResult string
		var success bool

		hm.liveMu.RLock()
		currentlyPlanMode := strings.EqualFold(live.AgentMode, "Plan")
		planApproved := live.PlanApproved
		hm.liveMu.RUnlock()

		isScratch := tc.Name == "write_file" && isScratchWritePath(tc.Arguments)

		if currentlyPlanMode && !planApproved && (tc.Name == "edit_file" || (tc.Name == "write_file" && !isScratch)) {
			idx := executor.BeginToolCall(tc.Name, tc.Arguments)
			toolResult = "Plan Mode Gate: Modifying project source files is locked in Plan Mode until a formal implementation plan is proposed and approved by the user. (Note: You may freely write temporary diagnostic scripts under scratch/ or .tmp/ if needed to investigate). Please inspect the code with read_file/grep_search, ask questions with ask_question if needed, and call propose_plan to present your plan to the user for approval first."
			success = false
			executor.CompleteToolCall(idx, toolResult, false)
			toolDur := time.Since(toolStart).Seconds()
			hm.liveMu.Lock()
			if toolStepIdx >= 0 && toolStepIdx < len(live.PlanningSteps) {
				live.PlanningSteps[toolStepIdx]["status"] = "error"
				live.PlanningSteps[toolStepIdx]["text"] = stepTitle + " (locked in Plan mode)"
				live.PlanningSteps[toolStepIdx]["duration_s"] = toolDur
			}
			hm.liveMu.Unlock()
			st.messages = append(st.messages, llm.Message{
				Role:       "tool",
				ToolCallID: tc.ID,
				ToolName:   tc.Name,
				Content:    toolResult,
			})
			continue
		}

		if st.disabledTools[tc.Name] {
			idx := executor.BeginToolCall(tc.Name, tc.Arguments)
			toolResult = fmt.Sprintf("Tool '%s' is disabled in Active Tools and cannot be executed.", tc.Name)
			success = false
			executor.CompleteToolCall(idx, toolResult, false)
		} else if tc.Name == "invoke_subagent" {
			cancelled := false
			toolResult, success, cancelled = st.runInvokeSubagentTool(turnCtx, tc, toolStart, stepTitle, toolStepIdx)
			if cancelled {
				st.messages = append(st.messages, llm.Message{
					Role:       "tool",
					ToolCallID: tc.ID,
					ToolName:   tc.Name,
					Content:    toolResult,
				})
				continue
			}
		} else if currentlySupervised && tc.Name == "run_command" {
			toolResult, success = st.runSupervisedCommandTool(turnCtx, tc)
		} else if tc.Name == "ask_question" {
			toolResult, success = st.runAskQuestionTool(turnCtx, tc)
		} else if tc.Name == "propose_plan" {
			toolResult, success = st.runProposePlanTool(turnCtx, tc)
		} else if tc.Name == "compact_context" {
			toolResult, success = st.runSelfCompactTool(turnCtx, tc)
		} else if strings.HasPrefix(tc.Name, "mcp_") && tc.Name != "mcp_status" {
			idx := executor.BeginToolCall(tc.Name, tc.Arguments)
			mcpRes, mcpErr := st.mcpMgr.CallTool(tc.Name, tc.Arguments)
			if mcpErr != nil {
				toolResult = fmt.Sprintf("Error: %v", mcpErr)
				success = false
			} else {
				toolResult = mcpRes
				success = true
			}
			executor.CompleteToolCall(idx, toolResult, success)
		} else {
			toolResult, success = executor.Execute(turnCtx, tc.Name, tc.Arguments)
		}

		toolDur := time.Since(toolStart).Seconds()
		updateRepeatToolState(tc.Name, tc.Arguments, &st.lastToolKey, &st.sameToolCount)

		if !success {
			st.failStreak++
		} else {
			st.failStreak = 0
		}

		if reminder := formatRepeatToolReminder(tc.Name, st.sameToolCount, st.failStreak); reminder != "" {
			toolResult += reminder
		}
		if st.failStreak >= 4 && len(executor.Snapshots) > 0 {
			toolResult += "\n\n<trajectory_pivot_recovery>\n[Pass@k Trajectory Pivot Advisory]\nYou have encountered 4+ consecutive tool/verification failures. Stop applying incremental guesses to a failing hypothesis. Re-read the target file around the modified lines, check `git_diff` to see if earlier edits introduced a regression, and pivot to a clean, well-verified implementation strategy.\n</trajectory_pivot_recovery>"
		}

		remainingSteps := st.maxIter - (iter + 1)
		if remainingSteps <= 5 && remainingSteps > 0 {
			toolResult += fmt.Sprintf("\n\n<budget_warning>\n[Execution Budget Alert — %d step(s) remaining out of %d]\nYou are approaching your step budget limit. Cease exploratory commands or unnecessary trials. Immediately finalize your code changes, delete any temporary test/scratch scripts to keep the workspace clean, run a final syntax/build check, and formulate your final response.\n</budget_warning>", remainingSteps, st.maxIter)
		}

		toolStatus := "completed"
		if !success {
			toolStatus = "error"
		}
		completedTitle := stepTitle
		if (tc.Name == "write_file" || tc.Name == "edit_file") && len(executor.Diffs) > prevDiffCount {
			lastDiff := executor.Diffs[len(executor.Diffs)-1]
			completedTitle = fmt.Sprintf("%s (+%d -%d)", stepTitle, lastDiff.Additions, lastDiff.Deletions)
		}
		resultSnippet := truncateStr(strings.TrimSpace(toolResult), 400)

		hm.liveMu.Lock()
		if toolStepIdx >= 0 && toolStepIdx < len(live.PlanningSteps) {
			live.PlanningSteps[toolStepIdx]["status"] = toolStatus
			live.PlanningSteps[toolStepIdx]["text"] = completedTitle
			live.PlanningSteps[toolStepIdx]["duration_s"] = toolDur
			if resultSnippet != "" {
				live.PlanningSteps[toolStepIdx]["detail"] = resultSnippet
			}
		}
		hm.liveMu.Unlock()

		st.messages = append(st.messages, llm.Message{
			Role:       "tool",
			ToolCallID: tc.ID,
			ToolName:   tc.Name,
			Content:    toolResult,
		})
	}

	// Live Resource Meter (appended to the last tool result of the batch — never mutates systemPrompt/KV prefix cache)
	if len(res.ToolCalls) > 0 && len(st.messages) > 0 && st.messages[len(st.messages)-1].Role == "tool" {
		curCtxTok := estimateMessagesTokens(st.systemPrompt, st.messages)
		if st.lastPromptTokens > curCtxTok {
			curCtxTok = st.lastPromptTokens
		}
		curModelLimit, _ := hm.ResolveModelContextLimit(st.provider, st.model, st.ctxOverride)
		curCostUSD, _, _, _ := EstimateModelCostWithCacheUSD(st.model, st.provider, st.totalTokensIn, st.totalTokensOut, st.totalCacheReadTokens, st.totalCacheWriteTokens)
		elapsedSec := int(time.Since(live.StartedAt).Seconds())
		st.messages[len(st.messages)-1].Content += "\n\n" + formatLiveResourceMeter(curCtxTok, curModelLimit, st.autoCompactTokens, curCostUSD, elapsedSec, iter+1, st.maxIter)
	}

	if msg, ok := drainVisionAttachmentMessage(executor); ok {
		st.messages = append(st.messages, msg)
	}
}

func (st *turnRunState) runInvokeSubagentTool(turnCtx context.Context, tc llm.ToolCall, toolStart time.Time, stepTitle string, toolStepIdx int) (string, bool, bool) {
	hm := st.hm
	live := st.live
	executor := st.executor

	idx := executor.BeginToolCall(tc.Name, tc.Arguments)
	var specs []map[string]any
	if rawSub, ok := tc.Arguments["subagents"].([]any); ok {
		for _, item := range rawSub {
			if m, ok := item.(map[string]any); ok {
				specs = append(specs, m)
			}
		}
	} else if rawSubMap, ok := tc.Arguments["subagents"].([]map[string]any); ok {
		specs = rawSubMap
	}

	askUser, _ := tc.Arguments["ask_user"].(bool)
	if !askUser && fmt.Sprint(tc.Arguments["ask_user"]) == "true" {
		askUser = true
	}
	if askUser || (hm.settings != nil && (hm.settings.AskBeforeSubagentSpawn || hm.settings.SubagentModel == "ask")) {
		for _, spec := range specs {
			m := strings.TrimSpace(fmt.Sprint(spec["model"]))
			if m == "" || m == "<nil>" || m == "inherit" {
				if hm.settings.SubagentModel != "" && hm.settings.SubagentModel != "inherit" && hm.settings.SubagentModel != "ask" {
					spec["model"] = hm.settings.SubagentModel
				} else {
					spec["model"] = st.model
				}
			}
		}

		apprCh := make(chan []map[string]any, 1)
		hm.liveMu.Lock()
		live.PendingSubagentApproval = &PendingSubagentApproval{
			ID:           "appr_" + generateID(6),
			Specs:        specs,
			DefaultModel: st.model,
			CreatedAt:    time.Now().Unix(),
		}
		live.SubagentApprovalCh = apprCh
		hm.liveMu.Unlock()

		var approvedSpecs []map[string]any
		var approvalCancelled bool
		select {
		case approvedSpecs = <-apprCh:
			if approvedSpecs == nil {
				approvalCancelled = true
			}
		case <-turnCtx.Done():
			approvalCancelled = true
		}

		hm.liveMu.Lock()
		live.PendingSubagentApproval = nil
		live.SubagentApprovalCh = nil
		hm.liveMu.Unlock()

		if approvalCancelled {
			toolResult := "Subagent spawn cancelled by user."
			executor.CompleteToolCall(idx, toolResult, false)
			toolDur := time.Since(toolStart).Seconds()
			hm.liveMu.Lock()
			if toolStepIdx >= 0 && toolStepIdx < len(live.PlanningSteps) {
				live.PlanningSteps[toolStepIdx]["status"] = "error"
				live.PlanningSteps[toolStepIdx]["text"] = stepTitle + " (cancelled)"
				live.PlanningSteps[toolStepIdx]["duration_s"] = toolDur
			}
			hm.liveMu.Unlock()
			return toolResult, false, true
		}
		specs = approvedSpecs
	}

	runs := hm.SpawnSubagents(turnCtx, st.convID, st.wsPath, specs, true)
	for _, r := range runs {
		r.mu.RLock()
		executor.FilesTouched = append(executor.FilesTouched, r.FilesTouched...)
		executor.Diffs = append(executor.Diffs, r.Diffs...)
		if r.Executor != nil {
			executor.MergeSnapshots(r.Executor.Snapshots)
		}
		r.mu.RUnlock()
	}

	var rep strings.Builder
	for _, r := range runs {
		r.mu.RLock()
		rep.WriteString(fmt.Sprintf("### Subagent Report: %s (%s)\nStatus: %s\n%s\n\n", r.Role, r.TypeName, r.Status, r.Result))
		r.mu.RUnlock()
	}
	toolResult := strings.TrimSpace(rep.String())
	executor.CompleteToolCall(idx, toolResult, true)
	return toolResult, true, false
}

func (st *turnRunState) runSupervisedCommandTool(turnCtx context.Context, tc llm.ToolCall) (string, bool) {
	hm := st.hm
	live := st.live
	executor := st.executor

	cmdStr := fmt.Sprint(tc.Arguments["command"])
	cmdCh := make(chan bool, 1)

	hm.liveMu.Lock()
	live.PendingCommandApproval = &PendingCommandApproval{
		ID:        "cmd_" + generateID(6),
		ToolName:  tc.Name,
		Command:   cmdStr,
		Arguments: tc.Arguments,
		Workspace: st.wsPath,
		CreatedAt: time.Now().Unix(),
	}
	live.CommandApprovalCh = cmdCh
	hm.liveMu.Unlock()

	var approved bool
	select {
	case approved = <-cmdCh:
	case <-turnCtx.Done():
		approved = false
	}

	hm.liveMu.Lock()
	live.PendingCommandApproval = nil
	live.CommandApprovalCh = nil
	hm.liveMu.Unlock()

	if !approved {
		idx := executor.BeginToolCall(tc.Name, tc.Arguments)
		res := "Command execution was denied by the user in Supervised mode. Do not re-run this command unless asked."
		executor.CompleteToolCall(idx, res, false)
		return res, false
	}
	return executor.Execute(turnCtx, tc.Name, tc.Arguments)
}

func (st *turnRunState) runAskQuestionTool(turnCtx context.Context, tc llm.ToolCall) (string, bool) {
	hm := st.hm
	live := st.live
	executor := st.executor

	idx := executor.BeginToolCall(tc.Name, tc.Arguments)
	var questions []map[string]any
	if rawQ, ok := tc.Arguments["questions"].([]any); ok {
		for _, item := range rawQ {
			if qm, ok := item.(map[string]any); ok {
				questions = append(questions, qm)
			}
		}
	} else if rawQM, ok := tc.Arguments["questions"].([]map[string]any); ok {
		questions = rawQM
	}

	if len(questions) == 0 {
		res := "Error: 'questions' array is empty. Please provide at least one question."
		executor.CompleteToolCall(idx, res, false)
		return res, false
	}

	qCh := make(chan string, 1)
	hm.liveMu.Lock()
	live.PendingQuestion = &PendingQuestionApproval{
		ID:        "q_" + generateID(6),
		Questions: questions,
		CreatedAt: time.Now().Unix(),
	}
	live.QuestionAnswerCh = qCh
	hm.liveMu.Unlock()

	var answer string
	select {
	case answer = <-qCh:
	case <-turnCtx.Done():
		answer = "[Question cancelled: turn aborted or context timed out]"
	}

	hm.liveMu.Lock()
	live.PendingQuestion = nil
	live.QuestionAnswerCh = nil
	hm.liveMu.Unlock()

	if answer == "" {
		answer = "[User did not provide an answer or cancelled the prompt. Proceed using best professional judgment.]"
	}
	res := fmt.Sprintf("User Response to Questions:\n%s", answer)
	executor.CompleteToolCall(idx, res, true)
	return res, true
}

func (st *turnRunState) runProposePlanTool(turnCtx context.Context, tc llm.ToolCall) (string, bool) {
	hm := st.hm
	live := st.live
	executor := st.executor

	idx := executor.BeginToolCall(tc.Name, tc.Arguments)
	title := fmt.Sprint(tc.Arguments["title"])
	if title == "" || title == "<nil>" {
		title = "Implementation Plan"
	}
	summary := fmt.Sprint(tc.Arguments["summary"])
	if summary == "<nil>" {
		summary = ""
	}
	var steps []string
	if rawSteps, ok := tc.Arguments["steps"].([]any); ok {
		for _, s := range rawSteps {
			steps = append(steps, fmt.Sprint(s))
		}
	} else if strSteps, ok := tc.Arguments["steps"].([]string); ok {
		steps = strSteps
	}
	var openQuestions []string
	if rawOQ, ok := tc.Arguments["open_questions"].([]any); ok {
		for _, q := range rawOQ {
			openQuestions = append(openQuestions, fmt.Sprint(q))
		}
	} else if strOQ, ok := tc.Arguments["open_questions"].([]string); ok {
		openQuestions = strOQ
	}

	var planMD strings.Builder
	planMD.WriteString(fmt.Sprintf("# Implementation Plan: %s\n\n", title))
	planMD.WriteString(fmt.Sprintf("> Generated at: %s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	if summary != "" {
		planMD.WriteString("## Executive Summary\n")
		planMD.WriteString(summary + "\n\n")
	}
	if len(steps) > 0 {
		planMD.WriteString("## Action Steps\n")
		for i, stepText := range steps {
			planMD.WriteString(fmt.Sprintf("%d. %s\n", i+1, stepText))
		}
		planMD.WriteString("\n")
	}
	if len(openQuestions) > 0 {
		planMD.WriteString("## Open Questions & Considerations\n")
		for _, q := range openQuestions {
			planMD.WriteString(fmt.Sprintf("- %s\n", q))
		}
		planMD.WriteString("\n")
	}

	planFilePath := filepath.Join(st.wsPath, "PLAN.md")
	_ = os.WriteFile(planFilePath, []byte(planMD.String()), 0644)
	executor.FilesTouched = append(executor.FilesTouched, tools.FileTouch{
		Path:   "PLAN.md",
		Action: "created",
		IsDir:  false,
	})

	pCh := make(chan map[string]any, 1)
	hm.liveMu.Lock()
	live.PendingPlan = &PendingPlanApproval{
		ID:            "plan_" + generateID(6),
		Title:         title,
		Summary:       summary,
		Steps:         steps,
		OpenQuestions: openQuestions,
		CreatedAt:     time.Now().Unix(),
	}
	live.PlanApprovalCh = pCh
	hm.liveMu.Unlock()

	var planResult map[string]any
	select {
	case planResult = <-pCh:
	case <-turnCtx.Done():
		planResult = map[string]any{"approved": false, "feedback": "Turn cancelled or timed out"}
	}

	hm.liveMu.Lock()
	live.PendingPlan = nil
	live.PlanApprovalCh = nil
	hm.liveMu.Unlock()

	approved, _ := planResult["approved"].(bool)
	feedback, _ := planResult["feedback"].(string)

	var toolResult string
	var success bool
	if approved {
		hm.liveMu.Lock()
		live.PlanApproved = true
		hm.liveMu.Unlock()
		toolResult = fmt.Sprintf("Plan '%s' APPROVED by the user! You may now proceed with file modifications and execution.\nPLAN.md has been saved to the workspace root.", title)
		if feedback != "" {
			toolResult += fmt.Sprintf("\nUser Notes/Feedback: %s", feedback)
		}
		success = true
	} else {
		toolResult = fmt.Sprintf("Plan '%s' was NOT approved by the user.\nUser Feedback: %s\nPlease revise your plan or ask clarifying questions before proceeding.", title, feedback)
		success = false
	}
	executor.CompleteToolCall(idx, toolResult, success)
	return toolResult, success
}

func (st *turnRunState) runSelfCompactTool(turnCtx context.Context, tc llm.ToolCall) (string, bool) {
	hm := st.hm
	live := st.live
	executor := st.executor

	idx := executor.BeginToolCall(tc.Name, tc.Arguments)
	reason := strings.TrimSpace(fmt.Sprint(tc.Arguments["reason"]))
	if reason == "<nil>" {
		reason = ""
	}

	var toolResult string
	if st.modelCompactsThisTurn >= 4 {
		toolResult = "Self-compaction limit (4 per turn) reached. Continue directly with your task."
	} else if len(st.messages) <= 3 {
		toolResult = "Context is already small — no compaction needed right now."
	} else {
		trailingAssistant := st.messages[len(st.messages)-1]
		priorMsgs := st.messages[:len(st.messages)-1]
		compactBaseOpts := st.buildChatOptions(priorMsgs, 1800, "low")
		compacted, summaryUsed, beforeTok, afterTok := compactLiveLoopMessages(turnCtx, compactBaseOpts, priorMsgs, st.systemPrompt, true)
		if summaryUsed {
			st.messages = append(compacted, trailingAssistant)
			st.modelCompactsThisTurn++
			st.lastPromptTokens = 0
			note := fmt.Sprintf("Model self-compacted context (~%dk → ~%dk tokens)", beforeTok/1000, afterTok/1000)
			if reason != "" {
				note += " — " + reason
			}
			hm.liveMu.Lock()
			live.PlanningSteps = append(live.PlanningSteps, map[string]any{
				"id":     "step_self_compact_" + generateID(6),
				"type":   "compaction",
				"text":   note,
				"status": "completed",
			})
			hm.liveMu.Unlock()
			toolResult = fmt.Sprintf("Context compacted (~%dk → ~%dk tokens). Continue with your task.", beforeTok/1000, afterTok/1000)
		} else {
			toolResult = "Context is already concise enough; no compaction applied."
		}
	}
	executor.CompleteToolCall(idx, toolResult, true)
	return toolResult, true
}
