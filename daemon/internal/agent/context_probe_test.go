package agent

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"panj-daemon/internal/config"
)

func TestResolveModelContextLimit_LlamaCppPropsAndSlots(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("PANJ_STATE_PATH", filepath.Join(tempDir, "harness_state.json"))

	srvProps := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/props":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"default_generation_settings": map[string]any{"n_ctx": 65536},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srvProps.Close()

	hm := NewHarnessManager(&config.Settings{
		Provider:        "llamacpp",
		Model:           "Cvetka-R1-27B-Q4_K_M.gguf",
		LlamaCppBaseURL: srvProps.URL + "/v1",
	})

	limit, src := hm.ResolveModelContextLimit("llamacpp", "Cvetka-R1-27B-Q4_K_M.gguf", 0)
	if limit != 65536 || src != "live" {
		t.Fatalf("expected (65536, live), got (%d, %q)", limit, src)
	}

	// Override must take precedence over live probe.
	ovLimit, ovSrc := hm.ResolveModelContextLimit("llamacpp", "Cvetka-R1-27B-Q4_K_M.gguf", 16384)
	if ovLimit != 16384 || ovSrc != "override" {
		t.Fatalf("expected (16384, override), got (%d, %q)", ovLimit, ovSrc)
	}

	// Fallback to /slots when /props is unavailable.
	srvSlots := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slots" {
			_ = json.NewEncoder(w).Encode([]map[string]any{{"n_ctx": 49152}})
			return
		}
		http.NotFound(w, r)
	}))
	defer srvSlots.Close()

	hmSlots := NewHarnessManager(&config.Settings{
		Provider:        "llamacpp",
		Model:           "Cvetka-R1-27B-Q4_K_M.gguf",
		LlamaCppBaseURL: srvSlots.URL,
	})
	slotLimit, slotSrc := hmSlots.ResolveModelContextLimit("llamacpp", "Cvetka-R1-27B-Q4_K_M.gguf", 0)
	if slotLimit != 49152 || slotSrc != "live" {
		t.Fatalf("expected (49152, live) from /slots, got (%d, %q)", slotLimit, slotSrc)
	}
}

func TestResolveModelContextLimit_OllamaAndLMStudio(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("PANJ_STATE_PATH", filepath.Join(tempDir, "harness_state.json"))

	srvOllama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/show" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"parameters": "temperature 0.6\nnum_ctx 24576",
				"model_info": map[string]any{"gemma4.context_length": 131072},
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer srvOllama.Close()

	srvLMStudio := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v0/models" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{"id": "cvetka-local", "state": "loaded", "loaded_context_length": 40960, "max_context_length": 131072},
				},
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer srvLMStudio.Close()

	hm := NewHarnessManager(&config.Settings{
		OllamaBaseURL:   srvOllama.URL,
		LMStudioBaseURL: srvLMStudio.URL + "/v1",
	})

	olLimit, olSrc := hm.ResolveModelContextLimit("ollama", "cvetka:latest", 0)
	if olLimit != 24576 || olSrc != "live" {
		t.Fatalf("expected Ollama (24576, live), got (%d, %q)", olLimit, olSrc)
	}

	lmLimit, lmSrc := hm.ResolveModelContextLimit("lmstudio", "cvetka-local", 0)
	if lmLimit != 40960 || lmSrc != "live" {
		t.Fatalf("expected LM Studio (40960, live), got (%d, %q)", lmLimit, lmSrc)
	}
}
