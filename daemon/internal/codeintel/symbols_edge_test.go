package codeintel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// extractFromSource writes source into a temp workspace under filename and
// returns the parsed symbols.
func extractFromSource(t *testing.T, filename, source string) []SymbolNode {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, filename), []byte(source), 0o644); err != nil {
		t.Fatalf("write %s: %v", filename, err)
	}
	symbols, err := ExtractSymbols(dir, filename)
	if err != nil {
		t.Fatalf("ExtractSymbols(%s) returned error: %v", filename, err)
	}
	return symbols
}

// symbolsNamed returns every symbol with the given name (bracket-language
// files can legitimately contain several definitions with the same name).
func symbolsNamed(symbols []SymbolNode, name string) []SymbolNode {
	var out []SymbolNode
	for _, s := range symbols {
		if s.Name == name {
			out = append(out, s)
		}
	}
	return out
}

// symbolNames lists all symbol names, useful in failure messages.
func symbolNames(symbols []SymbolNode) []string {
	names := make([]string, 0, len(symbols))
	for _, s := range symbols {
		names = append(names, s.Name)
	}
	return names
}

type wantSymbol struct {
	name       string
	kind       string
	startLine  int
	endLine    int
	sigContain string
	docContain string
}

// assertSymbols checks that every wanted symbol exists with the expected kind,
// line range, signature fragment and doc fragment.
func assertSymbols(t *testing.T, symbols []SymbolNode, wants []wantSymbol) {
	t.Helper()
	for _, want := range wants {
		matches := symbolsNamed(symbols, want.name)
		if len(matches) == 0 {
			t.Errorf("symbol %q not found (got %v)", want.name, symbolNames(symbols))
			continue
		}
		sym := matches[0]
		if want.kind != "" && sym.Kind != want.kind {
			t.Errorf("%s: kind = %q, want %q", want.name, sym.Kind, want.kind)
		}
		if want.startLine != 0 && sym.StartLine != want.startLine {
			t.Errorf("%s: StartLine = %d, want %d", want.name, sym.StartLine, want.startLine)
		}
		if want.endLine != 0 && sym.EndLine != want.endLine {
			t.Errorf("%s: EndLine = %d, want %d", want.name, sym.EndLine, want.endLine)
		}
		if sym.EndLine < sym.StartLine {
			t.Errorf("%s: EndLine %d precedes StartLine %d", want.name, sym.EndLine, sym.StartLine)
		}
		if want.sigContain != "" && !strings.Contains(sym.Signature, want.sigContain) {
			t.Errorf("%s: signature %q does not contain %q", want.name, sym.Signature, want.sigContain)
		}
		if want.docContain != "" && !strings.Contains(sym.Doc, want.docContain) {
			t.Errorf("%s: doc %q does not contain %q", want.name, sym.Doc, want.docContain)
		}
	}
}

func TestExtractSymbolsGoEdgeCases(t *testing.T) {
	source := `package edge

// Map transforms items.
func Map[T any, U any](in []T, f func(T) U) []U {
	return nil
}

type Store[T any] struct{ items []T }

func (s *Store[T]) Get(i int) T {
	var zero T
	return zero
}

func (p *Pair[K, V]) Swap() {}

const (
	Alpha = 1
	Beta  = 2
)

var x, y int = 1, 2

type Alias = string

func ExternalDecl()

func Long(
	a int,
	b int,
) error {
	return nil
}
`
	symbols := extractFromSource(t, "edge.go", source)

	if len(symbols) != 11 {
		t.Errorf("expected 11 symbols, got %d: %v", len(symbols), symbolNames(symbols))
	}

	assertSymbols(t, symbols, []wantSymbol{
		{
			name:       "Map",
			kind:       "function",
			startLine:  4,
			endLine:    6,
			sigContain: "func Map[T any, U any](in []T, f func(T) U) []U",
			docContain: "Map transforms items.",
		},
		{name: "Store", kind: "struct", startLine: 8, endLine: 8, sigContain: "type Store[T any] struct"},
		{name: "(*Store[T]).Get", kind: "method", startLine: 10, endLine: 13},
		{name: "(*Pair[K, V]).Swap", kind: "method", startLine: 15, endLine: 15},
		{name: "Alpha", kind: "const", startLine: 18, endLine: 18, sigContain: "Alpha = 1"},
		{name: "Beta", kind: "const", startLine: 19, endLine: 19},
		{name: "x", kind: "var", startLine: 22, endLine: 22, sigContain: "var x, y int = 1, 2"},
		{name: "y", kind: "var", startLine: 22, endLine: 22, sigContain: "var x, y int = 1, 2"},
		{name: "Alias", kind: "type", startLine: 24, endLine: 24, sigContain: "type Alias = string"},
		// A declaration without a body must still produce a single-line symbol.
		{name: "ExternalDecl", kind: "function", startLine: 26, endLine: 26, sigContain: "func ExternalDecl()"},
		{name: "Long", kind: "function", startLine: 28, endLine: 33, sigContain: "func Long("},
	})

	// Multi-line signatures are collapsed onto a single line.
	long := symbolsNamed(symbols, "Long")
	if len(long) == 1 && strings.Contains(long[0].Signature, "\n") {
		t.Errorf("expected collapsed signature, got %q", long[0].Signature)
	}
}

