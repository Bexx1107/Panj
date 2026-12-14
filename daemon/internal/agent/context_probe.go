package agent

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const contextProbeTTL = 20 * time.Second

type cachedContextProbe struct {
	limit     int
	fetchedAt time.Time
}

var (
	contextProbeMu    sync.RWMutex
	contextProbeCache = make(map[string]cachedContextProbe)
	contextProbeHTTP  = &http.Client{Timeout: 1500 * time.Millisecond}
)

func normalizeProbeBaseURL(raw string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(raw), "/")
	return strings.TrimSuffix(trimmed, "/v1")
}

// ResolveModelContextLimit determines the active context window (in tokens) and its source
// ("override", "live", or "default"), probing local servers when appropriate without holding hm.mu.
func (hm *HarnessManager) ResolveModelContextLimit(provider, model string, override int) (int, string) {
	if override > 0 {
		return override, "override"
	}

	var baseURL string
	normProvider := strings.ToLower(strings.TrimSpace(provider))
	if hm != nil {
		hm.mu.RLock()
		if hm.settings != nil {
			if normProvider == "" {
				normProvider = strings.ToLower(strings.TrimSpace(hm.settings.Provider))
			}
			switch normProvider {
			case "llamacpp":
				baseURL = hm.settings.LlamaCppBaseURL
			case "ollama":
				baseURL = hm.settings.OllamaBaseURL
			case "lmstudio":
				baseURL = hm.settings.LMStudioBaseURL
			}
		}
		hm.mu.RUnlock()
	}

	switch normProvider {
	case "llamacpp":
		if strings.TrimSpace(baseURL) == "" {
			baseURL = "http://127.0.0.1:8080"
		}
	case "ollama":
		if strings.TrimSpace(baseURL) == "" {
			baseURL = "http://127.0.0.1:11434"
		}
	case "lmstudio":
		if strings.TrimSpace(baseURL) == "" {
			baseURL = "http://127.0.0.1:1234"
		}
	default:
		return GetModelContextLimit(model, 0), "default"
	}

	if liveLimit := probeLocalContextLimit(normProvider, baseURL, model); liveLimit > 0 {
		return liveLimit, "live"
	}
	return GetModelContextLimit(model, 0), "default"
}

func probeLocalContextLimit(provider, baseURL, model string) int {
	base := normalizeProbeBaseURL(baseURL)
	if base == "" {
		return 0
	}
	cacheKey := provider + "|" + base + "|" + model

	contextProbeMu.RLock()
	if entry, ok := contextProbeCache[cacheKey]; ok && time.Since(entry.fetchedAt) < contextProbeTTL {
		contextProbeMu.RUnlock()
		return entry.limit
	}
	contextProbeMu.RUnlock()

	var limit int
	switch provider {
	case "llamacpp":
		limit = probeLlamaCppContext(base, model)
	case "ollama":
		limit = probeOllamaContext(base, model)
	case "lmstudio":
		limit = probeLMStudioContext(base, model)
	}

	contextProbeMu.Lock()
	contextProbeCache[cacheKey] = cachedContextProbe{limit: limit, fetchedAt: time.Now()}
	contextProbeMu.Unlock()
	return limit
}

func probeGETJSON(url string, dst any) bool {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	resp, err := contextProbeHTTP.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return false
	}
	return json.Unmarshal(body, dst) == nil
}

func probeLlamaCppContext(base, model string) int {
	var props struct {
		NCtx int `json:"n_ctx"`
		Def  struct {
			NCtx int `json:"n_ctx"`
		} `json:"default_generation_settings"`
	}
	if probeGETJSON(base+"/props", &props) {
		if props.Def.NCtx > 0 {
			return props.Def.NCtx
		}
		if props.NCtx > 0 {
			return props.NCtx
		}
	}

	var slots []struct {
		NCtx int `json:"n_ctx"`
	}
	if probeGETJSON(base+"/slots", &slots) {
		for _, s := range slots {
			if s.NCtx > 0 {
				return s.NCtx
			}
		}
	}

	var models struct {
		Data []struct {
			ID   string `json:"id"`
			Meta struct {
				NCtxTrain int `json:"n_ctx_train"`
			} `json:"meta"`
		} `json:"data"`
	}
	if probeGETJSON(base+"/v1/models", &models) && len(models.Data) > 0 {
		for _, m := range models.Data {
			if model != "" && (strings.EqualFold(m.ID, model) || strings.Contains(strings.ToLower(m.ID), strings.ToLower(model))) {
				if m.Meta.NCtxTrain > 0 {
					return m.Meta.NCtxTrain
				}
			}
		}
		if models.Data[0].Meta.NCtxTrain > 0 {
			return models.Data[0].Meta.NCtxTrain
		}
	}
	return 0
}

func probeOllamaContext(base, model string) int {
	if strings.TrimSpace(model) == "" {
		return 0
	}
	payload, err := json.Marshal(map[string]string{"name": model})
	if err != nil {
		return 0
	}
	req, err := http.NewRequest(http.MethodPost, base+"/api/show", bytes.NewReader(payload))
	if err != nil {
		return 0
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := contextProbeHTTP.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return 0
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0
	}
	var show struct {
		Parameters string         `json:"parameters"`
		ModelInfo  map[string]any `json:"model_info"`
	}
	if json.Unmarshal(body, &show) != nil {
		return 0
	}
	for _, line := range strings.Split(show.Parameters, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) >= 2 && strings.EqualFold(fields[0], "num_ctx") {
			if n, err := strconv.Atoi(fields[1]); err == nil && n > 0 {
				return n
			}
		}
	}
	for k, v := range show.ModelInfo {
		if strings.HasSuffix(strings.ToLower(k), ".context_length") {
			if n := int(getInt64(v)); n > 0 {
				return n
			}
		}
	}
	return 0
}

func probeLMStudioContext(base, model string) int {
	var res struct {
		Data []struct {
			ID                  string `json:"id"`
			State               string `json:"state"`
			LoadedContextLength int    `json:"loaded_context_length"`
			MaxContextLength    int    `json:"max_context_length"`
		} `json:"data"`
	}
	if !probeGETJSON(base+"/api/v0/models", &res) || len(res.Data) == 0 {
		return 0
	}
	pick := func(idx int) int {
		m := res.Data[idx]
		if m.LoadedContextLength > 0 {
			return m.LoadedContextLength
		}
		return m.MaxContextLength
	}
	if model != "" {
		for i, m := range res.Data {
			if strings.EqualFold(m.ID, model) {
				if n := pick(i); n > 0 {
					return n
				}
			}
		}
	}
	for i, m := range res.Data {
		if strings.EqualFold(m.State, "loaded") {
			if n := pick(i); n > 0 {
				return n
			}
		}
	}
	return pick(0)
}
