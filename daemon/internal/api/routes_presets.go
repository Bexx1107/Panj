package api

import (
	"net/http"
	"strings"

	"panj-daemon/internal/config"
)

// handleListModelPresets returns the built-in Micka family profiles together
// with the ID of the profile that currently matches the saved settings.
//
//	GET /api/panj/model-presets
func (s *Server) handleListModelPresets(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"presets": config.ListModelPresets(),
		"active":  config.ActivePresetID(s.Settings),
	})
}

type applyModelPresetRequest struct {
	ID     string `json:"id"`
	Preset string `json:"preset"`
}

// handleApplyModelPreset applies a one-click Micka family profile (context
// window, temperature/top_p, vision toggle and reasoning block handling) to the
// saved settings and persists it so the profile survives a restart.
//
//	POST /api/panj/model-presets/apply  {"id": "cvetka-r1-27b"}
func (s *Server) handleApplyModelPreset(w http.ResponseWriter, r *http.Request) {
	var body applyModelPresetRequest
	if !decodeJSONBody(w, r, &body) {
		return
	}
	query := strings.TrimSpace(body.ID)
	if query == "" {
		query = strings.TrimSpace(body.Preset)
	}
	if query == "" {
		writeErrorCode(w, http.StatusBadRequest, ErrCodeBadRequest, "missing model preset id")
		return
	}
	if _, ok := config.FindModelPreset(query); !ok {
		writeErrorCode(w, http.StatusNotFound, ErrCodeNotFound, "unknown model preset: "+query)
		return
	}
	if s.Settings == nil {
		writeErrorCode(w, http.StatusInternalServerError, ErrCodeInternal, "settings are not initialized")
		return
	}

	// Apply to a copy first so a persistence failure leaves live settings intact.
	next := *s.Settings
	preset, err := config.ApplyModelPreset(&next, query)
	if err != nil {
		writeWrappedError(w, http.StatusBadRequest, ErrCodeBadRequest, "failed applying model preset", err)
		return
	}
	if err := config.SaveConfig(&next); err != nil {
		writeWrappedError(w, http.StatusInternalServerError, ErrCodeInternal, "failed saving model preset", err)
		return
	}
	*s.Settings = next
	if s.Harness != nil {
		s.Harness.UpdateSettings(s.Settings)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ok",
		"preset":   preset,
		"active":   config.ActivePresetID(s.Settings),
		"settings": config.SerializeSettingsDict(s.Settings),
	})
}