func TestExtractSymbolsGoRecoveryAndDegenerateInputs(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		wants    []wantSymbol
		wantNone bool
	}{
		{
			name: "syntax error keeps the healthy declarations",
			source: `package broken

func Broken( {
}

func After() {}
`,
			wants: []wantSymbol{
				{name: "Broken", kind: "function", startLine: 3},
				{name: "After", kind: "function", startLine: 6, endLine: 6},
			},
		},
		{
			name: "unbalanced braces still yield symbols",
			source: `package broken

func Open() {
	if true {
`,
			wants: []wantSymbol{
				{name: "Open", kind: "function", startLine: 3, endLine: 4},
			},
		},
		{
			name: "method in a broken file keeps its receiver",
			source: `package broken

func (s *Server) Start() error {
	return nil
}

func oops(
`,
			wants: []wantSymbol{
				{name: "(*Server).Start", kind: "method", startLine: 3, endLine: 5},
			},
		},
		{
			name:     "package declaration only",
			source:   "package empty\n",
			wantNone: true,
		},
		{
			name:     "empty file",
			source:   "",
			wantNone: true,
		},
		{
			name:     "not go source at all",
			source:   "this is not go source at all\n",
			wantNone: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			symbols := extractFromSource(t, "recover.go", tc.source)
			if tc.wantNone {
				if len(symbols) != 0 {
					t.Fatalf("expected no symbols, got %v", symbolNames(symbols))
				}
				return
			}
			assertSymbols(t, symbols, tc.wants)
		})
	}
}

func TestExtractSymbolsPythonEdgeCases(t *testing.T) {
	source := `import os

@decorator
async def fetch(url):
    '''Single quoted doc.'''
    return url

class Outer:
    class Inner:
        def deep(self):
            """Inline doc."""
            return 1

    def outer(self):
        return 2

def with_tabs():
	x = 1
	return x

def one_liner(): return 42
` + "# trailing comment only\n"

	symbols := extractFromSource(t, "edge.py", source)

	assertSymbols(t, symbols, []wantSymbol{
		{name: "fetch", kind: "function", startLine: 4, endLine: 6, docContain: "Single quoted doc."},
		{name: "Outer", kind: "class", startLine: 8, endLine: 15},
		{name: "Inner", kind: "class", startLine: 9, endLine: 12},
		{name: "deep", kind: "method", startLine: 10, endLine: 12, docContain: "Inline doc."},
		{name: "outer", kind: "method", startLine: 14, endLine: 15},
		{name: "with_tabs", kind: "function", startLine: 17, endLine: 19},
		{name: "one_liner", kind: "function", startLine: 21, endLine: 21},
	})

	if len(symbols) != 7 {
		t.Errorf("expected 7 symbols, got %d: %v", len(symbols), symbolNames(symbols))
	}
	// Decorators, imports and comments must not become symbols.
	for _, unwanted := range []string{"os", "decorator", "trailing"} {
		if got := symbolsNamed(symbols, unwanted); len(got) != 0 {
			t.Errorf("unexpected symbol %q in %v", unwanted, symbolNames(symbols))
		}
	}
}

func TestExtractBraceSymbolsEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		source   string
		wants    []wantSymbol
		wantNone bool
	}{
		{
			name:     "typescript interface, class with brace in string, arrow and default export",
			filename: "client.ts",
			source: `// Leading doc comment
export interface Options {
    url: string;
}

/* block doc */
export class Client {
    connect() {
        const s = "brace { inside string";
        return s;
    }
}

export const handler = (req: any) => {
    return req;
};

export default function main() {
    // comment with } brace
    /* } */
    return 1;
}
`,
			wants: []wantSymbol{
				{name: "Options", kind: "interface", startLine: 2, endLine: 4, docContain: "Leading doc comment"},
				{name: "Client", kind: "class", startLine: 7, endLine: 12, docContain: "block doc"},
				{name: "handler", kind: "function", startLine: 14, endLine: 16},
				{name: "main", kind: "function", startLine: 18, endLine: 22},
			},
		},
		{
			name:     "unterminated block ends on the last line",
			filename: "open.js",
			source: `function unterminated() {
    if (true) {
`,
			wants: []wantSymbol{
				{name: "unterminated", kind: "function", startLine: 1, endLine: 2},
			},
		},
		{
			name:     "rust struct, trait method without body, async fn and enum",
			filename: "lib.rs",
			source: `pub struct Config {
    pub host: String,
}

pub trait Runner {
    fn run(&self);
}

impl<T> Runner for Config {
    fn run(&self) {}
}

pub async fn startup() -> Result<(), ()> {
    Ok(())
}

enum Mode { Fast, Slow }
`,
			wants: []wantSymbol{
				{name: "Config", kind: "struct", startLine: 1, endLine: 3},
				{name: "Runner", kind: "struct", startLine: 5, endLine: 7},
				{name: "startup", kind: "function", startLine: 13, endLine: 15},
				{name: "Mode", kind: "struct", startLine: 17, endLine: 17},
			},
		},
		{
			name:     "typescript overload signature without a body does not swallow the next block",
			filename: "api.ts",
			source: `export function compute(a: number): number;

export function compute(a: number): number {
    return a * 2;
}
`,
			wants: []wantSymbol{
				{name: "compute", kind: "function", startLine: 1, endLine: 1},
			},
		},
		{
			name:     "comments and strings only",
			filename: "noise.js",
			source: `// function fake() {
/* class NotReal { */
const label = "function alsoFake() {";
`,
			wantNone: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			symbols := extractFromSource(t, tc.filename, tc.source)
			if tc.wantNone {
				if len(symbols) != 0 {
					t.Fatalf("expected no symbols, got %v", symbolNames(symbols))
				}
				return
			}
			assertSymbols(t, symbols, tc.wants)
		})
	}
}

func TestExtractBraceSymbolsTraitMethodLineRange(t *testing.T) {
	// A body-less Rust trait method must end on its own line instead of
	// absorbing the following impl block.
	source := `pub trait Runner {
    fn run(&self);
}

impl<T> Runner for Config {
    fn run(&self) {}
}
`
	symbols := extractFromSource(t, "trait.rs", source)
	runs := symbolsNamed(symbols, "run")
	if len(runs) != 2 {
		t.Fatalf("expected 2 run symbols, got %d: %v", len(runs), symbolNames(symbols))
	}
	if runs[0].StartLine != 2 || runs[0].EndLine != 2 {
		t.Errorf("trait method range = %d-%d, want 2-2", runs[0].StartLine, runs[0].EndLine)
	}
	if runs[1].StartLine != 6 || runs[1].EndLine != 6 {
		t.Errorf("impl method range = %d-%d, want 6-6", runs[1].StartLine, runs[1].EndLine)
	}
}

func TestExtractBraceSymbolsOverloadSignature(t *testing.T) {
	source := `export function compute(a: number): number;

export function compute(a: number): number {
    return a * 2;
}
`
	symbols := extractFromSource(t, "overload.ts", source)
	computes := symbolsNamed(symbols, "compute")
	if len(computes) != 2 {
		t.Fatalf("expected 2 compute symbols, got %d: %v", len(computes), symbolNames(symbols))
	}
	if computes[0].StartLine != 1 || computes[0].EndLine != 1 {
		t.Errorf("overload signature range = %d-%d, want 1-1", computes[0].StartLine, computes[0].EndLine)
	}
	if computes[1].StartLine != 3 || computes[1].EndLine != 5 {
		t.Errorf("implementation range = %d-%d, want 3-5", computes[1].StartLine, computes[1].EndLine)
	}
}

