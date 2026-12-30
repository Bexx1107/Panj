package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func assertStructuredError(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string, wantSubstrings ...string) map[string]any {
	t.Helper()

	if rec.Code != wantStatus {
		t.Fatalf("expected HTTP %d, got %d (body: %s)", wantStatus, rec.Code, rec.Body.String())
	}
	var res map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed decoding error response %q: %v", rec.Body.String(), err)
	}
	if res["status"] != "error" {
		t.Errorf("expected status 'error', got %v (body: %s)", res["status"], rec.Body.String())
	}
	if res["code"] != wantCode {
		t.Errorf("expected code %q, got %v (body: %s)", wantCode, res["code"], rec.Body.String())
	}
	msg, _ := res["error"].(string)
	if strings.TrimSpace(msg) == "" {
		t.Errorf("expected non-empty error message, body: %s", rec.Body.String())
	}
	for _, want := range wantSubstrings {
		if !strings.Contains(msg, want) {
			t.Errorf("expected error message %q to contain %q", msg, want)
		}
	}
	return res
}

func TestErrorHelpers_EnvelopeAndWrapping(t *testing.T) {
	sentinel := errors.New("disk exploded")

	if got := wrapError("", sentinel); got != sentinel {
		t.Errorf("expected wrapError with empty op to return original error, got %v", got)
	}
	if got := wrapError("op", nil); got != nil {
		t.Errorf("expected wrapError on nil error to return nil, got %v", got)
	}
	wrapped := wrapError("save settings", sentinel)
	if wrapped.Error() != "save settings: disk exploded" {
		t.Errorf("unexpected wrapped message: %q", wrapped.Error())
	}
	if !errors.Is(wrapped, sentinel) {
		t.Errorf("expected wrapped error to unwrap to sentinel via errors.Is")
	}

	statusCases := []struct {
		status int
		code   string
	}{
		{http.StatusBadRequest, ErrCodeBadRequest},
		{http.StatusUnauthorized, ErrCodeUnauthorized},
		{http.StatusForbidden, ErrCodeUnauthorized},
		{http.StatusNotFound, ErrCodeNotFound},
		{http.StatusBadGateway, ErrCodeBadGateway},
		{http.StatusServiceUnavailable, ErrCodeBadGateway},
		{http.StatusInternalServerError, ErrCodeInternal},
		{http.StatusTeapot, "error"},
	}
	for _, tc := range statusCases {
		if got := errorCodeForStatus(tc.status); got != tc.code {
			t.Errorf("errorCodeForStatus(%d) = %q, want %q", tc.status, got, tc.code)
		}
	}

	rec := httptest.NewRecorder()
	writeError(rec, http.StatusNotFound, "missing thing")
	assertStructuredError(t, rec, http.StatusNotFound, ErrCodeNotFound, "missing thing")

	rec = httptest.NewRecorder()
	writeErrorCode(rec, http.StatusConflict, "custom_code", "already exists")
	assertStructuredError(t, rec, http.StatusConflict, "custom_code", "already exists")

	rec = httptest.NewRecorder()
	writeWrappedError(rec, http.StatusInternalServerError, ErrCodeInternal, "failed rotating log", sentinel)
	assertStructuredError(t, rec, http.StatusInternalServerError, ErrCodeInternal, "failed rotating log: disk exploded")
}

func TestDecodeJSONBody_InvalidPayloads(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
	}{
		{"malformed", "{not-json"},
		{"empty", ""},
		{"truncated", `{"key":`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/harness/workflows", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			var dst map[string]any
			if decodeJSONBody(rec, req, &dst) {
				t.Fatalf("expected decodeJSONBody to fail for %q", tc.body)
			}
			assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeInvalidJSON)
		})
	}

	req := httptest.NewRequest(http.MethodPost, "/api/harness/workflows", nil)
	req.Body = nil
	rec := httptest.NewRecorder()
	var dst map[string]any
	if decodeJSONBody(rec, req, &dst) {
		t.Fatalf("expected decodeJSONBody to fail for nil body")
	}
	assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeInvalidJSON, "request body is required")
}

