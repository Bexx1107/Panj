package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// postJSON issues a JSON request against the workspace routes and returns the recorder.
func postJSON(t *testing.T, handler http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()

	var reader *bytes.Reader
	switch v := body.(type) {
	case nil:
		reader = bytes.NewReader(nil)
	case string:
		reader = bytes.NewReader([]byte(v))
	default:
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("failed marshalling request body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

// assertNoMalformedWorkspacePersisted verifies that no rejected request leaked a
// workspace entry containing a control character into the harness state.
func assertNoMalformedWorkspacePersisted(t *testing.T, srv *Server) {
	t.Helper()
	for _, ws := range srv.Harness.ListWorkspaces() {
		path, _ := ws["path"].(string)
		name, _ := ws["name"].(string)
		if err := validateWorkspacePathChars(path); err != nil {
			t.Errorf("malformed workspace path persisted: %q (%v)", path, err)
		}
		if err := validateWorkspacePathChars(name); err != nil {
			t.Errorf("malformed workspace name persisted: %q (%v)", name, err)
		}
	}
}

func TestValidateWorkspacePathChars(t *testing.T) {
	t.Run("accepts real paths and unicode names", func(t *testing.T) {
		for _, ok := range []string{
			"",
			"/home/user/projects/Panj",
			`C:\Users\user\projects\Panj`,
			"/tmp/projekt-čšž",
			"/tmp/emoji-🚀",
			"/tmp/with space",
		} {
			if err := validateWorkspacePathChars(ok); err != nil {
				t.Errorf("expected %q to be accepted, got %v", ok, err)
			}
		}
	})

	t.Run("rejects control characters", func(t *testing.T) {
		cases := map[string]string{
			"nul":        "/tmp/bad\x00path",
			"newline":    "/tmp/bad\npath",
			"carriage":   "/tmp/bad\rpath",
			"tab":        "/tmp/bad\tpath",
			"escape":     "/tmp/bad\x1bpath",
			"delete":     "/tmp/bad\x7fpath",
			"only nul":   "\x00",
			"trailing":   "/tmp/proj\x00",
			"leading nl": "\n/tmp/proj",
		}
		for name, bad := range cases {
			t.Run(name, func(t *testing.T) {
				err := validateWorkspacePathChars(bad)
				if err == nil {
					t.Fatalf("expected %q to be rejected", bad)
				}
				if !strings.Contains(err.Error(), "invalid control character") {
					t.Errorf("expected control-character message, got %q", err.Error())
				}
			})
		}
	})
}

func TestRoutes_AddWorkspace_MalformedPaths(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		wantSubstr []string
	}{
		{"whitespace only path", `{"path":"   "}`, []string{"path or name is required"}},
		{"tabs and newlines only", `{"path":"\t\n\r"}`, []string{"path or name is required"}},
		{"numeric path", `{"path":123}`, []string{"path or name is required"}},
		{"null path", `{"path":null}`, []string{"path or name is required"}},
		{"nested object path", `{"path":{"dir":"/tmp"},"name":""}`, []string{"path or name is required"}},
		{"array path", `{"path":["/tmp/a","/tmp/b"]}`, []string{"path or name is required"}},
		{"nul byte in path", `{"path":"/tmp/bad\u0000path"}`, []string{"invalid workspace path", "invalid control character"}},
		{"newline in path", `{"path":"/tmp/bad\npath"}`, []string{"invalid workspace path", "invalid control character"}},
		{"tab in path", `{"path":"\t/tmp/bad\tpath"}`, []string{"invalid workspace path", "invalid control character"}},
		{"control char in name", `{"path":"/tmp/ok-path","name":"bad\nname"}`, []string{"invalid workspace name", "invalid control character"}},
		{"nul byte in name fallback", `{"name":"bad\u0000name"}`, []string{"invalid workspace path", "invalid control character"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, tempDir := setupTestServer(t)
			defer os.RemoveAll(tempDir)
			handler := srv.Routes()

			rec := postJSON(t, handler, http.MethodPost, "/api/harness/workspaces", tc.body)
			assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, tc.wantSubstr...)
			assertNoMalformedWorkspacePersisted(t, srv)
		})
	}

	t.Run("path that is an existing file is rejected", func(t *testing.T) {
		srv, tempDir := setupTestServer(t)
		defer os.RemoveAll(tempDir)
		handler := srv.Routes()

		filePath := filepath.Join(tempDir, "not-a-dir.txt")
		if err := os.WriteFile(filePath, []byte("x"), 0644); err != nil {
			t.Fatalf("failed creating fixture file: %v", err)
		}

		rec := postJSON(t, handler, http.MethodPost, "/api/harness/workspaces", map[string]any{"path": filePath})
		assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest,
			"failed adding workspace", "failed to create workspace directory")
	})

	t.Run("path below a regular file is rejected", func(t *testing.T) {
		srv, tempDir := setupTestServer(t)
		defer os.RemoveAll(tempDir)
		handler := srv.Routes()

		filePath := filepath.Join(tempDir, "blocked.txt")
		if err := os.WriteFile(filePath, []byte("x"), 0644); err != nil {
			t.Fatalf("failed creating fixture file: %v", err)
		}

		rec := postJSON(t, handler, http.MethodPost, "/api/harness/workspaces",
			map[string]any{"path": filepath.Join(filePath, "nested")})
		assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, "failed adding workspace")
	})

	t.Run("overlong path component is rejected", func(t *testing.T) {
		srv, tempDir := setupTestServer(t)
		defer os.RemoveAll(tempDir)
		handler := srv.Routes()

		overlong := filepath.Join(tempDir, strings.Repeat("a", 300))
		rec := postJSON(t, handler, http.MethodPost, "/api/harness/workspaces", map[string]any{"path": overlong})
		assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, "failed adding workspace")
		assertNoMalformedWorkspacePersisted(t, srv)
	})

	t.Run("dotdot segments are cleaned instead of escaping", func(t *testing.T) {
		srv, tempDir := setupTestServer(t)
		defer os.RemoveAll(tempDir)
		handler := srv.Routes()

		sep := string(os.PathSeparator)
		dirty := tempDir + sep + "sub" + sep + ".." + sep + "." + sep
		rec := postJSON(t, handler, http.MethodPost, "/api/harness/workspaces", map[string]any{"path": dirty})
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for cleanable path, got %d: %s", rec.Code, rec.Body.String())
		}

		var res map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("failed decoding response: %v", err)
		}
		wantActive, err := filepath.Abs(tempDir)
		if err != nil {
			t.Fatalf("failed resolving temp dir: %v", err)
		}
		if got := res["active_workspace"]; got != wantActive {
			t.Errorf("expected active_workspace %q, got %v", wantActive, got)
		}
		if _, err := os.Stat(wantActive); err != nil {
			t.Errorf("expected cleaned workspace directory to exist: %v", err)
		}
	})
}

