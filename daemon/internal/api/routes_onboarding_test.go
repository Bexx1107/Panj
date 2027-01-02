package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"panj-daemon/internal/config"
	"panj-daemon/internal/onboarding"
)

// closedAddr returns a URL whose listener is already shut, so a probe fails
// fast with a refused connection instead of touching anything on the machine.
func closedAddr(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()
	return url
}

func fakeOllamaServer(t *testing.T, names ...string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		models := make([]map[string]any, 0, len(names))
		for _, n := range names {
			models = append(models, map[string]any{"name": n})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"models": models})
	}))
	t.Cleanup(srv.Close)
	return srv
}

func fakeLlamaServer(t *testing.T, model string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("/props", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"n_ctx":                       24576,
			"modalities":                  map[string]bool{"vision": true},
			"default_generation_settings": map[string]any{"n_ctx": 24576},
		})
	})
	mux.HandleFunc("/slots", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	})
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{
				"id":   model,
				"meta": map[string]any{"n_ctx_train": 32768},
			}},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func probeOnboarding(t *testing.T, srv *Server, query string) (int, onboarding.Report, []byte) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/panj/onboarding"+query, nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	var rep onboarding.Report
	_ = json.Unmarshal(rec.Body.Bytes(), &rep)
	return rec.Code, rep, rec.Body.Bytes()
}

func postOnboardingApply(t *testing.T, srv *Server, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/panj/onboarding/apply", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	return rec
}

func TestOnboardingProbe_NothingRunning(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	srv.Settings.LlamaCppBaseURL = closedAddr(t)
	srv.Settings.OllamaBaseURL = closedAddr(t)
	srv.Settings.LMStudioBaseURL = closedAddr(t)

	code, rep, raw := probeOnboarding(t, srv, "")
	if code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", code, raw)
	}
	if rep.Status != onboarding.StatusNeedsSetup {
		t.Errorf("status = %q, want %q", rep.Status, onboarding.StatusNeedsSetup)
	}
	if rep.NextStep != onboarding.StepInstall {
		t.Errorf("next_step = %q, want %q", rep.NextStep, onboarding.StepInstall)
	}
	if rep.Recommended != nil {
		t.Errorf("expected no recommendation, got %+v", rep.Recommended)
	}
	if len(rep.Options) != 3 {
		t.Fatalf("expected 3 options, got %d", len(rep.Options))
	}
	if !rep.NeedsWizard {
		t.Errorf("a fresh install should need the wizard")
	}
	if rep.SavedProvider != srv.Settings.Provider {
		t.Errorf("saved_provider = %q, want %q", rep.SavedProvider, srv.Settings.Provider)
	}
	for _, o := range rep.Options {
		if o.Reachable || o.Ready {
			t.Errorf("%s should not be reachable: %+v", o.Provider, o)
		}
		if o.Issue == "" || o.Fix == "" {
			t.Errorf("%s is missing issue/fix hints: %+v", o.Provider, o)
		}
	}
}

func TestOnboardingProbe_PicksRunningOllama(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	ollama := fakeOllamaServer(t, "llama3.2:latest")
	srv.Settings.LlamaCppBaseURL = closedAddr(t)
	srv.Settings.OllamaBaseURL = ollama.URL
	srv.Settings.LMStudioBaseURL = closedAddr(t)

	code, rep, raw := probeOnboarding(t, srv, "")
	if code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", code, raw)
	}
	if rep.Status != onboarding.StatusReady || rep.NextStep != onboarding.StepChat {
		t.Fatalf("expected ready/chat, got %q/%q: %s", rep.Status, rep.NextStep, raw)
	}
	if rep.Recommended == nil || rep.Recommended.Provider != onboarding.ProviderOllama {
		t.Fatalf("expected ollama recommendation, got %+v", rep.Recommended)
	}
	if rep.Recommended.Model != "llama3.2:latest" {
		t.Errorf("recommended model = %q", rep.Recommended.Model)
	}
	// The saved provider is still the stock llama.cpp default, which is down.
	if rep.Configured || !rep.NeedsWizard {
		t.Errorf("saved llama.cpp config cannot be considered working: configured=%v needs_wizard=%v", rep.Configured, rep.NeedsWizard)
	}
}

func TestOnboardingProbe_QueryOverridesSavedAddresses(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	llama := fakeLlamaServer(t, "Cvetka-R1-27B-Q4_K_M.gguf")
	srv.Settings.LlamaCppBaseURL = closedAddr(t)
	srv.Settings.OllamaBaseURL = closedAddr(t)
	srv.Settings.LMStudioBaseURL = closedAddr(t)
	srv.Settings.Provider = onboarding.ProviderLlamaCpp
	srv.Settings.Model = "Cvetka-R1-27B-Q4_K_M.gguf"

	query := "?llama_url=" + llama.URL + "/v1"
	code, rep, raw := probeOnboarding(t, srv, query)
	if code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", code, raw)
	}
	if rep.Recommended == nil || rep.Recommended.Provider != onboarding.ProviderLlamaCpp {
		t.Fatalf("expected llama.cpp recommendation, got %+v: %s", rep.Recommended, raw)
	}
	if rep.Recommended.PresetID != "cvetka-r1-27b" {
		t.Errorf("preset_id = %q, want cvetka-r1-27b", rep.Recommended.PresetID)
	}
	if !rep.Configured || rep.NeedsWizard {
		t.Errorf("saved llama.cpp + Cvetka should be configured: %+v", rep)
	}
}

