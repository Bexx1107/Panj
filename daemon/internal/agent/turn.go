package agent

import (
	"context"
	"strings"
	"time"

	"panj-daemon/internal/llm"
	"panj-daemon/internal/mcp"
	"panj-daemon/internal/skills"
	"panj-daemon/internal/tools"
	"panj-daemon/internal/workspace"
)

type turnRunState struct {
	hm                        *HarnessManager
	req                       ChatTurnRequest
	convID                    string
	wsPath                    string
	provider                  string
	model                     string
	turnMode                  string
	isChatMode                bool
	isFreehandMode            bool
	isCvetkaModel             bool
	activeEffort              string
	activeCaveman             bool
	activePonytail            bool
	effectivePrompt           string
	llmImages                 []llm.ImageAttachment
	useXMLToolHistory         bool
	systemPrompt              string
	toolDefs                  []map[string]any
	mcpMgr                    *mcp.Manager
	mcpTools                  []mcp.ToolInfo
	disabledTools             map[string]bool
	executor                  *tools.ToolExecutor
	live                      *LiveTurn
	messages                  []llm.Message
	enableCompaction          bool
	ctxOverride               int
	autoCompactTokens         int
	stage1Chars               int
	stage2Chars               int
	totalTokensIn             int
	totalTokensOut            int
	totalCacheReadTokens      int
	totalCacheWriteTokens     int
	lastPromptTokens          int
	modelCompactsThisTurn     int
	autoCompactsThisTurn      int
	contextOverflowRecoveries int
	maxTokenRecoveries        int
	consecutiveTextNudges     int
	preExitCheckCount         int
	preExitTestCheckCount     int
	preExitScratchCleanDone   bool
	lastToolKey               string
	sameToolCount             int
	failStreak                int
	finalAssistantText        string
	lastCommentary            string
	loopErr                   error
	maxIter                   int
}

