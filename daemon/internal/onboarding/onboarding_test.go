package onboarding

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"panj-daemon/internal/config"
)

// fakeLlama serves the llama.cpp endpoints the health probe reads.
func fakeLlama(t *testing.T, props map[string]any, models []string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("/props", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if props == nil {
			props = map[string]any{
				"n_ctx":                       24576,
				"modalities":                  map[string]bool{"vision": true},
				"default_generation_settings": map[string]any{"n_ctx": 24576},
			}
		}
		_ = json.NewEncoder(w).Encode(props)
	})
	mux.HandleFunc("/slots", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	})
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		data := make([]map[string]any, 0, len(models))
		for _, id := range models {
			data = append(data, map[string]any{"id": id, "meta": map[string]any{"n_ctx_train": 32768}})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func fakeOllama(t *testing.T, models []map[string]any) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"models": models})
	}))
	t.Cleanup(srv.Close)
	return srv
}

func fakeLMStudio(t *testing.T, v1Models []string, v0 []map[string]any) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/models":
			data := make([]map[string]any, 0, len(v1Models))
			for _, id := range v1Models {
				data = append(data, map[string]any{"id": id})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
		case "/api/v0/models":
			if v0 == nil {
				http.NotFound(w, r)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": v0})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// deadURL returns the address of a listener that has already been closed, so
// connecting to it fails immediately with a refused connection.
func deadURL(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()
	return url
}

func probe(t *testing.T, opts Options) Report {
	t.Helper()
	if opts.Timeout == 0 {
		opts.Timeout = 500 * time.Millisecond
	}
	return Probe(context.Background(), opts)
}

func optionFor(t *testing.T, rep Report, provider string) Option {
	t.Helper()
	for _, o := range rep.Options {
		if o.Provider == provider {
			return o
		}
	}
	t.Fatalf("option %q missing from report: %+v", provider, rep.Options)
	return Option{}
}

func TestProbeAllUnreachable(t *testing.T) {
	rep := probe(t, Options{
		LlamaCppURL: deadURL(t),
		OllamaURL:   deadURL(t),
		LMStudioURL: deadURL(t),
	})

	if rep.Status != StatusNeedsSetup {
		t.Errorf("status = %q, want %q", rep.Status, StatusNeedsSetup)
	}
	if rep.NextStep != StepInstall {
		t.Errorf("next_step = %q, want %q", rep.NextStep, StepInstall)
	}
	if rep.Recommended != nil {
		t.Errorf("expected no recommendation, got %+v", rep.Recommended)
	}
	if len(rep.Options) != 3 {
		t.Fatalf("expected 3 options, got %d", len(rep.Options))
	}
	wantOrder := []string{ProviderLlamaCpp, ProviderOllama, ProviderLMStudio}
	for i, want := range wantOrder {
		if rep.Options[i].Provider != want {
			t.Errorf("options[%d] = %q, want %q", i, rep.Options[i].Provider, want)
		}
	}
	for _, o := range rep.Options {
		if o.Reachable || o.Ready {
			t.Errorf("%s should not be reachable: %+v", o.Provider, o)
		}
		if strings.TrimSpace(o.Issue) == "" || strings.TrimSpace(o.Fix) == "" {
			t.Errorf("%s must explain the problem and how to fix it: %+v", o.Provider, o)
		}
		if o.Label == "" {
			t.Errorf("%s must carry a display label", o.Provider)
		}
	}
	if rep.Summary == "" || rep.Detail == "" {
		t.Errorf("expected summary and detail, got %q / %q", rep.Summary, rep.Detail)
	}
	if rep.CheckedAt == "" {
		t.Errorf("checked_at must be populated")
	}
}

func TestProbePrefersReadyLlamaCppWithCvetkaPreset(t *testing.T) {
	llama := fakeLlama(t, nil, []string{"Cvetka-R1-27B-Q4_K_M.gguf"})
	rep := probe(t, Options{
		LlamaCppURL: llama.URL + "/v1",
		OllamaURL:   deadURL(t),
		LMStudioURL: deadURL(t),
	})

	if rep.Status != StatusReady {
		t.Fatalf("status = %q, want %q (report: %+v)", rep.Status, StatusReady, rep)
	}
	if rep.NextStep != StepChat {
		t.Errorf("next_step = %q, want %q", rep.NextStep, StepChat)
	}
	if rep.Recommended == nil {
		t.Fatal("expected a recommendation")
	}
	rec := rep.Recommended
	if rec.Provider != ProviderLlamaCpp {
		t.Errorf("recommended provider = %q, want %q", rec.Provider, ProviderLlamaCpp)
	}
	if rec.Model != "Cvetka-R1-27B-Q4_K_M.gguf" {
		t.Errorf("recommended model = %q", rec.Model)
	}
	if rec.PresetID != "cvetka-r1-27b" {
		t.Errorf("recommended preset_id = %q, want cvetka-r1-27b", rec.PresetID)
	}
	if !strings.Contains(rec.Message, "llama.cpp") {
		t.Errorf("message should mention the label, got %q", rec.Message)
	}

	opt := optionFor(t, rep, ProviderLlamaCpp)
	if !opt.Reachable || !opt.Ready {
		t.Errorf("llama.cpp option should be ready: %+v", opt)
	}
	if len(opt.Models) != 1 || opt.Models[0] != "Cvetka-R1-27B-Q4_K_M.gguf" {
		t.Errorf("unexpected models: %+v", opt.Models)
	}
	if opt.Notice != "" {
		t.Errorf("healthy server should not carry a notice, got %q", opt.Notice)
	}
	if !strings.HasSuffix(opt.BaseURL, "127.0.0.1") && !strings.Contains(opt.BaseURL, "127.0.0.1:") {
		t.Errorf("base url should be normalized without /v1, got %q", opt.BaseURL)
	}
	if strings.HasSuffix(opt.BaseURL, "/v1") {
		t.Errorf("base url should drop /v1, got %q", opt.BaseURL)
	}
}

func TestProbeLlamaAdvisoryBecomesNotice(t *testing.T) {
	// Small context yields a warning; the server is still usable so the wizard
	// stays on "ready" and keeps the advice as a notice.
	llama := fakeLlama(t, map[string]any{
		"n_ctx":                       2048,
		"modalities":                  map[string]bool{"vision": true},
		"default_generation_settings": map[string]any{"n_ctx": 2048},
	}, []string{"Cvetka-R1-27B-Q4_K_M.gguf"})

	rep := probe(t, Options{
		LlamaCppURL: llama.URL,
		OllamaURL:   deadURL(t),
		LMStudioURL: deadURL(t),
	})

	opt := optionFor(t, rep, ProviderLlamaCpp)
	if !opt.Ready {
		t.Fatalf("expected ready option, got %+v", opt)
	}
	if !strings.Contains(opt.Notice, "Kontekst") {
		t.Errorf("expected context notice, got %q", opt.Notice)
	}
	if rep.Status != StatusReady || rep.NextStep != StepChat {
		t.Errorf("expected ready/chat, got %q/%q", rep.Status, rep.NextStep)
	}
}

func TestProbeFallsBackToOllamaAndFiltersCloudAndEmbedding(t *testing.T) {
	ollama := fakeOllama(t, []map[string]any{
		{"name": "nomic-embed-text:latest"},
		{"name": "qwen3:cloud", "remote_host": "https://ollama.com"},
		{"name": "llama3.2:latest"},
	})
	rep := probe(t, Options{
		LlamaCppURL: deadURL(t),
		OllamaURL:   ollama.URL,
		LMStudioURL: deadURL(t),
	})

	if rep.Status != StatusReady || rep.NextStep != StepChat {
		t.Fatalf("expected ready/chat, got %q/%q", rep.Status, rep.NextStep)
	}
	opt := optionFor(t, rep, ProviderOllama)
	if !opt.Reachable || !opt.Ready {
		t.Fatalf("ollama option should be ready: %+v", opt)
	}
	if len(opt.Models) != 2 {
		t.Fatalf("cloud model should be filtered out, got %+v", opt.Models)
	}
	for _, m := range opt.Models {
		if strings.Contains(m, ":cloud") {
			t.Errorf("cloud model leaked into options: %q", m)
		}
	}
	if opt.Model != "llama3.2:latest" {
		t.Errorf("embedding model should not be recommended, got %q", opt.Model)
	}
	if rep.Recommended == nil || rep.Recommended.Provider != ProviderOllama {
		t.Fatalf("expected ollama recommendation, got %+v", rep.Recommended)
	}
	if rep.Recommended.Model != "llama3.2:latest" {
		t.Errorf("recommended model = %q", rep.Recommended.Model)
	}
	if rep.Recommended.PresetID != "" {
		t.Errorf("ollama model should not carry a llama.cpp preset, got %q", rep.Recommended.PresetID)
	}
}

func TestProbeOllamaWithoutModelsGivesPullHint(t *testing.T) {
	ollama := fakeOllama(t, nil)
	rep := probe(t, Options{
		LlamaCppURL: deadURL(t),
		OllamaURL:   ollama.URL,
		LMStudioURL: deadURL(t),
	})

	if rep.Status != StatusNeedsSetup {
		t.Errorf("status = %q, want %q", rep.Status, StatusNeedsSetup)
	}
	if rep.NextStep != StepStart {
		t.Errorf("next_step = %q, want %q", rep.NextStep, StepStart)
	}
	opt := optionFor(t, rep, ProviderOllama)
	if !opt.Reachable {
		t.Errorf("ollama should be reported reachable: %+v", opt)
	}
	if opt.Ready {
		t.Errorf("ollama without models must not be ready: %+v", opt)
	}
	if !strings.Contains(opt.Issue, "nima prenesenega modela") {
		t.Errorf("unexpected issue: %q", opt.Issue)
	}
	if opt.FixCommand != "ollama pull "+DefaultOllamaPull {
		t.Errorf("fix_command = %q, want ollama pull %s", opt.FixCommand, DefaultOllamaPull)
	}
	if !strings.Contains(rep.Summary, "Ollama") {
		t.Errorf("summary should name Ollama, got %q", rep.Summary)
	}
}

func TestProbePrefersLoadedLMStudioModel(t *testing.T) {
	lm := fakeLMStudio(t,
		[]string{"qwen2.5-coder-7b-instruct", "mistral-nemo-instruct"},
		[]map[string]any{
			{"id": "qwen2.5-coder-7b-instruct", "state": "not-loaded"},
			{"id": "mistral-nemo-instruct", "state": "loaded"},
		},
	)
	rep := probe(t, Options{
		LlamaCppURL: deadURL(t),
		OllamaURL:   deadURL(t),
		LMStudioURL: lm.URL + "/v1",
	})

	if rep.Status != StatusReady || rep.NextStep != StepChat {
		t.Fatalf("expected ready/chat, got %q/%q (report: %+v)", rep.Status, rep.NextStep, rep)
	}
	if rep.Recommended == nil || rep.Recommended.Provider != ProviderLMStudio {
		t.Fatalf("expected lmstudio recommendation, got %+v", rep.Recommended)
	}
	if rep.Recommended.Model != "mistral-nemo-instruct" {
		t.Errorf("loaded model should win, got %q", rep.Recommended.Model)
	}
	opt := optionFor(t, rep, ProviderLMStudio)
	if len(opt.Models) != 2 {
		t.Errorf("expected both models, got %+v", opt.Models)
	}
	if strings.HasSuffix(opt.BaseURL, "/v1") {
		t.Errorf("base url should drop /v1, got %q", opt.BaseURL)
	}
}

func TestProbeLMStudioWithoutModels(t *testing.T) {
	lm := fakeLMStudio(t, nil, nil)
	rep := probe(t, Options{
		LlamaCppURL: deadURL(t),
		OllamaURL:   deadURL(t),
		LMStudioURL: lm.URL,
	})

	if rep.Status != StatusNeedsSetup || rep.NextStep != StepStart {
		t.Fatalf("expected needs_setup/start, got %q/%q", rep.Status, rep.NextStep)
	}
	opt := optionFor(t, rep, ProviderLMStudio)
	if !opt.Reachable || opt.Ready {
		t.Errorf("lmstudio should be reachable but not ready: %+v", opt)
	}
	if !strings.Contains(opt.Fix, "LM Studiu") {
		t.Errorf("expected LM Studio hint, got %q", opt.Fix)
	}
}

func TestProbePrefersConfiguredProvider(t *testing.T) {
	llama := fakeLlama(t, nil, []string{"Cvetka-R1-27B-Q4_K_M.gguf"})
	ollama := fakeOllama(t, []map[string]any{{"name": "llama3.2:latest"}})

	base := Options{
		LlamaCppURL: llama.URL,
		OllamaURL:   ollama.URL,
		LMStudioURL: deadURL(t),
	}

	// Default order: llama.cpp wins over Ollama.
	rep := probe(t, base)
	if rep.Recommended == nil || rep.Recommended.Provider != ProviderLlamaCpp {
		t.Fatalf("expected llama.cpp by default, got %+v", rep.Recommended)
	}

	// When the user already configured Ollama and it works, recommend that.
	withPrefer := base
	withPrefer.Prefer = "ollama"
	rep = probe(t, withPrefer)
	if rep.Recommended == nil || rep.Recommended.Provider != ProviderOllama {
		t.Fatalf("expected configured ollama to be preferred, got %+v", rep.Recommended)
	}

	// A preference for a dead backend falls back to the default order.
	withDeadPrefer := base
	withDeadPrefer.Prefer = ProviderLMStudio
	rep = probe(t, withDeadPrefer)
	if rep.Recommended == nil || rep.Recommended.Provider != ProviderLlamaCpp {
		t.Fatalf("expected fallback to llama.cpp, got %+v", rep.Recommended)
	}
}

func TestProbeInvalidURLReportedPerOption(t *testing.T) {
	rep := probe(t, Options{
		LlamaCppURL: deadURL(t),
		OllamaURL:   "ftp://not-http",
		LMStudioURL: deadURL(t),
	})

	opt := optionFor(t, rep, ProviderOllama)
	if opt.Reachable || opt.Ready {
		t.Errorf("invalid url must not be reachable: %+v", opt)
	}
	if !strings.Contains(opt.Issue, "ni veljaven") {
		t.Errorf("issue should explain the invalid url, got %q", opt.Issue)
	}
	if !strings.Contains(opt.Fix, "npr.") {
		t.Errorf("fix should show a valid example, got %q", opt.Fix)
	}
	if rep.Status != StatusNeedsSetup || rep.NextStep != StepInstall {
		t.Errorf("expected needs_setup/install, got %q/%q", rep.Status, rep.NextStep)
	}
}

func TestProbeLlamaOnlyLoadingIsNotReady(t *testing.T) {
	// /health answering 503 with a loading message means the model is still
	// being loaded: report it as not ready with llama.cpp's loading advice.
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":{"message":"Loading model","type":"unavailable_error","code":503}}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	rep := probe(t, Options{
		LlamaCppURL: srv.URL,
		OllamaURL:   deadURL(t),
		LMStudioURL: deadURL(t),
	})

	opt := optionFor(t, rep, ProviderLlamaCpp)
	if opt.Reachable || opt.Ready {
		t.Errorf("loading model must not be ready: %+v", opt)
	}
	if !strings.Contains(opt.Issue, "nalaga") {
		t.Errorf("issue should mention loading, got %q", opt.Issue)
	}
	if rep.NextStep != StepInstall {
		t.Errorf("next_step = %q, want %q", rep.NextStep, StepInstall)
	}
}

