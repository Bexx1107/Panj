package config

import (
	"fmt"
	"math"
	"strings"
)

// ReasoningModeThinkTags marks models that wrap their reasoning in explicit
//  thinking...</think> tags, which the LLM layer routes into the thinking channel.
const ReasoningModeThinkTags = "think_tags"

// MickaFamily is the display name of the CJVT UL model family.
const MickaFamily = "Micka"

// ReasoningBlock describes how a preset's model emits its chain of thought so the
// daemon can separate reasoning blocks from the user-facing answer.
type ReasoningBlock struct {
	Mode        string `json:"mode"`
	OpenTag     string `json:"open_tag"`
	CloseTag    string `json:"close_tag"`
	Effort      string `json:"effort"`
	ExtractTags bool   `json:"extract_tags"`
}

// ModelPreset is a one-click profile for a model from the Micka family.
// Applying it fills in the context window, sampling parameters, the vision
// toggle and the reasoning block handling for that model.
type ModelPreset struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Family        string         `json:"family"`
	Description   string         `json:"description"`
	Provider      string         `json:"provider"`
	Model         string         `json:"model"`
	MMProj        string         `json:"mmproj,omitempty"`
	ContextWindow int            `json:"context_window"`
	Temperature   float64        `json:"temperature"`
	TopP          float64        `json:"top_p"`
	Vision        bool           `json:"vision"`
	Reasoning     ReasoningBlock `json:"reasoning"`
}

// modelPresets holds the built-in profiles in display order. Only models that
// have actually been released are listed (Cvetka is the first of the Micka family).
var modelPresets = []ModelPreset{
	{
		ID:            "cvetka-r1-27b",
		Name:          "Cvetka-R1-27B",
		Family:        MickaFamily,
		Description:   "Slovenski razmišljujoči model Cvetka R1 27B (CJVT, Univerza v Ljubljani) prek llama.cpp: 24k kontekst, priporočena temperatura in top_p, slikovni vhod ter miselni bloki med oznakama.",
		Provider:      "llamacpp",
		Model:         "Cvetka-R1-27B-Q4_K_M.gguf",
		MMProj:        "mmproj-Cvetka-R1-27B-f16.gguf",
		ContextWindow: 24576,
		Temperature:   0.6,
		TopP:          0.95,
		Vision:        true,
		Reasoning: ReasoningBlock{
			Mode:        ReasoningModeThinkTags,
			OpenTag:     " thinking",
			CloseTag:    "</think>",
			Effort:      "high",
			ExtractTags: true,
		},
	},
}

// ListModelPresets returns a copy of the built-in Micka family profiles.
func ListModelPresets() []ModelPreset {
	out := make([]ModelPreset, len(modelPresets))
	copy(out, modelPresets)
	return out
}

// normalizePresetQuery reduces a preset reference (ID, display name or model
// file path) to its lower-cased base name.
func normalizePresetQuery(query string) string {
	q := strings.ToLower(strings.TrimSpace(query))
	q = strings.ReplaceAll(q, `\`, "/")
	if i := strings.LastIndexByte(q, '/'); i >= 0 {
		q = q[i+1:]
	}
	return q
}

// FindModelPreset resolves a preset by ID, display name or served model file
// name. Partial references such as "cvetka" resolve to the first matching model.
func FindModelPreset(query string) (ModelPreset, bool) {
	q := normalizePresetQuery(query)
	if q == "" {
		return ModelPreset{}, false
	}
	for _, p := range modelPresets {
		id := strings.ToLower(p.ID)
		name := strings.ToLower(p.Name)
		model := strings.ToLower(p.Model)
		switch {
		case q == id, q == name, q == model:
			return p, true
		case strings.HasPrefix(model, q):
			return p, true
		case strings.HasPrefix(id, q):
			return p, true
		case strings.HasPrefix(q, model):
			return p, true
		}
	}
	return ModelPreset{}, false
}

// PresetForModel returns the preset that matches a served model name, if any.
func PresetForModel(model string) (ModelPreset, bool) {
	return FindModelPreset(model)
}

// ActivePresetID reports which preset (if any) is currently applied to settings.
// It returns an empty string when the settings were tuned by hand or point at a
// different model, so the UI can show the profile as inactive.
func ActivePresetID(s *Settings) string {
	if s == nil {
		return ""
	}
	p, ok := FindModelPreset(s.Model)
	if !ok {
		return ""
	}
	if p.Provider != "" && !strings.EqualFold(strings.TrimSpace(s.Provider), p.Provider) {
		return ""
	}
	if s.ContextWindowOverride != p.ContextWindow {
		return ""
	}
	if math.Abs(s.Temperature-p.Temperature) > 1e-6 || math.Abs(s.TopP-p.TopP) > 1e-6 {
		return ""
	}
	if s.VisionEnabled != p.Vision {
		return ""
	}
	if !strings.EqualFold(strings.TrimSpace(s.ReasoningEffort), p.Reasoning.Effort) {
		return ""
	}
	if s.ReasoningOpenTag != p.Reasoning.OpenTag || s.ReasoningCloseTag != p.Reasoning.CloseTag {
		return ""
	}
	return p.ID
}

// ApplyModelPreset writes a preset profile into settings. It does not persist
// anything; callers save the configuration and refresh the harness afterwards.
func ApplyModelPreset(s *Settings, query string) (ModelPreset, error) {
	if s == nil {
		return ModelPreset{}, fmt.Errorf("apply model preset: settings are nil")
	}
	preset, ok := FindModelPreset(query)
	if !ok {
		return ModelPreset{}, fmt.Errorf("unknown model preset %q", strings.TrimSpace(query))
	}
	if preset.Provider != "" {
		s.Provider = preset.Provider
	}
	if preset.Model != "" {
		s.Model = preset.Model
	}
	if preset.ContextWindow > 0 {
		s.ContextWindowOverride = preset.ContextWindow
	}
	s.Temperature = preset.Temperature
	s.TopP = preset.TopP
	s.VisionEnabled = preset.Vision
	if preset.Reasoning.Effort != "" {
		s.ReasoningEffort = preset.Reasoning.Effort
	}
	s.ReasoningOpenTag = preset.Reasoning.OpenTag
	s.ReasoningCloseTag = preset.Reasoning.CloseTag
	return preset, nil
}
