package codeintel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeTraceFixture creates a source file inside a fresh workspace and returns
// the workspace root plus the number of lines the file has.
func writeTraceFixture(t *testing.T, name, content string) (wsPath string, totalLines int) {
	t.Helper()
	wsPath = t.TempDir()
	full := filepath.Join(wsPath, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", name, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return wsPath, len(strings.Split(content, "\n"))
}

func TestStripANSI(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "plain text is untouched",
			input: `File "app.py", line 10, in main`,
			want:  `File "app.py", line 10, in main`,
		},
		{
			name:  "sgr color codes are removed",
			input: "\x1b[35m\"app.py\"\x1b[0m, line \x1b[35m10\x1b[0m",
			want:  `"app.py", line 10`,
		},
		{
			name:  "bold and dim sequences are removed",
			input: "\x1b[1;35mZeroDivisionError\x1b[0m: \x1b[2mdivision by zero\x1b[0m",
			want:  "ZeroDivisionError: division by zero",
		},
		{
			name:  "cursor movement sequences are removed",
			input: "\x1b[2K\x1b[1Gretry",
			want:  "retry",
		},
		{
			name:  "only escape sequences yields empty string",
			input: "\x1b[0m\x1b[31m\x1b[39m",
			want:  "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := stripANSI(tc.input); got != tc.want {
				t.Errorf("stripANSI(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseCrashFrames(t *testing.T) {
	pySource := `def divide(a, b):
    x = 100
    y = b
    return x / y

def main():
    divide(10, 0)

if __name__ == "__main__":
    main()
`
	jsSource := `function handler(req) {
    return req.value;
}

handler(null);
`
	goSource := `package main

func boom() {
    var p *int
    _ = *p
}

func main() {
    boom()
}
`

	pyWS, _ := writeTraceFixture(t, "crash.py", pySource)
	jsWS, _ := writeTraceFixture(t, "app.js", jsSource)
	goWS, _ := writeTraceFixture(t, "main.go", goSource)
	mixedWS := t.TempDir()
	for _, f := range []struct{ name, body string }{
		{"crash.py", pySource},
		{"app.js", jsSource},
		{"main.go", goSource},
	} {
		if err := os.WriteFile(filepath.Join(mixedWS, f.name), []byte(f.body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name      string
		wsPath    string
		output    string
		wantCount int
		want      []struct {
			relPath  string
			line     int
			function string
		}
	}{
		{
			name:   "colored python traceback still resolves frames",
			wsPath: pyWS,
			// Mirrors Python 3.14+ default colored tracebacks, which wrap paths,
			// line numbers and function names in SGR escape sequences.
			output: "\x1b[33mTraceback (most recent call last):\x1b[0m\n" +
				"  File \x1b[35m\"" + filepath.Join(pyWS, "crash.py") + "\"\x1b[0m, line \x1b[35m8\x1b[0m, in \x1b[35m<module>\x1b[0m\n" +
				"    \x1b[35mmain\x1b[0m\x1b[1;35m()\x1b[0m\n" +
				"  File \x1b[35m\"" + filepath.Join(pyWS, "crash.py") + "\"\x1b[0m, line \x1b[35m7\x1b[0m, in \x1b[35mmain\x1b[0m\n" +
				"    \x1b[35mdivide\x1b[0m\x1b[1;35m(10, 0)\x1b[0m\n" +
				"  File \x1b[35m\"" + filepath.Join(pyWS, "crash.py") + "\"\x1b[0m, line \x1b[35m4\x1b[0m, in \x1b[35mdivide\x1b[0m\n" +
				"    return \x1b[35mx\x1b[0m \x1b[1;35m/\x1b[0m \x1b[35my\x1b[0m\n" +
				"\x1b[1;35mZeroDivisionError\x1b[0m: \x1b[35mdivision by zero\x1b[0m\n",
			wantCount: 3,
			want: []struct {
				relPath  string
				line     int
				function string
			}{
				{"crash.py", 8, "<module>"},
				{"crash.py", 7, "main"},
				{"crash.py", 4, "divide"},
			},
		},
		{
			name:   "duplicate frames are reported once",
			wsPath: pyWS,
			output: `  File "` + filepath.Join(pyWS, "crash.py") + `", line 4, in divide
  File "` + filepath.Join(pyWS, "crash.py") + `", line 4, in divide
`,
			wantCount: 1,
			want: []struct {
				relPath  string
				line     int
				function string
			}{
				{"crash.py", 4, "divide"},
			},
		},
		{
			name:      "frames outside the workspace are skipped",
			wsPath:    pyWS,
			output:    "  File \"/usr/lib/python3.15/traceback.py\", line 12, in format_exception\n",
			wantCount: 0,
		},
		{
			name:   "node stack frames resolve relative paths",
			wsPath: jsWS,
			output: "TypeError: Cannot read properties of null (reading 'value')\n" +
				"    at handler (/workspace/app.js:2:12)\n" +
				"    at Object.<anonymous> (/workspace/app.js:5:1)\n",
			wantCount: 2,
			want: []struct {
				relPath  string
				line     int
				function string
			}{
				{"app.js", 2, "handler"},
				{"app.js", 5, ""},
			},
		},
		{
			name:   "go panic frames resolve file:line",
			wsPath: goWS,
			output: "panic: runtime error: invalid memory address or nil pointer dereference\n" +
				"[signal SIGSEGV: segmentation violation code=0x1 addr=0x0 pc=0x49d123]\n\n" +
				"goroutine 1 [running]:\n" +
				"main.boom()\n" +
				"\t/workspace/main.go:5 +0x1d\n" +
				"main.main()\n" +
				"\t/workspace/main.go:9 +0x13\n",
			wantCount: 2,
			want: []struct {
				relPath  string
				line     int
				function string
			}{
				{"main.go", 5, ""},
				{"main.go", 9, ""},
			},
		},
		{
			name:   "mixed language output keeps all frames",
			wsPath: mixedWS,
			output: "  File \"" + filepath.Join(mixedWS, "crash.py") + "\", line 4, in divide\n" +
				"    at handler (" + filepath.Join(mixedWS, "app.js") + ":2:12)\n" +
				"\t" + filepath.Join(mixedWS, "main.go") + ":5 +0x1d\n",
			wantCount: 3,
		},
		{
			name:      "successful output without frames yields nothing",
			wsPath:    pyWS,
			output:    "all tests passed\n",
			wantCount: 0,
		},
		{
			name:      "empty output yields nothing",
			wsPath:    pyWS,
			output:    "",
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			frames := parseCrashFrames(tc.wsPath, tc.output)
			if len(frames) != tc.wantCount {
				t.Fatalf("got %d frame(s), want %d: %+v", len(frames), tc.wantCount, frames)
			}
			if tc.want == nil {
				return
			}
			for i, want := range tc.want {
				got := frames[i]
				if got.relPath != want.relPath {
					t.Errorf("frame[%d].relPath = %q, want %q", i, got.relPath, want.relPath)
				}
				if got.line != want.line {
					t.Errorf("frame[%d].line = %d, want %d", i, got.line, want.line)
				}
				if got.function != want.function {
					t.Errorf("frame[%d].function = %q, want %q", i, got.function, want.function)
				}
			}
		})
	}
}

func TestParseCrashFramesSnippetWindow(t *testing.T) {
	source := strings.Join([]string{
		"def a():",     // 1
		"    x = 1",    // 2
		"    return x", // 3
		"",             // 4
		"def b():",     // 5
		"    y = 2",    // 6
		"    return y", // 7
		"",             // 8
		"a()",          // 9
	}, "\n") + "\n"
	wsPath, totalLines := writeTraceFixture(t, "edge.py", source)

	tests := []struct {
		name        string
		output      string
		wantLine    int
		wantPointer string
	}{
		{
			name:        "crash on line 1 clamps the window start",
			output:      `  File "` + filepath.Join(wsPath, "edge.py") + `", line 1, in a`,
			wantLine:    1,
			wantPointer: ">>>    1 | def a():",
		},
		{
			name:        "out of range line clamps to the last line",
			output:      `  File "` + filepath.Join(wsPath, "edge.py") + `", line 999, in a`,
			wantLine:    totalLines,
			wantPointer: "",
		},
		{
			name:        "line zero is ignored",
			output:      `  File "` + filepath.Join(wsPath, "edge.py") + `", line 0, in a`,
			wantLine:    0,
			wantPointer: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			frames := parseCrashFrames(wsPath, tc.output)
			if tc.wantLine == 0 {
				if len(frames) != 0 {
					t.Fatalf("expected no frames, got %+v", frames)
				}
				return
			}
			if len(frames) != 1 {
				t.Fatalf("expected 1 frame, got %d", len(frames))
			}
			if frames[0].line != tc.wantLine {
				t.Errorf("frame.line = %d, want %d", frames[0].line, tc.wantLine)
			}
			if tc.wantPointer != "" && !strings.Contains(frames[0].sourceSnippet, tc.wantPointer) {
				t.Errorf("snippet missing %q:\n%s", tc.wantPointer, frames[0].sourceSnippet)
			}
		})
	}
}
