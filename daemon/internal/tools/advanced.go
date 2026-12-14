package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"panj-daemon/internal/codeintel"
	"panj-daemon/internal/mcp"
	"panj-daemon/internal/workspace"
)

func (t *ToolExecutor) executeMCPStatus(args map[string]any) (string, bool) {
	configs, err := mcp.LoadMCPConfig()
	if err != nil {
		return fmt.Sprintf("Error reading MCP configuration: %v", err), false
	}
	if len(configs) == 0 {
		return "No MCP servers configured in ~/.panj/mcp.json.\nPresets available: rea, filesystem, github, fetch.", true
	}

	mgr := mcp.NewManagerWithConfig(configs, t.WorkspacePath)
	defer mgr.DisconnectAll()
	refresh := mgr.RefreshMCPTools()

	serverStatus, _ := refresh["server_status"].(map[string]any)
	toolsList, _ := refresh["tools"].([]map[string]any)

	// Group tools by server
	serverTools := make(map[string][]string)
	for _, tl := range toolsList {
		srv, _ := tl["server"].(string)
		toolName, _ := tl["name"].(string)
		if srv != "" && toolName != "" {
			serverTools[srv] = append(serverTools[srv], toolName)
		}
	}

	var sb strings.Builder
	sb.WriteString("### MCP Servers Status\n\n")

	sNames := make([]string, 0, len(configs))
	for name := range configs {
		sNames = append(sNames, name)
	}
	sort.Strings(sNames)

	for _, sName := range sNames {
		sCfg := configs[sName]
		statusStr := "disabled"
		if sCfg.Enabled {
			if st, ok := serverStatus[sName]; ok {
				statusStr = fmt.Sprintf("%v", st)
			} else {
				statusStr = "enabled"
			}
		}

		sb.WriteString(fmt.Sprintf("- **%s** (Status: `%s`)\n", sName, statusStr))
		if sCfg.Enabled && strings.HasPrefix(sCfg.URL, "http") {
			sb.WriteString(fmt.Sprintf("  - Endpoint: `%s`\n", sCfg.URL))
		}
		if sCfg.Description != "" {
			sb.WriteString(fmt.Sprintf("  - Description: %s\n", sCfg.Description))
		}
		tools := serverTools[sName]
		if len(tools) > 0 {
			sb.WriteString(fmt.Sprintf("  - Available Tools (%d): `%s`\n", len(tools), strings.Join(tools, "`, `")))
		} else if sCfg.Enabled && statusStr == "connected" {
			sb.WriteString("  - Tools: None exported or discovery pending\n")
		} else if !sCfg.Enabled {
			sb.WriteString("  - Tools: (Server disabled)\n")
		} else {
			sb.WriteString(fmt.Sprintf("  - Tools: None available (Status: %s)\n", statusStr))
		}
		sb.WriteString("\n")
	}

	return strings.TrimSpace(sb.String()), true
}

// -----------------------------------------------------------------------------
// v2.1.0 Tool Execution Handlers (Code Intelligence, Frontier, Security)
// -----------------------------------------------------------------------------

func (t *ToolExecutor) executeASTOutline(args map[string]any) (string, bool) {
	relPath := getString(args, "path", "file_path", "target_file", "file")
	if strings.TrimSpace(relPath) == "" {
		return "Error: path is required", false
	}
	outline, err := codeintel.FormatFileOutline(t.WorkspacePath, relPath)
	if err != nil {
		return fmt.Sprintf("Error formatting AST outline: %v", err), false
	}
	return outline, true
}

func (t *ToolExecutor) executeASTFindCallers(args map[string]any) (string, bool) {
	sym := getString(args, "symbol", "name", "identifier")
	if strings.TrimSpace(sym) == "" {
		return "Error: symbol is required", false
	}
	report, err := codeintel.FindSymbolCallers(t.WorkspacePath, sym)
	if err != nil {
		return fmt.Sprintf("Error finding symbol callers: %v", err), false
	}
	return report, true
}

func (t *ToolExecutor) executeASTEditSymbol(ctx context.Context, args map[string]any) (string, bool) {
	relPath := getString(args, "path", "file_path", "target_file", "file")
	if strings.TrimSpace(relPath) == "" {
		return "Error: path is required", false
	}
	sym := getString(args, "symbol", "name")
	if strings.TrimSpace(sym) == "" {
		return "Error: symbol is required", false
	}
	newCode := getString(args, "new_code", "code", "replacement")

	safePath, err := workspace.ResolveSafePath(t.WorkspacePath, relPath)
	if err != nil {
		return fmt.Sprintf("Error: %v", err), false
	}
	rel, err := filepath.Rel(t.WorkspacePath, safePath)
	if err != nil {
		rel = relPath
	}
	relSlash := filepath.ToSlash(rel)

	var oldContent string
	if existingBytes, err := os.ReadFile(safePath); err == nil {
		oldContent = string(existingBytes)
	}

	t.mu.Lock()
	t.recordSnapshotLocked(relSlash, true, oldContent)
	t.mu.Unlock()

	oldContentRet, updatedContent, callersReport, err := codeintel.EditSymbol(t.WorkspacePath, relSlash, sym, newCode)
	if err != nil {
		return fmt.Sprintf("Error editing symbol %q in %s: %v", sym, relSlash, err), false
	}

	diffStr, adds, dels := ComputeUnifiedDiff(relSlash, oldContentRet, updatedContent)

	t.mu.Lock()
	t.touchFile(relSlash, "modified", false)
	t.recordDiff(relSlash, "modified", diffStr, adds, dels)
	t.mu.Unlock()

	lintFeedback := codeintel.RunPostEditCheck(ctx, t.WorkspacePath, relSlash)

	res := fmt.Sprintf("Successfully edited symbol %q in %s\n\n%s", sym, relSlash, diffStr)
	if callersReport != "" {
		res += "\n\nCross-Repo Callers & References:\n" + callersReport
	}
	if lintFeedback != "" {
		res += "\n\n" + lintFeedback
	}
	return res, true
}