func TestProbeReportsSavedConfiguredState(t *testing.T) {
	llama := fakeLlama(t, nil, []string{"Cvetka-R1-27B-Q4_K_M.gguf"})
	ollama := fakeOllama(t, []map[string]any{{"name": "llama3.2:latest"}})

	// Saved llama.cpp + Cvetka that is actually running: no wizard needed.
	rep := probe(t, Options{
		LlamaCppURL: llama.URL,
		OllamaURL:   deadURL(t),
		LMStudioURL: deadURL(t),
		Prefer:      "llamacpp",
		PreferModel: "Cvetka-R1-27B-Q4_K_M.gguf",
	})
	if !rep.Configured || rep.NeedsWizard {
		t.Errorf("running saved backend should be configured: %+v", rep)
	}
	if rep.SavedProvider != "llamacpp" || rep.SavedModel != "Cvetka-R1-27B-Q4_K_M.gguf" {
		t.Errorf("saved fields not echoed: %q / %q", rep.SavedProvider, rep.SavedModel)
	}

	// Saved model that the server does not offer: wizard is needed.
	rep = probe(t, Options{
		LlamaCppURL: llama.URL,
		OllamaURL:   deadURL(t),
		LMStudioURL: deadURL(t),
		Prefer:      "llamacpp",
		PreferModel: "some-missing-model.gguf",
	})
	if rep.Configured || !rep.NeedsWizard {
		t.Errorf("missing saved model must need the wizard: %+v", rep)
	}

	// Ollama's ":latest" shorthand matches an unprefixed saved name.
	rep = probe(t, Options{
		LlamaCppURL: deadURL(t),
		OllamaURL:   ollama.URL,
		LMStudioURL: deadURL(t),
		Prefer:      "ollama",
		PreferModel: "llama3.2",
	})
	if !rep.Configured || rep.NeedsWizard {
		t.Errorf("ollama shorthand should match: %+v", rep)
	}

	// Saved provider is a cloud one: always needs the wizard.
	rep = probe(t, Options{
		LlamaCppURL: llama.URL,
		OllamaURL:   deadURL(t),
		LMStudioURL: deadURL(t),
		Prefer:      "openai",
		PreferModel: "gpt-4o-mini",
	})
	if rep.Configured || !rep.NeedsWizard {
		t.Errorf("cloud provider must need local onboarding: %+v", rep)
	}
}