func TestRemoveStringsAndComments(t *testing.T) {
	tests := []struct {
		name  string
		line  string
		want  string
		check bool
	}{
		{
			name: "braces inside double quoted string",
			line: `const s = "brace { inside string";`,
			want: "const s = ;",
		},
		{
			name: "braces inside single quoted string",
			line: `return '{' + '}';`,
			want: "return  + ;",
		},
		{
			name: "braces inside template literal",
			line: "const t = `} template {`; code();",
			want: "const t = ; code();",
		},
		{
			name: "escaped quote inside string",
			line: `f("a\"b") {`,
			want: "f() {",
		},
		{
			name: "escaped backslash before the closing quote",
			line: `p = "C:\\" + x`,
			want: "p =  + x",
		},
		{
			name: "line comment is stripped",
			line: `if (x) { // tail }`,
			want: "if (x) { ",
		},
		{
			name: "single line block comment is stripped",
			line: `/* open { */ code();`,
			want: " code();",
		},
		{
			name: "unterminated block comment drops the rest of the line",
			line: `code(); /* dangling {`,
			want: "code(); ",
		},
		{
			name: "url-like slashes are not a comment",
			line: `url = "http://example.com" ; tail()`,
			want: "url =  ; tail()",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := removeStringsAndComments(tc.line); got != tc.want {
				t.Errorf("removeStringsAndComments(%q) = %q, want %q", tc.line, got, tc.want)
			}
		})
	}
}

func TestMatchesSymbolName(t *testing.T) {
	tests := []struct {
		name   string
		sym    string
		target string
		want   bool
	}{
		{name: "exact match", sym: "Start", target: "Start", want: true},
		{name: "case insensitive match", sym: "start", target: "Start", want: true},
		{name: "pointer receiver method", sym: "(*Server).Start", target: "Start", want: true},
		{name: "pointer receiver method other case", sym: "(*Server).Start", target: "START", want: true},
		{name: "dot notation receiver", sym: "Server.start", target: "Start", want: true},
		{name: "receiver name does not match method", sym: "(*Server).Start", target: "Server", want: false},
		{name: "prefix is not a match", sym: "Restart", target: "Start", want: false},
		{name: "suffix is not a match", sym: "StartNow", target: "Start", want: false},
		{name: "empty symbol name", sym: "", target: "Start", want: false},
		{name: "empty target name", sym: "Handler", target: "", want: false},
		{name: "bare method name matches receiver form", sym: "Start", target: "(*Server).Start", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchesSymbolName(tc.sym, tc.target); got != tc.want {
				t.Errorf("matchesSymbolName(%q, %q) = %v, want %v", tc.sym, tc.target, got, tc.want)
			}
		})
	}
}

func TestResolveSafePathEdgeCases(t *testing.T) {
	ws := t.TempDir()
	wsAbs, err := filepath.Abs(ws)
	if err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.go")

	tests := []struct {
		name        string
		wsPath      string
		relPath     string
		want        string
		wantErr     bool
		errContains string
	}{
		{name: "relative file inside workspace", wsPath: ws, relPath: "pkg/main.go", want: filepath.Join(wsAbs, "pkg", "main.go")},
		{name: "nested relative path is cleaned", wsPath: ws, relPath: "pkg/./sub/../main.go", want: filepath.Join(wsAbs, "pkg", "main.go")},
		{name: "empty relative path resolves to the workspace root", wsPath: ws, relPath: "", want: wsAbs},
		{name: "absolute path inside workspace", wsPath: ws, relPath: filepath.Join(wsAbs, "a.go"), want: filepath.Join(wsAbs, "a.go")},
		{name: "parent directory escape", wsPath: ws, relPath: "..", wantErr: true, errContains: "escapes workspace root"},
		{name: "sibling directory escape", wsPath: ws, relPath: "../outside.go", wantErr: true, errContains: "escapes workspace root"},
		{name: "nested traversal escape", wsPath: ws, relPath: "pkg/../../x.go", wantErr: true, errContains: "escapes workspace root"},
		{name: "absolute path outside workspace", wsPath: ws, relPath: outside, wantErr: true, errContains: "escapes workspace root"},
		{name: "empty workspace path", wsPath: "", relPath: "a.go", wantErr: true, errContains: "workspace path cannot be empty"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveSafePath(tc.wsPath, tc.relPath)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got path %q", got)
				}
				if tc.errContains != "" && !strings.Contains(err.Error(), tc.errContains) {
					t.Errorf("error %q does not contain %q", err, tc.errContains)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("resolveSafePath(%q, %q) = %q, want %q", tc.wsPath, tc.relPath, got, tc.want)
			}
		})
	}
}