func TestRoutes_SelectWorkspace_MalformedPaths(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		wantSubstr []string
	}{
		{"whitespace only", `{"workspace":"  \t "}`, []string{"workspace path is required"}},
		{"numeric workspace", `{"workspace":42}`, []string{"workspace path is required"}},
		{"empty workspace", `{"workspace":""}`, []string{"workspace path is required"}},
		{"nul byte in path", `{"workspace":"/tmp/bad\u0000path"}`, []string{"invalid workspace path", "invalid control character"}},
		{"newline in path", `{"workspace":"/tmp/bad\npath"}`, []string{"invalid workspace path", "invalid control character"}},
		{"control char in fallback field", `{"path":"/tmp/bad\u0007path"}`, []string{"invalid workspace path", "invalid control character"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, tempDir := setupTestServer(t)
			defer os.RemoveAll(tempDir)
			handler := srv.Routes()

			rec := postJSON(t, handler, http.MethodPost, "/api/harness/workspaces/select", tc.body)
			assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, tc.wantSubstr...)
			assertNoMalformedWorkspacePersisted(t, srv)
		})
	}

	t.Run("path below a regular file fails instead of persisting a phantom workspace", func(t *testing.T) {
		srv, tempDir := setupTestServer(t)
		defer os.RemoveAll(tempDir)
		handler := srv.Routes()

		filePath := filepath.Join(tempDir, "blocker.txt")
		if err := os.WriteFile(filePath, []byte("x"), 0644); err != nil {
			t.Fatalf("failed creating fixture file: %v", err)
		}

		rec := postJSON(t, handler, http.MethodPost, "/api/harness/workspaces/select",
			map[string]any{"workspace": filepath.Join(filePath, "nested")})
		assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest,
			"failed selecting workspace", "failed to create workspace directory")

		for _, ws := range srv.Harness.ListWorkspaces() {
			if p, _ := ws["path"].(string); strings.Contains(p, "nested") {
				t.Errorf("phantom workspace persisted after failed select: %q", p)
			}
		}
	})

	t.Run("valid absolute path still selects", func(t *testing.T) {
		srv, tempDir := setupTestServer(t)
		defer os.RemoveAll(tempDir)
		handler := srv.Routes()

		rec := postJSON(t, handler, http.MethodPost, "/api/harness/workspaces/select",
			map[string]any{"workspace": tempDir})
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		var res map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("failed decoding response: %v", err)
		}
		if res["status"] != "ok" {
			t.Errorf("expected status ok, got %v", res["status"])
		}
	})
}

