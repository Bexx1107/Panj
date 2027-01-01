package api

import (
	"net/http"
	"strconv"
	"strings"

	"panj-daemon/internal/health"
)

// llamaHealthRequest carries the optional knobs the Settings screen sends when
// it asks for a llama.cpp / Cvetka diagnosis.
type llamaHealthRequest struct {
	BaseURL         string
	Model           string
	MMProjPath      string
	Vision          *bool
	OverrideContext int
	OverrideSet     bool
}

// handleLlamaHealth diagnoses the local llama.cpp server and returns plain
// Slovenian findings with fix instructions.
//
// The endpoint accepts both GET (query parameters) and POST (JSON body):
//
//	base_url                 optional; falls back to llamacpp_base_url, then http://127.0.0.1:8080
//	model                    optional; falls back to the configured model when the provider is llamacpp
//	mmproj                   optional; projector file quoted in fix commands
//	vision                   optional bool; defaults to true (Cvetka reads images by default)
//	context_window_override  optional int; manual context override from settings
//
// Every diagnosable outcome (including an unreachable or invalid server) is
// returned as HTTP 200 with a report payload, so the Settings screen can always
// render the fix instructions. Only a malformed JSON body is a 400.
func (s *Server) handleLlamaHealth(w http.ResponseWriter, r *http.Request) {
	req := llamaHealthRequest{}

	if r.Method == http.MethodPost {
		var body struct {
			BaseURL               string `json:"base_url"`
			Model                 string `json:"model"`
			MMProj                string `json:"mmproj"`
			Vision                *bool  `json:"vision"`
			ContextWindowOverride *int   `json:"context_window_override"`
		}
		if !decodeJSONBody(w, r, &body) {
			return
		}
		req.BaseURL = body.BaseURL
		req.Model = body.Model
		req.MMProjPath = body.MMProj
		req.Vision = body.Vision
		if body.ContextWindowOverride != nil {
			req.OverrideContext = *body.ContextWindowOverride
			req.OverrideSet = true
		}
	} else {
		q := r.URL.Query()
		req.BaseURL = q.Get("base_url")
		req.Model = q.Get("model")
		req.MMProjPath = q.Get("mmproj")
		if raw := strings.TrimSpace(q.Get("vision")); raw != "" {
			vision := !strings.EqualFold(raw, "false") && raw != "0"
			req.Vision = &vision
		}
		if raw := strings.TrimSpace(q.Get("context_window_override")); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil {
				req.OverrideContext = n
				req.OverrideSet = true
			}
		}
	}

	report := health.CheckLlamaCpp(r.Context(), s.llamaHealthOptions(req))
	writeJSON(w, http.StatusOK, report)
}

// llamaHealthOptions merges request overrides with the saved settings.
func (s *Server) llamaHealthOptions(req llamaHealthRequest) health.LlamaCppOptions {
	opts := health.LlamaCppOptions{
		BaseURL:         strings.TrimSpace(req.BaseURL),
		Model:           strings.TrimSpace(req.Model),
		MMProjPath:      strings.TrimSpace(req.MMProjPath),
		VisionEnabled:   true,
		OverrideContext: req.OverrideContext,
	}
	if s.Settings != nil {
		if opts.BaseURL == "" {
			opts.BaseURL = strings.TrimSpace(s.Settings.LlamaCppBaseURL)
		}
		if opts.Model == "" && strings.EqualFold(strings.TrimSpace(s.Settings.Provider), "llamacpp") {
			opts.Model = strings.TrimSpace(s.Settings.Model)
		}
		if !req.OverrideSet {
			opts.OverrideContext = s.Settings.ContextWindowOverride
		}
		// The "Slikovni vhod" toggle (set by presets) is the saved default.
		opts.VisionEnabled = s.Settings.VisionEnabled
	}
	if req.Vision != nil {
		opts.VisionEnabled = *req.Vision
	}
	return opts
}