func TestCountIndent(t *testing.T) {
	tests := []struct {
		name string
		line string
		want int
	}{
		{name: "no indentation", line: "def f():", want: 0},
		{name: "spaces", line: "    x = 1", want: 4},
		{name: "single tab counts as four", line: "\tx = 1", want: 4},
		{name: "mixed tabs and spaces", line: "\t  x = 1", want: 6},
		{name: "empty line", line: "", want: 0},
		{name: "only whitespace", line: "   ", want: 3},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := countIndent(tc.line); got != tc.want {
				t.Errorf("countIndent(%q) = %d, want %d", tc.line, got, tc.want)
			}
		})
	}
}

func TestTruncateString(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		maxLen int
		want   string
	}{
		{name: "shorter than limit is trimmed only", input: "  hello  ", maxLen: 10, want: "hello"},
		{name: "exactly at limit", input: "abcde", maxLen: 5, want: "abcde"},
		{name: "longer than limit is truncated", input: "abcdefgh", maxLen: 3, want: "abc\n... [truncated]"},
		{name: "empty input", input: "", maxLen: 4, want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := truncateString(tc.input, tc.maxLen); got != tc.want {
				t.Errorf("truncateString(%q, %d) = %q, want %q", tc.input, tc.maxLen, got, tc.want)
			}
		})
	}
}

func TestMergeSymbols(t *testing.T) {
	astSym := SymbolNode{Name: "Start", Kind: "method", StartLine: 10, EndLine: 10, Doc: "from ast"}
	structuralSym := SymbolNode{Name: "Start", Kind: "method", StartLine: 10, EndLine: 14}
	otherSym := SymbolNode{Name: "Stop", Kind: "function", StartLine: 20, EndLine: 24}

	tests := []struct {
		name      string
		primary   []SymbolNode
		secondary []SymbolNode
		wantNames []string
		wantEnd   map[string]int
	}{
		{
			name:      "empty secondary returns primary as-is",
			primary:   []SymbolNode{astSym},
			secondary: nil,
			wantNames: []string{"Start"},
			wantEnd:   map[string]int{"Start": 10},
		},
		{
			name:      "duplicate keeps the wider line range",
			primary:   []SymbolNode{astSym},
			secondary: []SymbolNode{structuralSym},
			wantNames: []string{"Start"},
			wantEnd:   map[string]int{"Start": 14},
		},
		{
			name:      "distinct symbols are unioned",
			primary:   []SymbolNode{astSym},
			secondary: []SymbolNode{otherSym},
			wantNames: []string{"Start", "Stop"},
			wantEnd:   map[string]int{"Start": 10, "Stop": 24},
		},
		{
			name:      "primary wins when its range is wider",
			primary:   []SymbolNode{{Name: "Run", StartLine: 3, EndLine: 9}},
			secondary: []SymbolNode{{Name: "Run", StartLine: 3, EndLine: 5}},
			wantNames: []string{"Run"},
			wantEnd:   map[string]int{"Run": 9},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			merged := mergeSymbols(tc.primary, tc.secondary)
			if len(merged) != len(tc.wantNames) {
				t.Fatalf("got %d symbols (%v), want %v", len(merged), symbolNames(merged), tc.wantNames)
			}
			for _, want := range tc.wantNames {
				got := symbolsNamed(merged, want)
				if len(got) != 1 {
					t.Errorf("symbol %q: got %d entries, want 1", want, len(got))
					continue
				}
				if got[0].EndLine != tc.wantEnd[want] {
					t.Errorf("%s: EndLine = %d, want %d", want, got[0].EndLine, tc.wantEnd[want])
				}
			}
		})
	}
}

func TestFormatFileOutlineMultipleSymbols(t *testing.T) {
	source := `package outline

// First documented symbol.
func First() {}

// Second documented symbol.
func Second() {}
`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "outline.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	outline, err := FormatFileOutline(dir, "outline.go")
	if err != nil {
		t.Fatalf("FormatFileOutline error: %v", err)
	}
	for _, want := range []string{
		"File Outline: outline.go (2 symbols)",
		"[function] First (lines 4-4)",
		"[function] Second (lines 7-7)",
		"Doc: First documented symbol.",
		"Doc: Second documented symbol.",
	} {
		if !strings.Contains(outline, want) {
			t.Errorf("outline missing %q:\n%s", want, outline)
		}
	}
	if strings.HasSuffix(outline, "\n") {
		t.Errorf("outline should not end with a trailing newline: %q", outline)
	}
}