func TestRoutes_InvalidJSONBody_AllEndpoints(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)
	handler := srv.Routes()

	endpoints := []string{
		"/api/harness/workflows",
		"/api/harness/agents",
		"/api/harness/agents/agent_x/run",
		"/api/harness/mcp",
		"/api/harness/skills",
		"/api/harness/skills/install-github",
		"/api/harness/memories",
		"/api/studio/settings",
		"/api/harness/file",
		"/api/harness/exec",
		"/api/harness/undo",
		"/api/harness/mode",
		"/api/harness/command/approve",
		"/api/harness/question/answer",
		"/api/harness/plan/approve",
		"/api/harness/chat",
		"/api/harness/workspaces",
		"/api/harness/workspaces/select",
		"/api/harness/workspaces/rename",
		"/api/harness/workspaces/group",
		"/api/harness/workspace-groups",
		"/api/harness/workspace-groups/rename",
		"/api/harness/workspaces/reorder",
		"/api/harness/workspace-groups/reorder",
		"/api/harness/subagents/spawn",
		"/api/harness/subagents/approve",
		"/api/harness/tasks/cancel",
	}

	for _, ep := range endpoints {
		t.Run(ep, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, ep, bytes.NewReader([]byte("{broken")))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeInvalidJSON, "Invalid JSON:")
		})
	}
}

func TestRoutes_RequiredFieldErrors(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)
	handler := srv.Routes()

	cases := []struct {
		name   string
		method string
		path   string
		body   string
		want   string
	}{
		{"workspace add missing path", http.MethodPost, "/api/harness/workspaces", `{}`, "path or name is required"},
		{"workspace remove missing id", http.MethodDelete, "/api/harness/workspaces", `{}`, "workspace path or id is required"},
		{"workspace select missing path", http.MethodPost, "/api/harness/workspaces/select", `{}`, "workspace path is required"},
		{"workflow delete missing id", http.MethodDelete, "/api/harness/workflows/", "", "workflow id is required"},
		{"agent delete missing id", http.MethodDelete, "/api/harness/agents/", "", "agent id is required"},
		{"mcp save missing name", http.MethodPost, "/api/harness/mcp", `{}`, "name is required"},
		{"mcp delete missing name", http.MethodDelete, "/api/harness/mcp/", "", "name is required"},
		{"github skill missing url", http.MethodPost, "/api/harness/skills/install-github", `{}`, "url is required"},
		{"memory missing key", http.MethodPost, "/api/harness/memories", `{"content":"x"}`, "key is required"},
		{"memory missing content", http.MethodPost, "/api/harness/memories", `{"key":"k"}`, "content is required"},
		{"memory delete missing key", http.MethodDelete, "/api/harness/memories", "", "key or id is required"},
		{"subagent spawn missing specs", http.MethodPost, "/api/harness/subagents/spawn", `{}`, "No subagent specifications provided"},
		{"subagent message missing text", http.MethodPost, "/api/harness/subagents/sub_1/message", `{}`, "message or prompt is required"},
		{"chat missing prompt", http.MethodPost, "/api/harness/chat", `{}`, "prompt is required"},
		{"file read missing path", http.MethodGet, "/api/harness/file", "", "path is required"},
		{"file write missing path", http.MethodPost, "/api/harness/file", `{}`, "path is required"},
		{"file delete missing path", http.MethodDelete, "/api/harness/file", `{}`, "path is required"},
		{"task cancel missing id", http.MethodPost, "/api/harness/tasks/cancel", `{}`, "task_id is required"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body *bytes.Reader
			if tc.body != "" {
				body = bytes.NewReader([]byte(tc.body))
			} else {
				body = bytes.NewReader(nil)
			}
			req := httptest.NewRequest(tc.method, tc.path, body)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, tc.want)
		})
	}
}

func TestRoutes_FileErrors_WrappedAndDistinguished(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)
	handler := srv.Routes()

	// Reset workspace to tempDir for deterministic default resolution.
	srv.Harness.SelectWorkspace(tempDir)

	t.Run("read missing file is 404 not_found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/harness/file?workspace="+url.QueryEscape(tempDir)+"&path=missing.txt", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assertStructuredError(t, rec, http.StatusNotFound, ErrCodeNotFound, "File not found: missing.txt")
	})

	t.Run("read escaping path is 400 with wrapped context", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/harness/file?workspace="+url.QueryEscape(tempDir)+"&path=../escape.txt", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, "invalid path", "access denied")
	})

	t.Run("read directory reports internal read failure", func(t *testing.T) {
		sub := filepath.Join(tempDir, "subdir")
		if err := os.MkdirAll(sub, 0755); err != nil {
			t.Fatalf("failed creating subdir: %v", err)
		}
		req := httptest.NewRequest(http.MethodGet, "/api/harness/file?workspace="+url.QueryEscape(tempDir)+"&path=subdir", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assertStructuredError(t, rec, http.StatusInternalServerError, ErrCodeInternal, "failed reading file")
	})

	t.Run("write escaping path is 400 with wrapped context", func(t *testing.T) {
		payload, _ := json.Marshal(map[string]any{
			"workspace": tempDir,
			"path":      "../escape.txt",
			"content":   "nope",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/harness/file", bytes.NewReader(payload))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, "invalid path", "access denied")
	})

	t.Run("delete escaping path is 400 with wrapped context", func(t *testing.T) {
		payload, _ := json.Marshal(map[string]any{
			"workspace": tempDir,
			"path":      "../escape.txt",
		})
		req := httptest.NewRequest(http.MethodDelete, "/api/harness/file", bytes.NewReader(payload))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, "invalid path", "access denied")
	})

	t.Run("raw file not found escapes reflected path in HTML", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/harness/raw?workspace="+url.QueryEscape(tempDir)+"&path="+url.QueryEscape("<b>missing.html"), nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
		body := rec.Body.String()
		if strings.Contains(body, "<b>") {
			t.Errorf("expected HTML-escaped error page, got raw markup: %s", body)
		}
		if !strings.Contains(body, "&lt;b&gt;missing.html") {
			t.Errorf("expected escaped path in error page, got: %s", body)
		}
	})

	t.Run("raw file escaping path is denied with escaped HTML", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/harness/raw?workspace="+url.QueryEscape(tempDir)+"&path="+url.QueryEscape("../<i>evil"), nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Access denied") {
			t.Errorf("expected access denied message, got: %s", body)
		}
		if strings.Contains(body, "<i>") {
			t.Errorf("expected HTML-escaped error page, got raw markup: %s", body)
		}
	})
}

