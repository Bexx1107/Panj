package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"panj-daemon/internal/config"
	"panj-daemon/internal/onboarding"
)

// onboardingProbeRequest holds the optional query overrides for the first-run
// probe. Empty fields fall back to the saved settings and then to the defaults.
type onboardingProbeRequest struct {
	LlamaCppURL string
	OllamaURL   string
	LMStudioURL string
	Prefer      string
}

// handleOnboardingProbe checks llama.cpp, Ollama and LM Studio and returns a
// first-run plan that always ends in a concrete next step.
//
//	GET /api/panj/onboarding?llama_url=&ollama_url=&lmstudio_url=&prefer=
//
// Like /api/panj/llama-health, every diagnosable outcome (including nothing
// running at all) is HTTP 200 so the wizard can always render fix hints.
func (s *Server) handleOnboardingProbe(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	req := onboardingProbeRequest{
		LlamaCppURL: q.Get("llama_url"),
		OllamaURL:   q.Get("ollama_url"),
		LMStudioURL: q.Get("lmstudio_url"),
		Prefer:      q.Get("prefer"),
	}
	ctx, cancel := context.WithTimeout(r.Context(), onboardingTimeout)
	defer cancel()
	report := onboarding.Probe(ctx, s.onboardingOptions(req))
	writeJSON(w, http.StatusOK, report)
}

// onboardingTimeout bounds a probe issued by the HTTP handler so a hung local
// server can never keep the wizard spinner running indefinitely.
const onboardingTimeout = 12 * time.Second

// onboardingOptions merges request overrides with the saved settings.
func (s *Server) onboardingOptions(req onboardingProbeRequest) onboarding.Options {
	opts := onboarding.Options{
		LlamaCppURL: strings.TrimSpace(req.LlamaCppURL),
		OllamaURL:   strings.TrimSpace(req.OllamaURL),
		LMStudioURL: strings.TrimSpace(req.LMStudioURL),
		Prefer:      strings.TrimSpace(req.Prefer),
	}
	if s.Settings != nil {
		if opts.LlamaCppURL == "" {
			opts.LlamaCppURL = strings.TrimSpace(s.Settings.LlamaCppBaseURL)
		}
		if opts.OllamaURL == "" {
			opts.OllamaURL = strings.TrimSpace(s.Settings.OllamaBaseURL)
		}
		if opts.LMStudioURL == "" {
			opts.LMStudioURL = strings.TrimSpace(s.Settings.LMStudioBaseURL)
		}
		if opts.Prefer == "" {
			opts.Prefer = strings.TrimSpace(s.Settings.Provider)
		}
		opts.PreferModel = strings.TrimSpace(s.Settings.Model)
	}
	return opts
}

type applyOnboardingRequest struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	BaseURL  string `json:"base_url"`
}

// handleApplyOnboarding applies the backend the user picked in the wizard,
// persists it so the choice survives a restart and refreshes the live harness.
//
//	POST /api/panj/onboarding/apply  {"provider": "ollama", "model": "llama3.2:latest"}
func (s *Server) handleApplyOnboarding(w http.ResponseWriter, r *http.Request) {
	var body applyOnboardingRequest
	if !decodeJSONBody(w, r, &body) {
		return
	}
	if strings.TrimSpace(body.Provider) == "" {
		writeErrorCode(w, http.StatusBadRequest, ErrCodeBadRequest, "missing provider")
		return
	}
	if strings.TrimSpace(body.Model) == "" {
		writeErrorCode(w, http.StatusBadRequest, ErrCodeBadRequest, "missing model")
		return
	}
	if s.Settings == nil {
		writeErrorCode(w, http.StatusInternalServerError, ErrCodeInternal, "settings are not initialized")
		return
	}

	// Apply to a copy first so a rejected choice or a persistence failure leaves
	// the live settings untouched.
	next := *s.Settings
	presetID, err := onboarding.ApplySelection(&next, body.Provider, body.Model, body.BaseURL)
	if err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "invalid onboarding selection", err)
		return
	}
	if err := config.SaveConfig(&next); err != nil {
		writeWrappedError(w, http.StatusInternalServerError, ErrCodeInternal, "failed saving onboarding selection", err)
		return
	}
	*s.Settings = next
	if s.Harness != nil {
		s.Harness.UpdateSettings(s.Settings)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ok",
		"provider": s.Settings.Provider,
		"model":    s.Settings.Model,
		"preset":   presetID,
		"active":   config.ActivePresetID(s.Settings),
		"settings": config.SerializeSettingsDict(s.Settings),
	})
}

// onboardingProbeTimeout bounds a probe issued by the HTTP handler so a hung
// local server can never keep the wizard spinner running indefinitely.
const onboardingProbeTimeout = 10 * time.Second
