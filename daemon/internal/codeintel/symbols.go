package codeintel

import (
	"bufio"
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// SymbolNode represents an extracted code symbol (function, method, struct, etc.).
type SymbolNode struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"` // "function", "method", "struct", "interface", "class", "const", "var"
	Signature string `json:"signature"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
	Doc       string `json:"doc,omitempty"`
}

// -------------------------------------------------------------------------
// #3 & #8 AST Code Graph & AST-Native Refactoring
// -------------------------------------------------------------------------

// ExtractSymbols parses a source file and extracts its symbol declarations.
func ExtractSymbols(wsPath, relPath string) ([]SymbolNode, error) {
	absPath, err := resolveSafePath(wsPath, relPath)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, err
	}

	ext := strings.ToLower(filepath.Ext(relPath))
	if ext == ".go" {
		symbols, parseErr := extractGoSymbols(absPath, data)
		if parseErr == nil && len(symbols) > 0 {
			return symbols, nil
		}
		// A file with a syntax error still yields a partial AST, but go/parser
		// stops at the broken declaration, so the healthy declarations after it
		// are recovered with the structural parser and merged in.
		structural, _ := extractStructuralSymbols(data, ext)
		return mergeSymbols(symbols, structural), nil
	}

	return extractStructuralSymbols(data, ext)
}

// mergeSymbols unions two symbol lists, dropping duplicates by name and start
// line and keeping the widest line range for any duplicate.
func mergeSymbols(primary, secondary []SymbolNode) []SymbolNode {
	if len(secondary) == 0 {
		return primary
	}

	merged := make([]SymbolNode, 0, len(primary)+len(secondary))
	seen := make(map[string]int, len(merged))
	add := func(s SymbolNode) {
		key := fmt.Sprintf("%s:%d", s.Name, s.StartLine)
		if pos, ok := seen[key]; ok {
			if s.EndLine > merged[pos].EndLine {
				merged[pos] = s
			}
			return
		}
		seen[key] = len(merged)
		merged = append(merged, s)
	}

	for _, s := range primary {
		add(s)
	}
	for _, s := range secondary {
		add(s)
	}
	return merged
}

// extractGoSymbols uses go/parser and go/ast for high-fidelity Go symbol extraction.
// When data contains syntax errors it returns the symbols that could still be
// recovered together with the parse error.
func extractGoSymbols(absPath string, data []byte) ([]SymbolNode, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, absPath, data, parser.ParseComments)
	if node == nil {
		return nil, err
	}

	var symbols []SymbolNode
	lines := strings.Split(string(data), "\n")

	for _, decl := range node.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			startLine := fset.Position(d.Pos()).Line
			endLine := fset.Position(d.End()).Line
			kind := "function"
			name := d.Name.Name

			if d.Recv != nil && len(d.Recv.List) > 0 {
				kind = "method"
				recvType := formatGoReceiver(d.Recv.List[0].Type)
				if recvType != "" {
					name = recvType + "." + d.Name.Name
				}
			}

			sig := getGoFunctionSignature(data, fset, d, lines, startLine)
			var doc string
			if d.Doc != nil {
				doc = strings.TrimSpace(d.Doc.Text())
			}

			symbols = append(symbols, SymbolNode{
				Name:      name,
				Kind:      kind,
				Signature: sig,
				StartLine: startLine,
				EndLine:   endLine,
				Doc:       doc,
			})

		case *ast.GenDecl:
			var genDoc string
			if d.Doc != nil {
				genDoc = strings.TrimSpace(d.Doc.Text())
			}

			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					startLine := fset.Position(s.Pos()).Line
					endLine := fset.Position(s.End()).Line
					kind := "type"
					switch s.Type.(type) {
					case *ast.StructType:
						kind = "struct"
					case *ast.InterfaceType:
						kind = "interface"
					}

					doc := genDoc
					if s.Doc != nil {
						doc = strings.TrimSpace(s.Doc.Text())
					}

					sig := getLineFromSlice(lines, startLine)
					symbols = append(symbols, SymbolNode{
						Name:      s.Name.Name,
						Kind:      kind,
						Signature: sig,
						StartLine: startLine,
						EndLine:   endLine,
						Doc:       doc,
					})

				case *ast.ValueSpec:
					kind := "var"
					if d.Tok == token.CONST {
						kind = "const"
					}
					startLine := fset.Position(s.Pos()).Line
					endLine := fset.Position(s.End()).Line
					doc := genDoc
					if s.Doc != nil {
						doc = strings.TrimSpace(s.Doc.Text())
					}

					for _, id := range s.Names {
						sig := getLineFromSlice(lines, startLine)
						symbols = append(symbols, SymbolNode{
							Name:      id.Name,
							Kind:      kind,
							Signature: sig,
							StartLine: startLine,
							EndLine:   endLine,
							Doc:       doc,
						})
					}
				}
			}
		}
	}

	// Error-recovered declarations can report an End position before their start.
	for i := range symbols {
		if symbols[i].EndLine < symbols[i].StartLine {
			symbols[i].EndLine = symbols[i].StartLine
		}
	}

	return symbols, err
}

// formatGoReceiver renders the receiver type of a method, e.g. "(*Server)" or
// "(Server)" — generic receivers such as *Store[T] keep their type arguments.
func formatGoReceiver(expr ast.Expr) string {
	name := strings.TrimSpace(types.ExprString(expr))
	if name == "" {
		return ""
	}
	return "(" + name + ")"
}

func getGoFunctionSignature(data []byte, fset *token.FileSet, d *ast.FuncDecl, lines []string, startLine int) string {
	if d.Body != nil {
		startOffset := fset.Position(d.Pos()).Offset
		bodyOffset := fset.Position(d.Body.Lbrace).Offset
		if startOffset >= 0 && bodyOffset <= len(data) && startOffset < bodyOffset {
			raw := string(data[startOffset:bodyOffset])
			raw = strings.TrimSpace(raw)
			raw = strings.Join(strings.Fields(raw), " ")
			return raw
		}
	}
	return getLineFromSlice(lines, startLine)
}

func getLineFromSlice(lines []string, lineNum int) string {
	if lineNum >= 1 && lineNum <= len(lines) {
		return strings.TrimSpace(lines[lineNum-1])
	}
	return ""
}

// extractStructuralSymbols handles Python indentation tracking and JS/TS/Rust/C brace tracking.
func extractStructuralSymbols(data []byte, ext string) ([]SymbolNode, error) {
	content := string(data)
	lines := strings.Split(content, "\n")
	// A trailing newline yields a phantom final empty line; drop it so that
	// end-line clamping reports real source lines.
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}

	if ext == ".py" {
		return extractPythonSymbols(lines)
	}

	return extractBraceSymbols(lines, ext)
}

func countIndent(line string) int {
	indent := 0
	for _, r := range line {
		if r == ' ' {
			indent++
		} else if r == '\t' {
			indent += 4
		} else {
			break
		}
	}
	return indent
}

var (
	pyDefRegex   = regexp.MustCompile(`^[ \t]*(?:async\s+)?def\s+([a-zA-Z0-9_]+)\s*\(`)
	pyClassRegex = regexp.MustCompile(`^[ \t]*class\s+([a-zA-Z0-9_]+)`)
)

func extractPythonSymbols(lines []string) ([]SymbolNode, error) {
	var symbols []SymbolNode

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		var symName string
		var kind string

		if m := pyDefRegex.FindStringSubmatch(line); len(m) > 1 {
			symName = m[1]
			kind = "function"
			if countIndent(line) > 0 {
				kind = "method"
			}
		} else if m := pyClassRegex.FindStringSubmatch(line); len(m) > 1 {
			symName = m[1]
			kind = "class"
		}

		if symName == "" {
			continue
		}

		baseIndent := countIndent(line)
		startLine := i + 1
		sig := trimmed

		// Scan for end line based on indentation
		endLine := startLine
		lastNonEmpty := startLine

		for j := i + 1; j < len(lines); j++ {
			subTrim := strings.TrimSpace(lines[j])
			if subTrim == "" || strings.HasPrefix(subTrim, "#") {
				continue
			}
			if countIndent(lines[j]) <= baseIndent {
				// Block has finished
				break
			}
			lastNonEmpty = j + 1
		}
		endLine = lastNonEmpty

		// Extract docstring if present on immediately following lines
		var doc string
		if i+1 < len(lines) {
			nextTrim := strings.TrimSpace(lines[i+1])
			if strings.HasPrefix(nextTrim, `"""`) || strings.HasPrefix(nextTrim, `'''`) {
				quote := nextTrim[:3]
				var docLines []string
				rest := nextTrim[3:]
				if idx := strings.Index(rest, quote); idx >= 0 {
					doc = strings.TrimSpace(rest[:idx])
				} else {
					docLines = append(docLines, rest)
					for k := i + 2; k < len(lines) && k <= endLine; k++ {
						kLine := lines[k]
						if idx := strings.Index(kLine, quote); idx >= 0 {
							docLines = append(docLines, kLine[:idx])
							break
						}
						docLines = append(docLines, kLine)
					}
					doc = strings.TrimSpace(strings.Join(docLines, "\n"))
				}
			}
		}

		symbols = append(symbols, SymbolNode{
			Name:      symName,
			Kind:      kind,
			Signature: sig,
			StartLine: startLine,
			EndLine:   endLine,
			Doc:       doc,
		})
	}

	return symbols, nil
}

var (
	braceFuncRegex = regexp.MustCompile(`(?:^|[ \t]+)(?:export\s+)?(?:default\s+)?(?:async\s+)?function\s*\*?\s*([a-zA-Z0-9_$]+)`)
	braceClassReg  = regexp.MustCompile(`(?:^|[ \t]+)(?:export\s+)?class\s+([a-zA-Z0-9_$]+)`)
	braceInterReg  = regexp.MustCompile(`(?:^|[ \t]+)(?:export\s+)?interface\s+([a-zA-Z0-9_$]+)`)
	braceStructReg = regexp.MustCompile(`(?:^|[ \t]+)(?:pub(?:\([^)]*\))?\s+)?(?:struct|enum|trait)\s+([a-zA-Z0-9_]+)`)
	braceImplReg   = regexp.MustCompile(`(?:^|[ \t]+)impl(?:\s+<[^>]*>)?\s+([a-zA-Z0-9_]+)`)
	braceRustFn    = regexp.MustCompile(`(?:^|[ \t]+)(?:pub(?:\([^)]*\))?\s+)?(?:async\s+)?fn\s+([a-zA-Z0-9_]+)`)
	braceConstFn   = regexp.MustCompile(`(?:^|[ \t]+)(?:export\s+)?(?:const|let|var)\s+([a-zA-Z0-9_$]+)\s*=\s*(?:async\s*)?(?:\([^)]*\)|[a-zA-Z0-9_$]+)\s*=>`)
	braceGoFunc    = regexp.MustCompile(`(?:^|[ \t])func\s+(?:\(([^)]*)\)\s*)?([a-zA-Z0-9_]+)`)
)

// parseGoFuncLine derives the symbol name and kind from a Go func declaration
// line. It is only used by the structural fallback, when the AST parser could
// not read the file at all; methods are named the same way the AST path names
// them, e.g. "(*Server).Start".
func parseGoFuncLine(line string) (name, kind string) {
	m := braceGoFunc.FindStringSubmatch(line)
	if len(m) < 3 || m[2] == "" {
		return "", ""
	}
	name = m[2]
	if strings.TrimSpace(m[1]) == "" {
		return name, "function"
	}

	// Receiver spec is "<name> <type>" or just "<type>" for unnamed receivers.
	recvType := strings.TrimSpace(m[1])
	if fields := strings.Fields(recvType); len(fields) >= 2 {
		recvType = fields[len(fields)-1]
	}
	return "(" + recvType + ")." + name, "method"
}

func extractBraceSymbols(lines []string, ext string) ([]SymbolNode, error) {
	var symbols []SymbolNode

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") {
			continue
		}

		var symName string
		var kind string

		if ext == ".go" {
			symName, kind = parseGoFuncLine(line)
		} else if m := braceFuncRegex.FindStringSubmatch(line); len(m) > 1 {
			symName = m[1]
			kind = "function"
		} else if m := braceRustFn.FindStringSubmatch(line); len(m) > 1 {
			symName = m[1]
			kind = "function"
		} else if m := braceConstFn.FindStringSubmatch(line); len(m) > 1 {
			symName = m[1]
			kind = "function"
		} else if m := braceClassReg.FindStringSubmatch(line); len(m) > 1 {
			symName = m[1]
			kind = "class"
		} else if m := braceInterReg.FindStringSubmatch(line); len(m) > 1 {
			symName = m[1]
			kind = "interface"
		} else if m := braceStructReg.FindStringSubmatch(line); len(m) > 1 {
			symName = m[1]
			kind = "struct"
		} else if m := braceImplReg.FindStringSubmatch(line); len(m) > 1 {
			symName = m[1]
			kind = "struct"
		}

		if symName == "" {
			continue
		}

		startLine := i + 1
		sig := trimmed

		// Track braces to find end line
		braceCount := 0
		foundOpen := false
		endLine := startLine

		for j := i; j < len(lines); j++ {
			cleanLine := removeStringsAndComments(lines[j])
			for _, r := range cleanLine {
				if r == '{' {
					braceCount++
					foundOpen = true
				} else if r == '}' {
					braceCount--
				}
			}
			if foundOpen && braceCount <= 0 {
				endLine = j + 1
				break
			}
			// A declaration that terminates with a semicolon before any opening
			// brace has no body of its own (Rust trait methods, TS overloads,
			// C/Go prototypes) — do not swallow the following block.
			if !foundOpen && strings.Contains(cleanLine, ";") {
				endLine = j + 1
				break
			}
			if j == len(lines)-1 {
				endLine = len(lines)
			}
		}

		// Look for doc comments immediately preceding startLine
		var docLines []string
		for k := i - 1; k >= 0; k-- {
			pTrim := strings.TrimSpace(lines[k])
			if strings.HasPrefix(pTrim, "//") {
				docLines = append([]string{strings.TrimSpace(strings.TrimPrefix(pTrim, "//"))}, docLines...)
			} else if strings.HasPrefix(pTrim, "/*") || strings.HasPrefix(pTrim, "*") || strings.HasSuffix(pTrim, "*/") {
				cleaned := strings.Trim(pTrim, "/* ")
				docLines = append([]string{cleaned}, docLines...)
			} else {
				break
			}
		}
		doc := strings.Join(docLines, "\n")

		symbols = append(symbols, SymbolNode{
			Name:      symName,
			Kind:      kind,
			Signature: sig,
			StartLine: startLine,
			EndLine:   endLine,
			Doc:       doc,
		})
	}

	return symbols, nil
}

func removeStringsAndComments(line string) string {
	var sb strings.Builder
	inQuote := byte(0)
	runes := []byte(line)

	for i := 0; i < len(runes); i++ {
		b := runes[i]
		if inQuote != 0 {
			// A quote is only escaped by an odd number of preceding backslashes,
			// so `"C:\\"` still closes the string literal.
			if b == inQuote && !isEscapedQuote(runes, i) {
				inQuote = 0
			}
			continue
		}
		if b == '"' || b == '\'' || b == '`' {
			inQuote = b
			continue
		}
		if b == '/' && i+1 < len(runes) && runes[i+1] == '/' {
			break
		}
		// Single-line block comment: skip it entirely so braces inside are ignored.
		// (Multi-line block comments are not tracked across lines.)
		if b == '/' && i+1 < len(runes) && runes[i+1] == '*' {
			end := bytes.Index(runes[i+2:], []byte("*/"))
			if end < 0 {
				break
			}
			i += 2 + end + 1
			continue
		}
		sb.WriteByte(b)
	}
	return sb.String()
}

// isEscapedQuote reports whether the quote at index i is prefixed by an odd
// number of backslashes.
func isEscapedQuote(data []byte, i int) bool {
	backslashes := 0
	for k := i - 1; k >= 0 && data[k] == '\\'; k-- {
		backslashes++
	}
	return backslashes%2 == 1
}

// FormatFileOutline returns a readable AST outline of symbols in relPath.
func FormatFileOutline(wsPath, relPath string) (string, error) {
	symbols, err := ExtractSymbols(wsPath, relPath)
	if err != nil {
		return "", err
	}

	if len(symbols) == 0 {
		return fmt.Sprintf("File Outline: %s (no symbols found)", relPath), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("File Outline: %s (%d symbols)\n", relPath, len(symbols)))
	for _, sym := range symbols {
		sb.WriteString(fmt.Sprintf("  - [%s] %s (lines %d-%d)\n", sym.Kind, sym.Name, sym.StartLine, sym.EndLine))
		if sym.Doc != "" {
			firstLine := strings.Split(sym.Doc, "\n")[0]
			sb.WriteString(fmt.Sprintf("      Doc: %s\n", firstLine))
		}
	}

	return strings.TrimRight(sb.String(), "\n"), nil
}

// isIgnoredDir returns true for common directories that should be skipped during repo walks.
func isIgnoredDir(name string) bool {
	switch name {
	case ".git", "node_modules", "target", "dist", ".panj", "vendor", "build", "bin", "obj", ".idea", ".vscode", "__pycache__":
		return true
	default:
		return false
	}
}

// isCodeFile checks if a file extension represents code or text for indexing.
func isCodeFile(ext string) bool {
	switch ext {
	case ".go", ".py", ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs", ".rs", ".c", ".cpp", ".h", ".hpp", ".html", ".css", ".json", ".yaml", ".yml", ".md", ".toml", ".sql":
		return true
	default:
		return false
	}
}

// FindSymbolCallers finds all definitions and call/reference sites of symbolName in wsPath.
func FindSymbolCallers(wsPath, symbolName string) (string, error) {
	if symbolName == "" {
		return "", fmt.Errorf("symbol name cannot be empty")
	}

	cleanWs, err := filepath.Abs(wsPath)
	if err != nil {
		return "", err
	}

	wordRegex, err := regexp.Compile(`\b` + regexp.QuoteMeta(symbolName) + `\b`)
	if err != nil {
		return "", err
	}

	type matchLocation struct {
		file string
		line int
		text string
	}

	var definitions []matchLocation
	var references []matchLocation

	err = filepath.Walk(cleanWs, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if info.IsDir() {
			if isIgnoredDir(info.Name()) {
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if !isCodeFile(ext) {
			return nil
		}

		rel, err := filepath.Rel(cleanWs, path)
		if err != nil {
			rel = path
		}
		rel = filepath.ToSlash(rel)

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		if !wordRegex.Match(data) {
			return nil
		}

		// Extract symbols to distinguish definitions from calls
		symbols, _ := ExtractSymbols(cleanWs, rel)
		defLines := make(map[int]bool)
		for _, s := range symbols {
			if matchesSymbolName(s.Name, symbolName) {
				defLines[s.StartLine] = true
				definitions = append(definitions, matchLocation{
					file: rel,
					line: s.StartLine,
					text: s.Signature,
				})
			}
		}

		// Scan lines for references
		scanner := bufio.NewScanner(bytes.NewReader(data))
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			lineText := scanner.Text()
			if wordRegex.MatchString(lineText) {
				if !defLines[lineNum] {
					references = append(references, matchLocation{
						file: rel,
						line: lineNum,
						text: strings.TrimSpace(lineText),
					})
				}
			}
		}

		return nil
	})

	if err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("=== AST Code Graph & Callers Report for '%s' ===\n", symbolName))

	if len(definitions) == 0 && len(references) == 0 {
		sb.WriteString("No definitions or references found in workspace.\n")
		return sb.String(), nil
	}

	sb.WriteString(fmt.Sprintf("Definitions (%d found):\n", len(definitions)))
	for _, d := range definitions {
		sb.WriteString(fmt.Sprintf("  - %s:%d: %s\n", d.file, d.line, d.text))
	}

	sb.WriteString(fmt.Sprintf("References (%d found):\n", len(references)))
	for _, r := range references {
		sb.WriteString(fmt.Sprintf("  - %s:%d: %s\n", r.file, r.line, r.text))
	}

	return sb.String(), nil
}

// matchesSymbolName tests whether symName matches the target symbolName.
func matchesSymbolName(symName, target string) bool {
	if symName == target {
		return true
	}
	if strings.EqualFold(symName, target) {
		return true
	}
	// Receiver or dot notation: (*Server).handleChat or Server.handleChat
	if idx := strings.LastIndex(symName, "."); idx >= 0 {
		methodName := symName[idx+1:]
		if methodName == target || strings.EqualFold(methodName, target) {
			return true
		}
	}
	if strings.HasSuffix(strings.ToLower(symName), "."+strings.ToLower(target)) {
		return true
	}
	return false
}