func TestRoutes_BrowseWorkspace_ErrorWrapped(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping native folder picker failure test on Windows to avoid opening a dialog")
	}
	if _, err := exec.LookPath("powershell"); err == nil {
		t.Skip("powershell available; cannot reliably force folder picker failure")
	}

	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)
	handler := srv.Routes()

	req := httptest.NewRequest(http.MethodPost, "/api/harness/workspaces/browse", bytes.NewReader([]byte(`{}`)))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	assertStructuredError(t, rec, http.StatusInternalServerError, ErrCodeInternal, "failed opening native folder picker")
}

func TestRoutes_OperationErrors_WrappedContext(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)
	handler := srv.Routes()

	t.Run("undo unknown conversation", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/harness/undo", bytes.NewReader([]byte(`{"conv_id":"conv_missing"}`)))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, "failed undoing turn", "conversation not found")
	})

	t.Run("cancel unknown background task", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/harness/tasks/cancel", bytes.NewReader([]byte(`{"task_id":"task_missing"}`)))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, "failed cancelling background task task_missing", "not found")
	})

	t.Run("subagent not found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/harness/subagents/sub_missing", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assertStructuredError(t, rec, http.StatusNotFound, ErrCodeNotFound, "subagent 'sub_missing' not found")
	})

	t.Run("compact unknown conversation", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/harness/compact", bytes.NewReader([]byte(`{"conv_id":"conv_missing"}`)))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 from compact, got %d: %s", rec.Code, rec.Body.String())
		}
		var res map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		if res["code"] != ErrCodeBadRequest || !strings.Contains(fmt.Sprint(res["error"]), "failed compacting conversation") {
			t.Errorf("expected wrapped compact error, got: %s", rec.Body.String())
		}
	})
}

func TestRoutes_ProviderModels_StructuredErrors(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)
	if srv.Settings.APIKeys != nil {
		delete(srv.Settings.APIKeys, "anthropic")
		delete(srv.Settings.APIKeys, "gemini")
	}
	handler := srv.Routes()

	t.Run("invalid JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/panj/provider-models", bytes.NewReader([]byte("{bad")))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeInvalidJSON, "Invalid JSON:")
	})

	t.Run("missing provider", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/panj/provider-models", bytes.NewReader([]byte(`{}`)))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, "Manjka ponudnik")
	})

	t.Run("unsupported provider", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/panj/provider-models", bytes.NewReader([]byte(`{"provider":"unknown-provider"}`)))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, "Nepodprt ponudnik: unknown-provider")
	})

	t.Run("anthropic missing key", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/panj/provider-models", bytes.NewReader([]byte(`{"provider":"anthropic"}`)))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, "Manjka API ključ za Anthropic")
	})

	t.Run("unreachable upstream wraps connection error", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/panj/provider-models", bytes.NewReader([]byte(`{"provider":"openai","base_url":"http://127.0.0.1:1","api_key":"sk-test"}`)))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assertStructuredError(t, rec, http.StatusBadGateway, ErrCodeBadGateway, "Povezava s ponudnikom ni uspela")
	})

	t.Run("ollama unreachable wraps endpoint context", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/panj/provider-models", bytes.NewReader([]byte(`{"provider":"ollama","base_url":"http://127.0.0.1:1"}`)))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		res := assertStructuredError(t, rec, http.StatusBadGateway, ErrCodeBadGateway, "Povezava z Ollama ni uspela", "/api/tags")
		_ = res
	})
}