func TestOnboardingApply_OllamaPersistsAndSkipsPreset(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	rec := postOnboardingApply(t, srv, `{"provider":"ollama","model":"llama3.2:latest","base_url":"http://127.0.0.1:11434"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var res struct {
		Status   string         `json:"status"`
		Provider string         `json:"provider"`
		Model    string         `json:"model"`
		Preset   string         `json:"preset"`
		Active   string         `json:"active"`
		Settings map[string]any `json:"settings"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed decoding response: %v", err)
	}
	if res.Status != "ok" || res.Provider != "ollama" || res.Model != "llama3.2:latest" {
		t.Errorf("unexpected envelope: %+v", res)
	}
	if res.Preset != "" || res.Active != "" {
		t.Errorf("ollama selection must not carry a llama.cpp preset: preset=%q active=%q", res.Preset, res.Active)
	}
	if srv.Settings.Provider != "ollama" || srv.Settings.OllamaBaseURL != "http://127.0.0.1:11434" {
		t.Errorf("live settings not updated: provider=%q url=%q", srv.Settings.Provider, srv.Settings.OllamaBaseURL)
	}
	if _, ok := res.Settings["ollama_base_url"]; !ok {
		t.Errorf("settings payload is missing ollama_base_url")
	}

	saved := config.LoadConfig()
	if saved == nil {
		t.Fatalf("LoadConfig returned nil")
	}
	if saved.Provider != "ollama" || saved.Model != "llama3.2:latest" {
		t.Errorf("persisted config not updated: provider=%q model=%q", saved.Provider, saved.Model)
	}
	if _, err := os.Stat(filepath.Join(config.DefaultConfigDir, "config.yaml")); err != nil {
		t.Errorf("expected config.yaml on disk: %v", err)
	}
}

func TestOnboardingApply_CvetkaSelectionAppliesPreset(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	rec := postOnboardingApply(t, srv, `{"provider":"llamacpp","model":"Cvetka-R1-27B-Q4_K_M.gguf","base_url":"http://127.0.0.1:8080"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var res struct {
		Preset   string         `json:"preset"`
		Active   string         `json:"active"`
		Settings map[string]any `json:"settings"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed decoding response: %v", err)
	}
	if res.Preset != "cvetka-r1-27b" || res.Active != "cvetka-r1-27b" {
		t.Errorf("expected cvetka preset, got preset=%q active=%q", res.Preset, res.Active)
	}
	if res.Settings["temperature"] != 0.6 || res.Settings["vision_enabled"] != true {
		t.Errorf("preset settings were not applied: %v", res.Settings)
	}
	if srv.Settings.ContextWindowOverride != 24576 {
		t.Errorf("context override = %d, want 24576", srv.Settings.ContextWindowOverride)
	}
}

func TestOnboardingApply_RejectsBadInput(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	before := *srv.Settings

	cases := []struct {
		name string
		body string
		code string
	}{
		{"missing provider", `{"model":"llama3.2:latest"}`, ErrCodeBadRequest},
		{"missing model", `{"provider":"ollama"}`, ErrCodeBadRequest},
		{"unknown provider", `{"provider":"openai","model":"gpt-4o-mini"}`, ErrCodeBadRequest},
		{"malformed json", `{"provider":`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := postOnboardingApply(t, srv, tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
			}
			var errRes struct {
				Code  string `json:"code"`
				Error string `json:"error"`
			}
			_ = json.Unmarshal(rec.Body.Bytes(), &errRes)
			if errRes.Error == "" {
				t.Errorf("expected an error message, got %s", rec.Body.String())
			}
			if tc.code != "" && errRes.Code != "" && errRes.Code != tc.code {
				t.Errorf("error code = %q, want %q", errRes.Code, tc.code)
			}
		})
	}

	if srv.Settings.Provider != before.Provider || srv.Settings.Model != before.Model {
		t.Errorf("rejected input must not change settings: provider=%q model=%q", srv.Settings.Provider, srv.Settings.Model)
	}
	if _, err := os.Stat(config.DefaultConfigPath); err == nil {
		t.Errorf("rejected input must not write config.yaml")
	}
}

func TestOnboardingProbe_ExemptFromPinButApplyIsProtected(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	srv.Settings.EnablePinAuth = true
	srv.Settings.MobilePin = "1234"
	srv.Settings.LlamaCppBaseURL = closedAddr(t)
	srv.Settings.OllamaBaseURL = closedAddr(t)
	srv.Settings.LMStudioBaseURL = closedAddr(t)

	// The probe runs before the shell has a PIN, so it is exempt like llama-health.
	handler := srv.authMiddleware(srv.Routes())
	probeReq := httptest.NewRequest(http.MethodGet, "/api/panj/onboarding", nil)
	probeRec := httptest.NewRecorder()
	handler.ServeHTTP(probeRec, probeReq)
	if probeRec.Code != http.StatusOK {
		t.Fatalf("probe should be reachable without PIN, got %d: %s", probeRec.Code, probeRec.Body.String())
	}
	// Applying settings changes the configuration, so it still needs the PIN.
	applyReq := httptest.NewRequest(http.MethodPost, "/api/panj/onboarding/apply",
		bytes.NewBufferString(`{"provider":"ollama","model":"llama3.2:latest"}`))
	applyReq.Header.Set("Content-Type", "application/json")
	applyRec := httptest.NewRecorder()
	handler.ServeHTTP(applyRec, applyReq)
	if applyRec.Code != http.StatusUnauthorized {
		t.Fatalf("apply without PIN should be 401, got %d: %s", applyRec.Code, applyRec.Body.String())
	}
	if srv.Settings.Provider == "ollama" {
		t.Errorf("unauthorized apply must not change settings")
	}
}
