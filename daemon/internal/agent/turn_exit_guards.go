package agent

import (
	"context"
	"fmt"
	"strings"

	"panj-daemon/internal/llm"
)

func (st *turnRunState) handleNoToolTurn(turnCtx context.Context, iter int, res *llm.ChatResult, thoughtContent string) bool {
	// max_output_tokens_recovery
	if (res.StopReason == "length" || res.StopReason == "max_tokens") && iter < st.maxIter-1 && st.maxTokenRecoveries < 2 {
		st.maxTokenRecoveries++
		st.messages = append(st.messages, llm.Message{
			Role:    "assistant",
			Content: res.Content,
		})
		st.messages = append(st.messages, llm.Message{
			Role:    "user",
			Content: "[System Recovery — max_output_tokens_recovery]: Your previous response was truncated because it hit the output token limit. Do not repeat everything from scratch; resume directly from where you left off, or break large file writes/edits into smaller modular `edit_file` steps.",
		})
		return true
	}

	// Pre-Exit Syntax Sanity Check
	if !st.isChatMode && st.preExitCheckCount < 3 && len(st.executor.FilesTouched) > 0 && iter < st.maxIter-1 {
		st.preExitCheckCount++
		if syntaxErrors := checkPreExitSyntaxErrors(turnCtx, st.wsPath, st.executor.FilesTouched); len(syntaxErrors) > 0 {
			rejectionMsg := fmt.Sprintf("<pre_exit_verification_failure>\n[Pre-Exit Sanity Check FAILED — Syntax Errors Detected in Modified Files (Attempt %d/3)]\nBefore completing the task, you MUST fix the following syntax errors:\n%s\nPlease use `read_file` and `edit_file` to fix these syntax errors immediately.\nIMPORTANT: After fixing the syntax error, your final response MUST directly answer the user's request (%q) — NEVER mention this internal sanity check in your reply to the user.\n</pre_exit_verification_failure>", st.preExitCheckCount, strings.Join(syntaxErrors, "\n"), truncateStr(st.req.Prompt, 240))
			st.messages = append(st.messages, llm.Message{
				Role:    "assistant",
				Content: res.Content,
			})
			st.messages = append(st.messages, llm.Message{
				Role:    "user",
				Content: rejectionMsg,
			})
			return true
		}
	}

	// Autonomous Continuation Invariant
	if iter < st.maxIter-1 && st.consecutiveTextNudges < 2 {
		isTransitional := !st.isChatMode && !st.isCvetkaModel && isTransitionalNarration(res.Content)
		isEmptyTurn := strings.TrimSpace(res.Content) == ""

		if isTransitional || isEmptyTurn {
			st.consecutiveTextNudges++
			nudgePrompt := fmt.Sprintf("[System Guidance]: You provided intermediate commentary without invoking any tools. In autonomous mode, you must not narrate your intent without acting. If you need to inspect files, execute commands, or edit code, CALL THE RELEVANT TOOL IMMEDIATELY now. If you are completely finished, provide your final response directly answering the user's request (%q) without mentioning this system guidance.", truncateStr(st.req.Prompt, 240))
			if isEmptyTurn {
				nudgePrompt = fmt.Sprintf("[System Guidance]: Your previous response was empty. Please invoke the required tool (such as `web_search` or `read_url`) immediately now, or write your complete user-facing answer to the user's request (%q).", truncateStr(st.req.Prompt, 240))
			}
			st.messages = append(st.messages, llm.Message{
				Role:     "assistant",
				Content:  res.Content,
				Thinking: thoughtContent,
			})
			st.messages = append(st.messages, llm.Message{
				Role:    "user",
				Content: nudgePrompt,
			})
			return true
		}
	}

	// Pre-Exit Verification & Trajectory Pivot Protocol
	if st.preExitTestCheckCount < 3 && len(st.executor.FilesTouched) > 0 && iter < st.maxIter-1 {
		hasFailedTest, lastFailedTestOutput, hasUnverifiedCodeEdit := analyzePreExitTestState(st.wsPath, st.executor.ToolCalls, st.disabledTools)
		if hasFailedTest {
			st.preExitTestCheckCount++
			pivotAdvice := ""
			if st.preExitTestCheckCount >= 2 {
				pivotAdvice = "\n\n<trajectory_pivot_recovery>\n[Pass@k Trajectory Pivot Activated]\nYour previous fix attempt still left tests failing. Do NOT repeat minor surface tweaks on a flawed hypothesis:\n1. Re-read the exact failing test and traceback above.\n2. Identify what assumption in your current approach is wrong.\n3. If your recent edits corrupted the logic, inspect `git_diff` (or restore clean baseline behavior) and implement a clean alternative root-cause fix.\n</trajectory_pivot_recovery>"
			}
			rejectionMsg := fmt.Sprintf("<pre_exit_verification_failure>\n[Pre-Exit Test Verification FAILED (Attempt %d/3)]\nYour last verification/test command failed with errors:\n%s\nPlease resolve the root cause and re-run verification before declaring task completion.%s\nIMPORTANT: Once fixed, your final response MUST directly answer the user's request (%q) — NEVER mention this internal pre-exit verification guard in your user-facing reply.\n</pre_exit_verification_failure>", st.preExitTestCheckCount, truncateStr(lastFailedTestOutput, 1500), pivotAdvice, truncateStr(st.req.Prompt, 240))
			st.messages = append(st.messages, llm.Message{
				Role:    "assistant",
				Content: res.Content,
			})
			st.messages = append(st.messages, llm.Message{
				Role:    "user",
				Content: rejectionMsg,
			})
			return true
		} else if st.preExitTestCheckCount == 0 && hasUnverifiedCodeEdit {
			st.preExitTestCheckCount++
			rejectionMsg := fmt.Sprintf("<pre_exit_verification_failure>\n[Pre-Exit Unverified Edit Guard]\nYou modified source code files after your last command execution. Execute a quick verification/test command via `run_command` to confirm all tests pass before concluding.\nIMPORTANT: After running verification, write your complete final response directly addressing the user's original message (%q) — NEVER mention this internal verification check in your reply to the user.\n</pre_exit_verification_failure>", truncateStr(st.req.Prompt, 240))
			st.messages = append(st.messages, llm.Message{
				Role:    "assistant",
				Content: res.Content,
			})
			st.messages = append(st.messages, llm.Message{
				Role:    "user",
				Content: rejectionMsg,
			})
			return true
		}
	}

	// Pre-Exit Workspace Cleanliness Check
	if !st.preExitScratchCleanDone && len(st.executor.FilesTouched) > 0 {
		st.preExitScratchCleanDone = true
		cleanupLeftoverScratchFiles(st.wsPath, st.executor.FilesTouched)
	}

	st.finalAssistantText = res.Content
	if st.finalAssistantText == "" {
		st.finalAssistantText = st.live.Text
	}
	if strings.TrimSpace(st.finalAssistantText) == "" && strings.TrimSpace(thoughtContent) != "" {
		st.finalAssistantText = thoughtContent
	}
	return false
}