func TestApplySelectionAppliesCvetkaPresetForLlamaCpp(t *testing.T) {
	s := config.NewDefaultSettings()
	s.Provider = "openai"
	s.Model = "gpt-4o-mini"

	presetID, err := ApplySelection(s, "llama.cpp", "Cvetka-R1-27B-Q4_K_M.gguf", "http://127.0.0.1:9090/")
	if err != nil {
		t.Fatalf("ApplySelection returned error: %v", err)
	}
	if presetID != "cvetka-r1-27b" {
		t.Errorf("presetID = %q, want cvetka-r1-27b", presetID)
	}
	if s.Provider != ProviderLlamaCpp {
		t.Errorf("provider = %q, want %q", s.Provider, ProviderLlamaCpp)
	}
	if s.Model != "Cvetka-R1-27B-Q4_K_M.gguf" {
		t.Errorf("model = %q", s.Model)
	}
	if s.ContextWindowOverride != 24576 {
		t.Errorf("context override = %d, want 24576 (from preset)", s.ContextWindowOverride)
	}
	if !s.VisionEnabled {
		t.Errorf("vision should be enabled by the preset")
	}
	if s.LlamaCppBaseURL != "http://127.0.0.1:9090/" {
		t.Errorf("llamacpp base url = %q", s.LlamaCppBaseURL)
	}
	if config.ActivePresetID(s) != "cvetka-r1-27b" {
		t.Errorf("expected active preset to report cvetka-r1-27b, got %q", config.ActivePresetID(s))
	}
}