func TestRoutes_RemoveWorkspace_MalformedPaths(t *testing.T) {
	cases := []struct {
		name       string
		method     string
		target     string
		body       string
		wantSubstr []string
	}{
		{"empty body and no query", http.MethodDelete, "/api/harness/workspaces", `{}`, []string{"workspace path or id is required"}},
		{"whitespace path", http.MethodDelete, "/api/harness/workspaces", `{"path":"   "}`, []string{"workspace path or id is required"}},
		{"numeric path", http.MethodPost, "/api/harness/workspaces/remove", `{"path":7}`, []string{"workspace path or id is required"}},
		{"nul byte in path", http.MethodPost, "/api/harness/workspaces/remove", `{"path":"/tmp/bad\u0000path"}`, []string{"invalid workspace path", "invalid control character"}},
		{"newline in workspace field", http.MethodDelete, "/api/harness/workspaces", `{"workspace":"/tmp/bad\npath"}`, []string{"invalid workspace path", "invalid control character"}},
		{"control char in query path", http.MethodDelete, "/api/harness/workspaces?path=%2Ftmp%2Fbad%00path", "", []string{"invalid workspace path", "invalid control character"}},
		{"control char in query workspace", http.MethodDelete, "/api/harness/workspaces?workspace=%2Ftmp%2Fbad%0Apath", "", []string{"invalid workspace path", "invalid control character"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, tempDir := setupTestServer(t)
			defer os.RemoveAll(tempDir)
			handler := srv.Routes()

			rec := postJSON(t, handler, tc.method, tc.target, tc.body)
			assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, tc.wantSubstr...)
			assertNoMalformedWorkspacePersisted(t, srv)
		})
	}

	t.Run("well formed unknown path removes nothing", func(t *testing.T) {
		srv, tempDir := setupTestServer(t)
		defer os.RemoveAll(tempDir)
		handler := srv.Routes()

		rec := postJSON(t, handler, http.MethodDelete, "/api/harness/workspaces",
			map[string]any{"path": filepath.Join(tempDir, "does-not-exist")})
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		var res map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("failed decoding response: %v", err)
		}
		if removed, ok := res["removed"].(bool); !ok || removed {
			t.Errorf("expected removed=false for unknown workspace, got %v", res["removed"])
		}
	})
}

