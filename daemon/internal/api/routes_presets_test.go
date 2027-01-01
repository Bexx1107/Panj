package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"panj-daemon/internal/config"
)

func TestModelPresets_ListReturnsCvetka(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	req := httptest.NewRequest(http.MethodGet, "/api/panj/model-presets", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var res struct {
		Status  string               `json:"status"`
		Active  string               `json:"active"`
		Presets []config.ModelPreset `json:"presets"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed decoding response: %v", err)
	}
	if res.Status != "ok" {
		t.Errorf("status = %q; want ok", res.Status)
	}
	if len(res.Presets) == 0 || res.Presets[0].ID != "cvetka-r1-27b" {
		t.Fatalf("expected cvetka-r1-27b preset, got %+v", res.Presets)
	}
	if res.Active != "" {
		t.Errorf("active = %q; want empty on default settings", res.Active)
	}
}

func TestModelPresets_ApplyPersistsAndUpdatesSettings(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	body := []byte(`{"id":"cvetka-r1-27b"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/panj/model-presets/apply", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var res struct {
		Status   string             `json:"status"`
		Active   string             `json:"active"`
		Preset   config.ModelPreset `json:"preset"`
		Settings map[string]any     `json:"settings"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed decoding response: %v", err)
	}
	if res.Status != "ok" || res.Active != "cvetka-r1-27b" {
		t.Errorf("unexpected envelope: status=%q active=%q", res.Status, res.Active)
	}
	if res.Preset.ID != "cvetka-r1-27b" {
		t.Errorf("preset.id = %q; want cvetka-r1-27b", res.Preset.ID)
	}
	if res.Settings["temperature"] != 0.6 {
		t.Errorf("settings.temperature = %v; want 0.6", res.Settings["temperature"])
	}
	if res.Settings["top_p"] != 0.95 {
		t.Errorf("settings.top_p = %v; want 0.95", res.Settings["top_p"])
	}
	if res.Settings["vision_enabled"] != true {
		t.Errorf("settings.vision_enabled = %v; want true", res.Settings["vision_enabled"])
	}
	if res.Settings["context_window_override"] != float64(24576) {
		t.Errorf("settings.context_window_override = %v; want 24576", res.Settings["context_window_override"])
	}
	if res.Settings["model"] != "Cvetka-R1-27B-Q4_K_M.gguf" {
		t.Errorf("settings.model = %v; want Cvetka-R1-27B-Q4_K_M.gguf", res.Settings["model"])
	}

	if srv.Settings.ContextWindowOverride != 24576 || srv.Settings.Model != "Cvetka-R1-27B-Q4_K_M.gguf" {
		t.Errorf("live settings not updated: %+v", srv.Settings)
	}

	saved, err := os.ReadFile(config.DefaultConfigPath)
	if err != nil {
		t.Fatalf("expected persisted config at %s: %v", config.DefaultConfigPath, err)
	}
	if !strings.Contains(string(saved), "Cvetka-R1-27B-Q4_K_M.gguf") {
		t.Errorf("persisted config missing preset model: %s", string(saved))
	}

	// The list endpoint now reports the preset as active.
	rec = httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/panj/model-presets", nil))
	var listRes struct {
		Active string `json:"active"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listRes); err != nil {
		t.Fatalf("failed decoding list response: %v", err)
	}
	if listRes.Active != "cvetka-r1-27b" {
		t.Errorf("active = %q after apply; want cvetka-r1-27b", listRes.Active)
	}
}

func TestModelPresets_ApplyErrors(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)
	handler := srv.Routes()

	req := httptest.NewRequest(http.MethodPost, "/api/panj/model-presets/apply", bytes.NewReader([]byte(`{"id":"nope"}`)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	assertStructuredError(t, rec, http.StatusNotFound, ErrCodeNotFound, "unknown model preset")

	req = httptest.NewRequest(http.MethodPost, "/api/panj/model-presets/apply", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeBadRequest, "missing model preset id")
}

func TestLlamaHealthOptionsUsesSavedVisionSetting(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	srv.Settings.VisionEnabled = false
	if opts := srv.llamaHealthOptions(llamaHealthRequest{}); opts.VisionEnabled {
		t.Error("expected saved vision_enabled=false to disable vision by default")
	}

	enabled := true
	if opts := srv.llamaHealthOptions(llamaHealthRequest{Vision: &enabled}); !opts.VisionEnabled {
		t.Error("expected explicit request vision=true to override saved setting")
	}
}