func TestApplySelectionKeepsOllamaModelName(t *testing.T) {
	s := config.NewDefaultSettings()
	presetID, err := ApplySelection(s, "ollama", "llama3.2:latest", "http://127.0.0.1:11434")
	if err != nil {
		t.Fatalf("ApplySelection returned error: %v", err)
	}
	if presetID != "" {
		t.Errorf("ollama model must not pick up a llama.cpp preset, got %q", presetID)
	}
	if s.Provider != ProviderOllama || s.Model != "llama3.2:latest" {
		t.Errorf("settings not applied: provider=%q model=%q", s.Provider, s.Model)
	}
	if s.OllamaBaseURL != "http://127.0.0.1:11434" {
		t.Errorf("ollama base url = %q", s.OllamaBaseURL)
	}
	if s.LlamaCppBaseURL != config.NewDefaultSettings().LlamaCppBaseURL {
		t.Errorf("unrelated base urls must stay untouched, got %q", s.LlamaCppBaseURL)
	}
}

func TestApplySelectionLeavesBaseURLWhenEmpty(t *testing.T) {
	s := config.NewDefaultSettings()
	s.LMStudioBaseURL = "http://127.0.0.1:1234"

	if _, err := ApplySelection(s, "lmstudio", "mistral-nemo-instruct", ""); err != nil {
		t.Fatalf("ApplySelection returned error: %v", err)
	}
	if s.LMStudioBaseURL != "http://127.0.0.1:1234" {
		t.Errorf("empty base url must keep the saved address, got %q", s.LMStudioBaseURL)
	}
	if s.Provider != ProviderLMStudio || s.Model != "mistral-nemo-instruct" {
		t.Errorf("settings not applied: provider=%q model=%q", s.Provider, s.Model)
	}
}

func TestApplySelectionRejectsBadInput(t *testing.T) {
	if _, err := ApplySelection(nil, "ollama", "x", ""); err == nil {
		t.Errorf("nil settings must return an error")
	}
	s := config.NewDefaultSettings()
	if _, err := ApplySelection(s, "openai", "gpt-4o-mini", ""); err == nil {
		t.Errorf("cloud providers are not local onboarding choices")
	} else if !strings.Contains(err.Error(), "unknown local provider") {
		t.Errorf("unexpected error: %v", err)
	}
	if _, err := ApplySelection(s, "ollama", "   ", ""); err == nil {
		t.Errorf("empty model must return an error")
	} else if !strings.Contains(err.Error(), "model is required") {
		t.Errorf("unexpected error: %v", err)
	}
	if s.Provider != "llamacpp" || s.Model != "Cvetka-R1-27B-Q4_K_M.gguf" {
		t.Errorf("rejected input must not change settings, got provider=%q model=%q", s.Provider, s.Model)
	}
}