func TestRoutes_RenameAndGroupWorkspace_MalformedInputs(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		body       string
		wantSubstr []string
	}{
		{"rename missing target", "/api/harness/workspaces/rename", `{"name":"New"}`, []string{"workspace path or id is required"}},
		{"rename whitespace target", "/api/harness/workspaces/rename", `{"path":"  ","name":"New"}`, []string{"workspace path or id is required"}},
		{"rename nul target", "/api/harness/workspaces/rename", `{"path":"/tmp/bad\u0000path","name":"New"}`, []string{"invalid workspace path", "invalid control character"}},
		{"rename newline name", "/api/harness/workspaces/rename", `{"path":"/tmp/ok","name":"bad\nname"}`, []string{"invalid workspace name", "invalid control character"}},
		{"rename empty name", "/api/harness/workspaces/rename", `{"path":"/tmp/ok","name":"   "}`, []string{"failed renaming workspace", "new project name cannot be empty"}},
		{"rename unknown target", "/api/harness/workspaces/rename", `{"path":"/tmp/does-not-exist","name":"New"}`, []string{"failed renaming workspace", "workspace not found"}},
		{"group missing target", "/api/harness/workspaces/group", `{"group":"Work"}`, []string{"workspace path or id is required"}},
		{"group nul target", "/api/harness/workspaces/group", `{"path":"/tmp/bad\u0000path","group":"Work"}`, []string{"invalid workspace path", "invalid control character"}},
		{"group control char name", "/api/harness/workspaces/group", `{"path":"/tmp/ok","group":"Work\tGroup"}`, []string{"invalid workspace group name", "invalid control character"}},
		{"group unknown target", "/api/harness/workspaces/group", `{"path":"/tmp/does-not-exist","group":"Work"}`, []string{"failed setting workspace group", "workspace not found"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, tempDir := setupTestServer(t)
			defer os.RemoveAll(tempDir)
			handler := srv.Routes()

			rec := postJSON(t, handler, http.MethodPost, tc.target, tc.body)
			assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, tc.wantSubstr...)
			assertNoMalformedWorkspacePersisted(t, srv)
		})
	}

	t.Run("valid rename and group still succeed", func(t *testing.T) {
		srv, tempDir := setupTestServer(t)
		defer os.RemoveAll(tempDir)
		handler := srv.Routes()

		if rec := postJSON(t, handler, http.MethodPost, "/api/harness/workspaces",
			map[string]any{"path": tempDir, "name": "Before"}); rec.Code != http.StatusOK {
			t.Fatalf("failed adding workspace: %d %s", rec.Code, rec.Body.String())
		}

		rec := postJSON(t, handler, http.MethodPost, "/api/harness/workspaces/rename",
			map[string]any{"path": tempDir, "name": "  After  "})
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 from rename, got %d: %s", rec.Code, rec.Body.String())
		}
		var res map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		ws, _ := res["workspace"].(map[string]any)
		if ws["name"] != "After" {
			t.Errorf("expected trimmed name 'After', got %v", ws["name"])
		}

		rec = postJSON(t, handler, http.MethodPost, "/api/harness/workspaces/group",
			map[string]any{"path": tempDir, "group": "  Work  "})
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 from group, got %d: %s", rec.Code, rec.Body.String())
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		ws, _ = res["workspace"].(map[string]any)
		if ws["group"] != "Work" {
			t.Errorf("expected trimmed group 'Work', got %v", ws["group"])
		}
	})
}