// RunAgentTurn executes an autonomous multi-turn coding agent loop for a user turn.
func (hm *HarnessManager) RunAgentTurn(ctx context.Context, req ChatTurnRequest) (map[string]any, error) {
	wsPath, reqIsQuick, err := resolveTurnWorkspace(hm, req)
	if err != nil {
		return nil, err
	}

	hm.mu.Lock()
	convID := strings.TrimSpace(req.ConversationID)
	if convID == "" {
		convID, _ = hm.state["active_conversation_id"].(string)
	}

	var conv map[string]any
	convs, _ := hm.state["conversations"].([]any)
	for _, c := range convs {
		if cm, ok := c.(map[string]any); ok && cm["id"] == convID {
			conv = cm
			break
		}
	}

	if conv == nil {
		convID = "conv_" + generateID(8)
		conv = map[string]any{
			"id":         convID,
			"title":      "New Coding Session",
			"workspace":  wsPath,
			"model":      hm.settings.Model,
			"created_at": time.Now().Unix(),
			"updated_at": time.Now().Unix(),
			"turns":      make([]any, 0),
			"messages":   make([]any, 0),
		}
		convs = append([]any{conv}, convs...)
		hm.state["conversations"] = convs
	}

	convMode, _ := conv["mode"].(string)
	if convMode == "quick" {
		if cw, _ := conv["workspace"].(string); cw != "" && !workspace.IsInternalPanjDir(cw) {
			wsPath = cw
		} else if def, err := workspace.DefaultQuickWorkspace(); err == nil && def != "" {
			wsPath = def
		}
	} else if strings.TrimSpace(req.Workspace) == "" || reqIsQuick {
		if cw, _ := conv["workspace"].(string); cw != "" && !workspace.IsInternalPanjDir(cw) {
			wsPath = cw
		}
	}

	conv["workspace"] = wsPath
	if strings.TrimSpace(req.Model) != "" {
		conv["model"] = strings.TrimSpace(req.Model)
	} else if hm.settings != nil && strings.TrimSpace(hm.settings.Model) != "" {
		conv["model"] = strings.TrimSpace(hm.settings.Model)
	}
	hm.state["active_workspace"] = wsPath
	hm.state["active_conversation_id"] = convID
	conv["updated_at"] = time.Now().Unix()

	title, _ := conv["title"].(string)
	turns, _ := conv["turns"].([]any)
	cleanPrompt := strings.TrimSpace(req.Prompt)
	if shortcutResp, handled, shortcutErr := handleImmediateSlashCommand(hm, convID, wsPath, cleanPrompt, conv); handled {
		return shortcutResp, shortcutErr
	}

	isDuelSlash, isFreehandSlash, isPlanSlash, isCavemanSlash, isPonytailSlash := parsePromptSlashModifiers(&req, cleanPrompt)

	if title == "New Coding Session" || title == "" || len(turns) == 0 {
		promptSnippet := strings.TrimSpace(req.Prompt)
		if isPlanSlash {
			promptSnippet = "[Plan] " + promptSnippet
		} else if isDuelSlash {
			promptSnippet = "[Duel] " + promptSnippet
		} else if isCavemanSlash {
			promptSnippet = "[Caveman] " + promptSnippet
		} else if isPonytailSlash {
			promptSnippet = "[Ponytail] " + promptSnippet
		}
		if promptSnippet != "" {
			firstLine := strings.TrimSpace(strings.Split(promptSnippet, "\n")[0])
			if len(firstLine) > 42 {
				firstLine = firstLine[:42] + "..."
			}
			conv["title"] = firstLine
		}
	}
	if req.CavemanMode || isCavemanSlash {
		hm.cavemanMode = true
	} else {
		hm.cavemanMode = req.CavemanMode
	}
	if req.PonytailMode || isPonytailSlash {
		hm.ponytailMode = true
	} else {
		hm.ponytailMode = req.PonytailMode
	}
	activeCaveman := hm.cavemanMode
	activePonytail := hm.ponytailMode
	_ = hm.saveStateLocked()
	hm.mu.Unlock()

	effectivePrompt := resolveMentions(wsPath, req.Prompt)
	attPrompt, attSummaries := processAttachments(wsPath, req.Attachments)
	effectivePrompt += attPrompt
	imgPrompt, llmImages, previewImages := processImages(wsPath, req.Images)
	effectivePrompt += imgPrompt
	if activeCaveman && activePonytail {
		effectivePrompt += "\n\n[ACTIVE MODE OVERRIDE: [CAVEMAN] + [PONYTAIL] ENABLED — Respond in ultra-terse Caveman speak (drop articles/filler, fragments OK, technical terms exact, code blocks normal) AND write Lazy Senior Dev code (strict YAGNI, minimal necessary changes, zero speculative abstractions).]"
	} else if activeCaveman {
		effectivePrompt += "\n\n[ACTIVE MODE OVERRIDE: [CAVEMAN] MODE ENABLED — Respond in ultra-terse Caveman speak! Drop articles (a/an/the), filler, and pleasantries. Fragments OK. Keep technical terms exact and code blocks normal. Example: 'Why use many word when few do trick.']"
	} else if activePonytail {
		effectivePrompt += "\n\n[ACTIVE MODE OVERRIDE: [PONYTAIL] (LAZY SENIOR DEV) MODE ENABLED — Solve with the minimum necessary code. Strict YAGNI, zero speculative abstractions, zero unrequested features, terse explanations.]"
	}

	userTurn := map[string]any{
		"id":          "turn_" + generateID(8),
		"role":        "user",
		"text":        req.Prompt,
		"timestamp":   time.Now().Format("15:04"),
		"images":      previewImages,
		"attachments": attSummaries,
	}

	hm.mu.Lock()
	turns, _ = conv["turns"].([]any)
	conv["turns"] = append(turns, userTurn)
	conv["updated_at"] = time.Now().Unix()
	_ = hm.saveStateLocked()
	turnCountNow := len(conv["turns"].([]any))
	compactedUpToNow := getInt(conv, "compacted_up_to")
	uncompactedTurns := turnCountNow - compactedUpToNow
	enableAutoHistoryCompact := hm.settings != nil && hm.settings.EnableCompaction
	hm.mu.Unlock()

	if enableAutoHistoryCompact && uncompactedTurns > 25 {
		if _, cErr := hm.CompactConversation(convID); cErr == nil {
			hm.mu.RLock()
			if refreshed := hm.findConversationLocked(convID); refreshed != nil {
				conv = refreshed
			}
			hm.mu.RUnlock()
		}
	}

	mcpMgr := mcp.NewManager(wsPath)
	mcpMgr.ConnectAll()
	defer mcpMgr.DisconnectAll()

	mcpTools := mcpMgr.AvailableTools()
	serverToolsMap := make(map[string][]string)
	for _, t := range mcpTools {
		serverToolsMap[t.Server] = append(serverToolsMap[t.Server], t.Name)
	}

	allSkills := skills.DiscoverSkills(wsPath)
	matchedSkills := skills.Match(allSkills, effectivePrompt)

	turnMode, isChatMode, isFreehandMode, isSupervised := resolveTurnMode(hm, req, cleanPrompt, isPlanSlash, isFreehandSlash, isDuelSlash)
	disabledTools := buildDisabledToolsMap(req, isSupervised)

	model := req.Model
	if model == "" && hm.settings != nil {
		model = hm.settings.Model
	}
	provider := req.Provider
	if provider == "" && hm.settings != nil {
		provider = hm.settings.Provider
	}
	provider = llm.DetectProvider(model, provider)
	isCvetkaModel := strings.Contains(strings.ToLower(model), "cvetka")

	var toolDefs []map[string]any
	if isCvetkaModel {
		// Cvetka-R1-27B's official Jinja chat template rejects requests containing tools.
		toolDefs = nil
	} else if isChatMode {
		toolDefs = buildActiveToolDefinitions("Chat", effectivePrompt, len(llmImages) > 0, nil, nil, disabledTools)
	} else {
		toolDefs = buildActiveToolDefinitions(turnMode, effectivePrompt, len(llmImages) > 0, nil, mcpTools, disabledTools)
	}

	activeEffort := "high"
	if hm.settings != nil && hm.settings.ReasoningEffort != "" {
		activeEffort = llm.NormalizeEffort(hm.settings.ReasoningEffort)
	}
	if strings.TrimSpace(req.ReasoningEffort) != "" {
		activeEffort = llm.NormalizeEffort(req.ReasoningEffort)
		if hm.settings != nil {
			hm.settings.ReasoningEffort = activeEffort
		}
	}
	nativeThinkingActive := llm.SupportsReasoningEffort(model, provider) && activeEffort != "none"

	systemPrompt := buildTurnSystemPrompt(hm, turnPromptParams{
		wsPath:               wsPath,
		convID:               convID,
		model:                model,
		provider:             provider,
		turnMode:             turnMode,
		effectivePrompt:      effectivePrompt,
		isChatMode:           isChatMode,
		isFreehandMode:       isFreehandMode,
		isCvetkaModel:        isCvetkaModel,
		nativeThinkingActive: nativeThinkingActive,
		activeEffort:         activeEffort,
		activeCaveman:        activeCaveman,
		activePonytail:       activePonytail,
		serverToolsMap:       serverToolsMap,
		workflowID:           req.WorkflowID,
		agentID:              req.AgentID,
		matchedSkills:        matchedSkills,
		allSkills:            allSkills,
	})

	cmdTimeout := 120
	if hm.settings != nil && hm.settings.CommandTimeout > 0 {
		cmdTimeout = hm.settings.CommandTimeout
	}
	executor := tools.NewToolExecutor(wsPath, cmdTimeout)
	executor.EnforceReadBeforeEdit = !isFreehandMode
	executor.StrictWorkspaceSandbox = hm.settings != nil && hm.settings.StrictWorkspaceSandbox
	if !isChatMode && !isFreehandMode {
		if protected := extractProtectedPathsFromPrompt(req.Prompt); len(protected) > 0 {
			executor.SetProtectedPaths(protected)
			systemPrompt = appendProtectedFilesPrompt(systemPrompt, protected)
		}
	}

	turnCtx, cancelFunc := context.WithCancel(ctx)
	defer cancelFunc()

	live := &LiveTurn{
		Running:         true,
		ConvID:          convID,
		StartedAt:       time.Now(),
		Thinking:        "",
		Text:            "",
		PlanningSteps:   make([]map[string]any, 0),
		AgentMode:       turnMode,
		ReasoningEffort: activeEffort,
		CavemanMode:     activeCaveman,
		PonytailMode:    activePonytail,
		Subagents:       make([]*SubagentRun, 0),
		Aborted:         false,
		CancelFunc:      cancelFunc,
		Executor:        executor,
	}

	hm.liveMu.Lock()
	hm.liveTurn = live
	hm.liveMu.Unlock()

	defer func() {
		hm.liveMu.Lock()
		if hm.liveTurn == live {
			hm.liveTurn.Running = false
		}
		hm.liveMu.Unlock()
	}()

	useXMLToolHistory := isCvetkaModel && !strings.Contains(strings.ToLower(model), "gemma-4") && !strings.Contains(strings.ToLower(model), "gemma4")
	messages := buildConversationHistoryMessages(conv, effectivePrompt, llmImages, !useXMLToolHistory)

	maxIter := 200
	if hm.settings != nil && hm.settings.MaxIterations > 0 {
		maxIter = hm.settings.MaxIterations
	}

	enableCompaction := true
	ctxOverride := 0
	if hm.settings != nil {
		enableCompaction = hm.settings.EnableCompaction
		ctxOverride = hm.settings.ContextWindowOverride
	}
	initialModelLimit, _ := hm.ResolveModelContextLimit(provider, model, ctxOverride)
	autoCompactTokens, stage1Chars, stage2Chars := computeCompactionBudgetsForLimit(model, initialModelLimit, ctxOverride)

	st := &turnRunState{
		hm:                hm,
		req:               req,
		convID:            convID,
		wsPath:            wsPath,
		provider:          provider,
		model:             model,
		turnMode:          turnMode,
		isChatMode:        isChatMode,
		isFreehandMode:    isFreehandMode,
		isCvetkaModel:     isCvetkaModel,
		activeEffort:      activeEffort,
		activeCaveman:     activeCaveman,
		activePonytail:    activePonytail,
		effectivePrompt:   effectivePrompt,
		llmImages:         llmImages,
		useXMLToolHistory: useXMLToolHistory,
		systemPrompt:      systemPrompt,
		toolDefs:          toolDefs,
		mcpMgr:            mcpMgr,
		mcpTools:          mcpTools,
		disabledTools:     disabledTools,
		executor:          executor,
		live:              live,
		messages:          messages,
		enableCompaction:  enableCompaction,
		ctxOverride:       ctxOverride,
		autoCompactTokens: autoCompactTokens,
		stage1Chars:       stage1Chars,
		stage2Chars:       stage2Chars,
		maxIter:           maxIter,
	}

	st.maybePreTurnAutoCompact(&conv)

	for iter := 0; iter < st.maxIter; iter++ {
		if turnCtx.Err() != nil || st.live.Aborted {
			break
		}

		modelLimit := st.prepareIterationContext(turnCtx)
		res, thoughtContent, _, shouldRetry, callErr := st.invokeTurnLLMWithRecovery(turnCtx, iter, modelLimit)
		if shouldRetry {
			continue
		}
		if callErr != nil {
			st.loopErr = callErr
			break
		}

		if len(res.ToolCalls) == 0 {
			if st.handleNoToolTurn(turnCtx, iter, res, thoughtContent) {
				continue
			}
			break
		}

		st.executeTurnToolBatch(turnCtx, iter, res)
	}

	return hm.finalizeAgentTurn(turnFinalizeParams{
		conv:                  conv,
		convID:                convID,
		wsPath:                wsPath,
		req:                   req,
		live:                  st.live,
		executor:              st.executor,
		model:                 st.model,
		provider:              st.provider,
		activeEffort:          st.activeEffort,
		activeCaveman:         st.activeCaveman,
		activePonytail:        st.activePonytail,
		systemPrompt:          st.systemPrompt,
		messages:              st.messages,
		finalAssistantText:    st.finalAssistantText,
		lastCommentary:        st.lastCommentary,
		loopErr:               st.loopErr,
		totalTokensIn:         st.totalTokensIn,
		totalTokensOut:        st.totalTokensOut,
		lastPromptTokens:      st.lastPromptTokens,
		totalCacheReadTokens:  st.totalCacheReadTokens,
		totalCacheWriteTokens: st.totalCacheWriteTokens,
	}), nil
}
