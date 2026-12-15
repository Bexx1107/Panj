package agent

import (
	"context"
	"fmt"
	"strings"
	"time"

	"panj-daemon/internal/llm"
	"panj-daemon/internal/tools"
)

func (st *turnRunState) invokeTurnLLMWithRecovery(turnCtx context.Context, iter int, modelLimit int) (*llm.ChatResult, string, string, bool, error) {
	hm := st.hm
	live := st.live
	chatOpts := st.buildChatOptions(st.messages, hm.settings.MaxTokensPerMessage, st.activeEffort)

	iterStart := time.Now()
	var iterThinking, iterText string
	thinkStepLabel := "Thinking & analyzing..."
	if iter > 0 {
		thinkStepLabel = fmt.Sprintf("Analyzing tool results (step %d)...", iter+1)
	}

	hm.liveMu.Lock()
	if iter > 0 {
		live.Text = ""
		if live.Thinking != "" && !strings.HasSuffix(live.Thinking, "\n\n") {
			live.Thinking += "\n\n"
		}
	}
	live.PlanningSteps = append(live.PlanningSteps, map[string]any{
		"id":         "step_think_" + generateID(6),
		"type":       "thinking",
		"text":       thinkStepLabel,
		"status":     "running",
		"started_at": iterStart.Unix(),
		"started_ms": iterStart.UnixMilli(),
	})
	thinkStepIdx := len(live.PlanningSteps) - 1
	hm.liveMu.Unlock()

	callbacks := llm.StreamCallbacks{
		OnText: func(chunk string) {
			hm.liveMu.Lock()
			iterText += chunk
			if idx := strings.Index(iterText, "<|tool_call"); idx != -1 {
				live.Text = strings.TrimSpace(iterText[:idx])
				if thinkStepIdx >= 0 && thinkStepIdx < len(live.PlanningSteps) {
					live.PlanningSteps[thinkStepIdx]["text"] = fmt.Sprintf("[STREAM] Generating tool call — %.1f KB streamed...", float64(len(iterText)-idx)/1024.0)
				}
			} else if idx := strings.Index(iterText, "<tool_call>"); idx != -1 {
				live.Text = strings.TrimSpace(iterText[:idx])
				if thinkStepIdx >= 0 && thinkStepIdx < len(live.PlanningSteps) {
					live.PlanningSteps[thinkStepIdx]["text"] = fmt.Sprintf("[STREAM] Generating tool call — %.1f KB streamed...", float64(len(iterText)-idx)/1024.0)
				}
			} else {
				live.Text += chunk
				if thinkStepIdx >= 0 && thinkStepIdx < len(live.PlanningSteps) {
					if iterThinking == "" {
						if firstLine := firstNonEmptyLine(iterText); firstLine != "" {
							live.PlanningSteps[thinkStepIdx]["text"] = fmt.Sprintf("Responding: %s", truncateStr(firstLine, 88))
						}
					}
				}
			}
			hm.liveMu.Unlock()
		},
		OnThinking: func(chunk string) {
			hm.liveMu.Lock()
			live.Thinking += chunk
			iterThinking += chunk
			if thinkStepIdx >= 0 && thinkStepIdx < len(live.PlanningSteps) {
				lines := strings.Split(strings.TrimSpace(iterThinking), "\n")
				lastLine := strings.TrimSpace(lines[len(lines)-1])
				if lastLine != "" {
					live.PlanningSteps[thinkStepIdx]["text"] = fmt.Sprintf("Thinking: %s", truncateStr(lastLine, 88))
				}
				live.PlanningSteps[thinkStepIdx]["detail"] = strings.TrimSpace(iterThinking)
			}
			hm.liveMu.Unlock()
		},
		OnToolStream: func(toolName string, totalBytes int, preview string) {
			hm.liveMu.Lock()
			if thinkStepIdx >= 0 && thinkStepIdx < len(live.PlanningSteps) {
				kb := float64(totalBytes) / 1024.0
				targetHint := extractStreamingToolHint(preview)
				if targetHint != "" {
					live.PlanningSteps[thinkStepIdx]["text"] = fmt.Sprintf("[STREAM] Generating %s (%s) — %.1f KB streamed...", toolName, targetHint, kb)
				} else {
					live.PlanningSteps[thinkStepIdx]["text"] = fmt.Sprintf("[STREAM] Generating %s call — %.1f KB streamed...", toolName, kb)
				}
				var detailPrefix string
				if strings.TrimSpace(iterThinking) != "" {
					detailPrefix = strings.TrimSpace(iterThinking) + "\n\n---\n"
				} else if strings.TrimSpace(iterText) != "" {
					detailPrefix = strings.TrimSpace(iterText) + "\n\n---\n"
				}
				live.PlanningSteps[thinkStepIdx]["detail"] = fmt.Sprintf("%sStreaming tool input (%d bytes):\n%s", detailPrefix, totalBytes, preview)
			}
			hm.liveMu.Unlock()
		},
	}

	res, err := llm.ChatStream(turnCtx, chatOpts, callbacks)
	thinkDur := time.Since(iterStart).Seconds()
	if err != nil {
		if isContextLengthError(err) && st.contextOverflowRecoveries < 2 && len(st.messages) > 0 {
			st.contextOverflowRecoveries++
			beforeTok := estimateMessagesTokens(st.systemPrompt, st.messages)
			recovered := false
			if len(st.messages) > 3 {
				if compacted, summaryUsed, _, _ := compactLiveLoopMessages(turnCtx, chatOpts, st.messages, st.systemPrompt, true); summaryUsed {
					st.messages = compacted
					recovered = true
				}
			}
			// Always enforce a strict 55% (then 35%) budget on overflow so even a single massive
			// tool result or attachment in the kept tail gets trimmed before retrying.
			targetFrac := 0.55
			if st.contextOverflowRecoveries >= 2 {
				targetFrac = 0.35
			}
			if trimmed, _, _ := enforceHardContextBudget(st.systemPrompt, st.messages, int(float64(modelLimit)*targetFrac)); trimmed {
				recovered = true
			}
			afterTok := estimateMessagesTokens(st.systemPrompt, st.messages)
			if recovered && afterTok < beforeTok {
				st.lastPromptTokens = 0
				hm.liveMu.Lock()
				live.PlanningSteps = append(live.PlanningSteps, map[string]any{
					"id":     "step_compact_overflow_" + generateID(6),
					"type":   "compaction",
					"text":   fmt.Sprintf("Recovered from context overflow (~%dk → ~%dk tokens, attempt %d/2)", beforeTok/1000, afterTok/1000, st.contextOverflowRecoveries),
					"status": "completed",
				})
				hm.liveMu.Unlock()
				return nil, "", "", true, nil
			}
		}
		hm.liveMu.Lock()
		if thinkStepIdx >= 0 && thinkStepIdx < len(live.PlanningSteps) {
			live.PlanningSteps[thinkStepIdx]["status"] = "error"
			live.PlanningSteps[thinkStepIdx]["text"] = fmt.Sprintf("Error after %.1fs: %v", thinkDur, err)
			live.PlanningSteps[thinkStepIdx]["duration_s"] = thinkDur
		}
		hm.liveMu.Unlock()
		return nil, "", "", false, err
	}

	st.totalTokensIn += res.InputTokens
	st.totalTokensOut += res.OutputTokens
	st.totalCacheReadTokens += res.CacheReadTokens
	st.totalCacheWriteTokens += res.CacheWriteTokens
	if res.InputTokens > 0 {
		st.lastPromptTokens = res.InputTokens
	}

	thoughtContent := strings.TrimSpace(res.Thinking)
	if thoughtContent == "" {
		thoughtContent = strings.TrimSpace(iterThinking)
	}
	commentaryContent := strings.TrimSpace(res.Content)
	if commentaryContent == "" {
		commentaryContent = strings.TrimSpace(iterText)
	}

	hm.liveMu.Lock()
	if thoughtContent != "" && !strings.Contains(live.Thinking, thoughtContent) {
		if live.Thinking != "" && !strings.HasSuffix(live.Thinking, "\n") {
			live.Thinking += "\n"
		}
		live.Thinking += thoughtContent
	}
	if thinkStepIdx >= 0 && thinkStepIdx < len(live.PlanningSteps) {
		live.PlanningSteps[thinkStepIdx]["status"] = "completed"
		live.PlanningSteps[thinkStepIdx]["duration_s"] = thinkDur

		if len(res.ToolCalls) == 0 {
			summary := firstNonEmptyLine(thoughtContent)
			if summary != "" {
				live.PlanningSteps[thinkStepIdx]["text"] = fmt.Sprintf("Thought for %.1fs — %s", thinkDur, truncateStr(summary, 92))
				live.PlanningSteps[thinkStepIdx]["detail"] = thoughtContent
			} else {
				// Model generated a direct answer without chain-of-thought: remove the empty thinking placeholder step.
				live.PlanningSteps = append(live.PlanningSteps[:thinkStepIdx], live.PlanningSteps[thinkStepIdx+1:]...)
			}
		} else {
			summary := firstNonEmptyLine(thoughtContent)
			if summary == "" {
				summary = firstNonEmptyLine(commentaryContent)
			}
			if summary != "" {
				live.PlanningSteps[thinkStepIdx]["text"] = fmt.Sprintf("Thought for %.1fs — %s", thinkDur, truncateStr(summary, 92))
			} else {
				live.PlanningSteps[thinkStepIdx]["text"] = fmt.Sprintf("Thought for %.1fs — planned %d tool call(s)", thinkDur, len(res.ToolCalls))
			}
			if thoughtContent != "" {
				live.PlanningSteps[thinkStepIdx]["detail"] = thoughtContent
			} else if commentaryContent != "" {
				live.PlanningSteps[thinkStepIdx]["detail"] = commentaryContent
			}
		}
	}
	if len(res.ToolCalls) > 0 && commentaryContent != "" {
		st.lastCommentary = commentaryContent
		if thoughtContent != "" {
			live.PlanningSteps = append(live.PlanningSteps, map[string]any{
				"id":     "step_note_" + generateID(6),
				"type":   "analysis",
				"text":   fmt.Sprintf("Note: %s", truncateStr(firstNonEmptyLine(commentaryContent), 96)),
				"detail": commentaryContent,
				"status": "completed",
			})
		}
	}
	hm.liveMu.Unlock()

	// Extract tool calls emitted in raw text / markdown blocks
	if len(res.ToolCalls) == 0 {
		var extracted []tools.ExtractedToolCall
		if strings.TrimSpace(res.Content) != "" {
			extracted = tools.ExtractToolCallsFromText(res.Content)
		}
		if len(extracted) == 0 && strings.TrimSpace(res.Content) == "" && strings.TrimSpace(thoughtContent) != "" {
			extracted = tools.ExtractToolCallsFromText(thoughtContent)
		}
		if len(extracted) > 0 {
			for idx, ext := range extracted {
				res.ToolCalls = append(res.ToolCalls, llm.ToolCall{
					ID:        fmt.Sprintf("call_text_%d_%d", iter, idx),
					Name:      ext.Name,
					Arguments: ext.Arguments,
				})
			}
			if thinkStepIdx >= 0 && thinkStepIdx < len(live.PlanningSteps) {
				hm.liveMu.Lock()
				live.PlanningSteps[thinkStepIdx]["text"] = fmt.Sprintf("Planned %d tool call(s) (%.1fs)", len(res.ToolCalls), thinkDur)
				hm.liveMu.Unlock()
			}
		}
	}

	stripLeakedToolCallTags(live, &hm.liveMu, res, &commentaryContent)

	if len(res.ToolCalls) == 0 {
		// Guard against URL guessing in Chat mode / local models
		if iter == 0 && len(st.executor.ToolCalls) == 0 && (st.isChatMode || st.isCvetkaModel) && !st.disabledTools["read_url"] {
			if explicitURL := extractFirstHTTPURL(st.req.Prompt); explicitURL != "" {
				res.ToolCalls = append(res.ToolCalls, llm.ToolCall{
					ID:        "call_auto_url_0",
					Name:      "read_url",
					Arguments: map[string]any{"url": explicitURL},
				})
				hm.liveMu.Lock()
				live.Text = ""
				if thinkStepIdx >= 0 && thinkStepIdx < len(live.PlanningSteps) {
					live.PlanningSteps[thinkStepIdx]["text"] = fmt.Sprintf("Reading %s...", explicitURL)
				}
				hm.liveMu.Unlock()
				res.Content = ""
				commentaryContent = ""
			}
		}
	}

	return res, thoughtContent, commentaryContent, false, nil
}