func TestRoutes_WorkspaceGroupsAndReorder_MalformedInputs(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		body       string
		wantSubstr []string
	}{
		{"create group empty name", "/api/harness/workspace-groups", `{"name":"   "}`, []string{"failed creating workspace group", "workspace folder name cannot be empty"}},
		{"create group control char", "/api/harness/workspace-groups", `{"name":"bad\nname"}`, []string{"invalid workspace group name", "invalid control character"}},
		{"create group numeric name", "/api/harness/workspace-groups", `{"name":9}`, []string{"failed creating workspace group", "workspace folder name cannot be empty"}},
		{"rename group missing names", "/api/harness/workspace-groups/rename", `{}`, []string{"failed renaming workspace group", "old and new folder names are required"}},
		{"rename group control char old", "/api/harness/workspace-groups/rename", `{"old_name":"bad\u0000","new_name":"New"}`, []string{"invalid workspace group name", "invalid control character"}},
		{"rename group control char new", "/api/harness/workspace-groups/rename", `{"old_name":"Old","new_name":"bad\u0007"}`, []string{"invalid workspace group name", "invalid control character"}},
		{"delete group missing name", "/api/harness/workspace-groups/delete", `{}`, []string{"failed deleting workspace group", "folder name is required"}},
		{"delete group control char", "/api/harness/workspace-groups/delete", `{"name":"bad\u0000"}`, []string{"invalid workspace group name", "invalid control character"}},
		{"reorder workspaces wrong type", "/api/harness/workspaces/reorder", `{"paths":"not-an-array"}`, []string{"Invalid JSON"}},
		{"reorder groups wrong type", "/api/harness/workspace-groups/reorder", `{"groups":{"a":1}}`, []string{"Invalid JSON"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, tempDir := setupTestServer(t)
			defer os.RemoveAll(tempDir)
			handler := srv.Routes()

			rec := postJSON(t, handler, http.MethodPost, tc.target, tc.body)
			wantCode := ErrCodeBadRequest
			if strings.Contains(tc.name, "wrong type") {
				wantCode = ErrCodeInvalidJSON
			}
			assertStructuredError(t, rec, http.StatusBadRequest, wantCode, tc.wantSubstr...)
		})
	}

	t.Run("delete group control char via query", func(t *testing.T) {
		srv, tempDir := setupTestServer(t)
		defer os.RemoveAll(tempDir)
		handler := srv.Routes()

		rec := postJSON(t, handler, http.MethodDelete, "/api/harness/workspace-groups?name=bad%00", "")
		assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest,
			"invalid workspace group name", "invalid control character")
	})

	t.Run("reorder ignores malformed and unknown entries", func(t *testing.T) {
		srv, tempDir := setupTestServer(t)
		defer os.RemoveAll(tempDir)
		handler := srv.Routes()

		if rec := postJSON(t, handler, http.MethodPost, "/api/harness/workspaces",
			map[string]any{"path": tempDir, "name": "Real"}); rec.Code != http.StatusOK {
			t.Fatalf("failed adding workspace: %d %s", rec.Code, rec.Body.String())
		}

		rec := postJSON(t, handler, http.MethodPost, "/api/harness/workspaces/reorder",
			map[string]any{"paths": []string{"", "   ", "/tmp/bad\x00path", "../../escape", tempDir}})
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 from reorder, got %d: %s", rec.Code, rec.Body.String())
		}
		var res map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("failed decoding reorder response: %v", err)
		}
		if res["status"] != "ok" {
			t.Errorf("expected status ok, got %v", res["status"])
		}
		workspaces, _ := res["workspaces"].([]any)
		if len(workspaces) == 0 {
			t.Fatalf("expected workspaces to survive reorder, got none")
		}
		foundReal := false
		for _, item := range workspaces {
			wm, ok := item.(map[string]any)
			if !ok {
				continue
			}
			p, _ := wm["path"].(string)
			if err := validateWorkspacePathChars(p); err != nil {
				t.Errorf("reorder persisted malformed workspace path %q", p)
			}
			if p == tempDir {
				foundReal = true
			}
		}
		if !foundReal {
			t.Errorf("expected %q to remain after reorder, got %+v", tempDir, workspaces)
		}

		rec = postJSON(t, handler, http.MethodPost, "/api/harness/workspace-groups/reorder",
			map[string]any{"groups": []string{"", "  ", "Work", "work", "Work"}})
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 from group reorder, got %d: %s", rec.Code, rec.Body.String())
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		groups, _ := res["workspace_groups"].([]any)
		if len(groups) != 1 || groups[0] != "Work" {
			t.Errorf("expected deduplicated groups [Work], got %+v", groups)
		}
	})
}