func (t *ToolExecutor) executeASTRenameSymbol(args map[string]any) (string, bool) {
	oldName := getString(args, "old_name", "old")
	newName := getString(args, "new_name", "new")
	if oldName == "" || newName == "" {
		return "Error: old_name and new_name are required", false
	}
	modifiedFiles, count, err := codeintel.RenameSymbolAcrossRepo(t.WorkspacePath, oldName, newName)
	if err != nil {
		return fmt.Sprintf("Error renaming symbol %q to %q: %v", oldName, newName, err), false
	}
	for _, f := range modifiedFiles {
		t.mu.Lock()
		t.touchFile(f, "modified", false)
		t.mu.Unlock()
	}
	if len(modifiedFiles) == 0 {
		return fmt.Sprintf("No occurrences of symbol %q found across repository.", oldName), true
	}
	return fmt.Sprintf("Successfully renamed %q to %q across %d file(s) (%d total replacements):\n- %s",
		oldName, newName, len(modifiedFiles), count, strings.Join(modifiedFiles, "\n- ")), true
}

func (t *ToolExecutor) executeDebugTrace(ctx context.Context, args map[string]any) (string, bool) {
	cmdStr := getString(args, "command", "cmd")
	if strings.TrimSpace(cmdStr) == "" {
		return "Error: command is required", false
	}
	res, err := codeintel.DebugTraceCommand(ctx, t.WorkspacePath, cmdStr)
	if err != nil {
		return fmt.Sprintf("Debug trace error: %v\nOutput: %s", err, res), false
	}
	return res, true
}

func (t *ToolExecutor) executeViewImage(ctx context.Context, args map[string]any) (string, bool) {
	var targets []string
	if single := getString(args, "path", "file_path", "target", "file", "image"); strings.TrimSpace(single) != "" {
		targets = append(targets, strings.TrimSpace(single))
	}
	for _, listKey := range []string{"paths", "files", "images", "targets"} {
		if rawList, ok := args[listKey].([]any); ok {
			for _, item := range rawList {
				if s := strings.TrimSpace(fmt.Sprint(item)); s != "" && s != "<nil>" {
					targets = append(targets, s)
				}
			}
		} else if strList, ok := args[listKey].([]string); ok {
			for _, s := range strList {
				if s = strings.TrimSpace(s); s != "" {
					targets = append(targets, s)
				}
			}
		}
	}

	if len(targets) == 0 {
		return "Error: 'path' or 'paths' parameter is required to view image file(s).", false
	}
	if len(targets) > 6 {
		targets = targets[:6]
	}

	var reports []string
	anySuccess := false
	for _, tgt := range targets {
		if err := t.enforceLocalVisualTargetPath(tgt); err != nil {
			reports = append(reports, fmt.Sprintf("- %s: Error (%v)", tgt, err))
			continue
		}
		rawLocal := strings.TrimSpace(tgt)
		if strings.HasPrefix(rawLocal, "file:///") {
			rawLocal = strings.TrimPrefix(rawLocal, "file:///")
		} else if strings.HasPrefix(rawLocal, "file://") {
			rawLocal = strings.TrimPrefix(rawLocal, "file://")
		}
		var localPath string
		if filepath.IsAbs(rawLocal) {
			localPath = rawLocal
		} else if t.WorkspacePath != "" {
			localPath = filepath.Join(t.WorkspacePath, rawLocal)
		} else {
			localPath, _ = filepath.Abs(rawLocal)
		}
		if !IsSupportedImageExtension(localPath) {
			reports = append(reports, fmt.Sprintf("- %s: Error (unsupported image extension)", tgt))
			continue
		}
		dataURI, mimeType, imgW, imgH, origSz, optSz, err := LoadAndOptimizeImageForVision(localPath, 1568)
		if err != nil {
			reports = append(reports, fmt.Sprintf("- %s: Error (%v)", tgt, err))
			continue
		}
		imgName := filepath.Base(tgt)
		if imgName == "" || imgName == "." || imgName == "/" {
			imgName = "image.jpg"
		}
		t.QueueVisionImage(imgName, dataURI)
		dimInfo := ""
		if imgW > 0 && imgH > 0 {
			dimInfo = fmt.Sprintf(", %dx%d px", imgW, imgH)
		}
		reports = append(reports, fmt.Sprintf("- Loaded local image %s (%s%s, %d KB -> %d KB optimized) into Vision input.",
			filepath.ToSlash(tgt), mimeType, dimInfo, origSz/1024, optSz/1024))
		anySuccess = true
	}

	return strings.Join(reports, "\n"), anySuccess
}

// executeRenderUIWidget validates and records an inline sandboxed HTML/CSS/JS UI widget for the chat feed.
func (t *ToolExecutor) executeRenderUIWidget(args map[string]any) (string, bool) {
	html := strings.TrimSpace(getString(args, "html", "content", "markup"))
	if html == "" {
		return "Error: 'html' is required for render_ui_widget.", false
	}
	title := strings.TrimSpace(getString(args, "title", "name"))
	if title == "" {
		title = "Interactive Widget"
	}
	return fmt.Sprintf("Rendered interactive UI widget '%s' inline in the chat feed.", title), true
}
