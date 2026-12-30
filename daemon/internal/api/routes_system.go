package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
	"panj-daemon/internal/config"
	"panj-daemon/internal/updater"
)

// ---------------------------------------------------------------------------
// Route Handlers
// ---------------------------------------------------------------------------

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	uptime := time.Since(s.StartTime).Seconds()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"version": updater.CurrentVersion + "-go",
		"engine":  "go",
		"uptime":  uptime,
	})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "idle",
		"model":    s.Settings.Model,
		"provider": s.Settings.Provider,
		"engine":   "go",
	})
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	dict := config.SerializeSettingsDict(s.Settings)
	resp := make(map[string]any, len(dict)+2)
	for k, v := range dict {
		resp[k] = v
	}
	resp["status"] = "ok"
	resp["settings"] = dict
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleSaveSettings(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if !decodeJSONBody(w, r, &body) {
		return
	}
	if err := config.ApplySettingsUpdate(s.Settings, body); err != nil {
		writeWrappedError(w, http.StatusInternalServerError, ErrCodeInternal, "failed applying settings update", err)
		return
	}
	s.Harness.UpdateSettings(s.Settings)
	dict := config.SerializeSettingsDict(s.Settings)
	resp := make(map[string]any, len(dict)+2)
	for k, v := range dict {
		resp[k] = v
	}
	resp["status"] = "ok"
	resp["settings"] = dict
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleModels(w http.ResponseWriter, r *http.Request) {
	ollamaURL := r.URL.Query().Get("ollama_url")
	ollamaAPIURL := r.URL.Query().Get("ollama_api_url")
	ollamaKey := r.URL.Query().Get("ollama_key")
	llamacppURL := r.URL.Query().Get("llamacpp_url")
	lmstudioURL := r.URL.Query().Get("lmstudio_url")

	cfg := s.Settings
	if ollamaAPIURL != "" || llamacppURL != "" || lmstudioURL != "" {
		copyCfg := *s.Settings
		if ollamaAPIURL != "" {
			copyCfg.OllamaAPIBaseURL = ollamaAPIURL
		}
		if llamacppURL != "" {
			copyCfg.LlamaCppBaseURL = llamacppURL
		}
		if lmstudioURL != "" {
			copyCfg.LMStudioBaseURL = lmstudioURL
		}
		cfg = &copyCfg
	}

	modelsData := config.DiscoverModels(cfg, ollamaURL, ollamaKey)
	writeJSON(w, http.StatusOK, modelsData)
}

func (s *Server) handleNetworkInfo(w http.ResponseWriter, r *http.Request) {
	netInfo := config.GetNetworkInfo(s.Settings, s.Port)
	writeJSON(w, http.StatusOK, netInfo)
}

// ---------------------------------------------------------------------------
// Auto-Updater Handlers
// ---------------------------------------------------------------------------

func (s *Server) handleGetUpdates(w http.ResponseWriter, r *http.Request) {
	updateURL := ""
	autoUpdateEnabled := true
	if s.Settings != nil {
		updateURL = s.Settings.UpdateServerURL
		autoUpdateEnabled = s.Settings.AutoUpdateEnabled
	}
	res := updater.CheckForUpdates(updateURL, autoUpdateEnabled)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleCheckUpdates(w http.ResponseWriter, r *http.Request) {
	updateURL := ""
	autoUpdateEnabled := true
	if s.Settings != nil {
		updateURL = s.Settings.UpdateServerURL
		autoUpdateEnabled = s.Settings.AutoUpdateEnabled
	}

	if r.Body != nil {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil && body != nil {
			if customURL, ok := body["update_server_url"].(string); ok && strings.TrimSpace(customURL) != "" {
				updateURL = strings.TrimSpace(customURL)
			}
			if b, ok := body["auto_update_enabled"].(bool); ok {
				autoUpdateEnabled = b
			}
		}
	}

	res := updater.CheckForUpdates(updateURL, autoUpdateEnabled)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleApplyUpdate(w http.ResponseWriter, r *http.Request) {
	updateURL := ""
	if s.Settings != nil {
		updateURL = s.Settings.UpdateServerURL
	}

	if r.Body != nil {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil && body != nil {
			if customURL, ok := body["update_server_url"].(string); ok && strings.TrimSpace(customURL) != "" {
				updateURL = strings.TrimSpace(customURL)
			}
		}
	}

	res, err := updater.ApplyUpdate(updateURL)
	if err != nil {
		writeWrappedError(w, http.StatusInternalServerError, ErrCodeInternal, "failed to apply update", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	if restarting, _ := res["restarting"].(bool); restarting {
		targetExe, _ := res["target_exe"].(string)
		if targetExe != "" {
			go func(tExe string) {
				time.Sleep(500 * time.Millisecond)
				_ = updater.RestartProcess(tExe)
			}(targetExe)
		}
	}
}

func (s *Server) handlePromptModifiers(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		res := s.Harness.SetPromptModifiers(nil, nil)
		writeJSON(w, http.StatusOK, res)
		return
	}
	var body map[string]any
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	var cPtr, pPtr *bool
	if v, ok := body["caveman_mode"].(bool); ok {
		c := v
		cPtr = &c
	}
	if v, ok := body["ponytail_mode"].(bool); ok {
		p := v
		pPtr = &p
	}
	res := s.Harness.SetPromptModifiers(cPtr, pPtr)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleProviderModels(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Provider string `json:"provider"`
		BaseURL  string `json:"base_url"`
		APIKey   string `json:"api_key"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}

	provider := strings.ToLower(strings.TrimSpace(body.Provider))
	if provider == "" {
		writeError(w, http.StatusBadRequest, "Manjka ponudnik (provider)")
		return
	}

	baseURL := strings.TrimRight(strings.TrimSpace(body.BaseURL), "/")
	apiKey := strings.TrimSpace(body.APIKey)
	if s.Settings != nil {
		if apiKey == "" {
			if provider == "ollama" {
				if k := strings.TrimSpace(s.Settings.APIKeys["ollama-api"]); k != "" {
					apiKey = k
				} else if k := strings.TrimSpace(s.Settings.APIKeys["ollama"]); k != "" {
					apiKey = k
				}
			} else if k, ok := s.Settings.APIKeys[provider]; ok {
				apiKey = strings.TrimSpace(k)
			}
		}
		if baseURL == "" {
			switch provider {
			case "ollama":
				baseURL = strings.TrimRight(strings.TrimSpace(s.Settings.OllamaBaseURL), "/")
			case "llamacpp":
				baseURL = strings.TrimRight(strings.TrimSpace(s.Settings.LlamaCppBaseURL), "/")
			case "lmstudio":
				baseURL = strings.TrimRight(strings.TrimSpace(s.Settings.LMStudioBaseURL), "/")
			case "openai":
				baseURL = strings.TrimRight(strings.TrimSpace(s.Settings.OpenAIBaseURL), "/")
			}
		}
	}

	seen := make(map[string]struct{})
	models := make([]string, 0)
	addModel := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" {
			return
		}
		if _, exists := seen[id]; !exists {
			seen[id] = struct{}{}
			models = append(models, id)
		}
	}

	if provider == "ollama" {
		if baseURL == "" {
			baseURL = "http://127.0.0.1:11434"
		}
		lowBase := strings.ToLower(baseURL)
		isLoopback := strings.Contains(lowBase, "localhost") || strings.Contains(lowBase, "127.0.0.1") || strings.Contains(lowBase, "[::1]")
		client := &http.Client{Timeout: 10 * time.Second}

		fetchTags := func(targetURL string, authKey string) error {
			tagsURL := strings.TrimRight(targetURL, "/") + "/api/tags"
			req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, tagsURL, nil)
			if err != nil {
				return fmt.Errorf("build ollama tags request for %s: %w", tagsURL, err)
			}
			if authKey != "" {
				req.Header.Set("Authorization", "Bearer "+authKey)
			}
			resp, err := client.Do(req)
			if err != nil {
				return fmt.Errorf("request ollama tags from %s: %w", tagsURL, err)
			}
			defer resp.Body.Close()
			rawBody, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
			if err != nil {
				return fmt.Errorf("read ollama tags response from %s: %w", tagsURL, err)
			}
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				return fmt.Errorf("ollama tags endpoint %s returned HTTP %d: %s", tagsURL, resp.StatusCode, strings.TrimSpace(string(rawBody)))
			}
			var parsed struct {
				Models []struct {
					Name string `json:"name"`
				} `json:"models"`
			}
			if err := json.Unmarshal(rawBody, &parsed); err != nil {
				return fmt.Errorf("decode ollama tags response from %s: %w", tagsURL, err)
			}
			for _, m := range parsed.Models {
				addModel(m.Name)
			}
			return nil
		}

		localKey := ""
		if !isLoopback {
			localKey = apiKey
		}
		anyOK := false
		var lastErr error
		if err := fetchTags(baseURL, localKey); err == nil {
			anyOK = true
		} else {
			lastErr = err
		}

		if apiKey != "" && isLoopback {
			cloudBase := "https://ollama.com"
			if s.Settings != nil && strings.TrimSpace(s.Settings.OllamaAPIBaseURL) != "" {
				cloudBase = strings.TrimRight(strings.TrimSpace(s.Settings.OllamaAPIBaseURL), "/")
			}
			if err := fetchTags(cloudBase, apiKey); err == nil {
				anyOK = true
			} else if lastErr == nil {
				lastErr = err
			}
		}

		if !anyOK {
			if lastErr != nil {
				writeWrappedError(w, http.StatusBadGateway, ErrCodeBadGateway, "Povezava z Ollama ni uspela", lastErr)
			} else {
				writeErrorCode(w, http.StatusBadGateway, ErrCodeBadGateway, "Povezava z Ollama ni uspela")
			}
			return
		}
		sort.Strings(models)
		writeJSON(w, http.StatusOK, map[string]any{
			"status":   "ok",
			"provider": provider,
			"models":   models,
		})
		return
	}

	var reqURL string
	headers := make(map[string]string)

	switch provider {
	case "openai", "llamacpp", "lmstudio":
		if baseURL == "" {
			switch provider {
			case "openai":
				baseURL = "https://api.openai.com/v1"
			case "llamacpp":
				baseURL = "http://127.0.0.1:8080/v1"
			case "lmstudio":
				baseURL = "http://127.0.0.1:1234/v1"
			}
		}
		if !strings.HasSuffix(baseURL, "/v1") && (provider == "llamacpp" || provider == "lmstudio") {
			reqURL = baseURL + "/v1/models"
		} else {
			reqURL = baseURL + "/models"
		}
		if apiKey != "" {
			headers["Authorization"] = "Bearer " + apiKey
		}
	case "anthropic":
		if apiKey == "" {
			writeError(w, http.StatusBadRequest, "Manjka API ključ za Anthropic")
			return
		}
		if baseURL == "" {
			baseURL = "https://api.anthropic.com/v1"
		}
		reqURL = baseURL + "/models"
		headers["x-api-key"] = apiKey
		headers["anthropic-version"] = "2023-06-01"
	case "gemini", "google":
		if apiKey == "" {
			writeError(w, http.StatusBadRequest, "Manjka API ključ za Google Gemini")
			return
		}
		if baseURL == "" {
			baseURL = "https://generativelanguage.googleapis.com"
		}
		reqURL = fmt.Sprintf("%s/v1beta/models?key=%s", baseURL, url.QueryEscape(apiKey))
	default:
		writeError(w, http.StatusBadRequest, "Nepodprt ponudnik: "+provider)
		return
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, reqURL, nil)
	if err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "Neveljaven naslov strežnika", err)
		return
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		writeWrappedError(w, http.StatusBadGateway, ErrCodeBadGateway, "Povezava s ponudnikom ni uspela", err)
		return
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		writeWrappedError(w, http.StatusBadGateway, ErrCodeBadGateway, "Branje odgovora ponudnika ni uspelo", err)
		return
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		writeErrorCode(w, http.StatusBadGateway, ErrCodeBadGateway, fmt.Sprintf("Ponudnik je vrnil HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(rawBody))))
		return
	}

	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.Unmarshal(rawBody, &parsed); err != nil {
		writeWrappedError(w, http.StatusBadGateway, ErrCodeBadGateway, "Neveljaven JSON odgovor ponudnika", err)
		return
	}

	if provider == "gemini" || provider == "google" {
		for _, m := range parsed.Models {
			addModel(strings.TrimPrefix(m.Name, "models/"))
		}
	} else {
		for _, m := range parsed.Data {
			addModel(m.ID)
		}
	}
	sort.Strings(models)

	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ok",
		"provider": provider,
		"models":   models,
	})
}
