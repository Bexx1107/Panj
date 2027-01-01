package config

import (
	"math"
	"strings"
	"testing"
)

func TestListModelPresetsContainsCvetka(t *testing.T) {
	presets := ListModelPresets()
	if len(presets) == 0 {
		t.Fatal("expected at least one Micka family preset")
	}
	found := false
	for _, p := range presets {
		if p.ID == "cvetka-r1-27b" {
			found = true
			if p.Family != MickaFamily {
				t.Errorf("family = %q; want %q", p.Family, MickaFamily)
			}
			if p.Provider != "llamacpp" {
				t.Errorf("provider = %q; want llamacpp", p.Provider)
			}
			if p.ContextWindow != 24576 {
				t.Errorf("context_window = %d; want 24576", p.ContextWindow)
			}
			if math.Abs(p.Temperature-0.6) > 1e-9 {
				t.Errorf("temperature = %v; want 0.6", p.Temperature)
			}
			if math.Abs(p.TopP-0.95) > 1e-9 {
				t.Errorf("top_p = %v; want 0.95", p.TopP)
			}
			if !p.Vision {
				t.Error("expected vision enabled for Cvetka")
			}
			if p.Reasoning.Mode != ReasoningModeThinkTags {
				t.Errorf("reasoning mode = %q; want %q", p.Reasoning.Mode, ReasoningModeThinkTags)
			}
			if p.Reasoning.OpenTag != " thinking" || p.Reasoning.CloseTag != "</think>" {
				t.Errorf("unexpected reasoning tags: %q / %q", p.Reasoning.OpenTag, p.Reasoning.CloseTag)
			}
			if !p.Reasoning.ExtractTags {
				t.Error("expected reasoning tags to be extracted")
			}
		}
	}
	if !found {
		t.Fatal("expected preset cvetka-r1-27b")
	}
}

func TestListModelPresetsReturnsCopy(t *testing.T) {
	a := ListModelPresets()
	a[0].Name = "mutated"
	b := ListModelPresets()
	if b[0].Name == "mutated" {
		t.Error("ListModelPresets must not expose the internal slice")
	}
}

func TestFindModelPreset(t *testing.T) {
	cases := []string{
		"cvetka-r1-27b",
		"CVETKA-R1-27B",
		"  Cvetka-R1-27B  ",
		"Cvetka-R1-27B-Q4_K_M.gguf",
		"/models/Cvetka-R1-27B-Q4_K_M.gguf",
		`C:\models\Cvetka-R1-27B-Q4_K_M.gguf`,
		"cvetka",
	}
	for _, q := range cases {
		p, ok := FindModelPreset(q)
		if !ok {
			t.Errorf("FindModelPreset(%q) = not found; want cvetka preset", q)
			continue
		}
		if p.ID != "cvetka-r1-27b" {
			t.Errorf("FindModelPreset(%q) = %q; want cvetka-r1-27b", q, p.ID)
		}
	}
	for _, q := range []string{"", "   ", "llama-3-8b.gguf", "gpt-4o"} {
		if _, ok := FindModelPreset(q); ok {
			t.Errorf("FindModelPreset(%q) unexpectedly matched a preset", q)
		}
	}
}

func TestApplyModelPresetSetsSettings(t *testing.T) {
	s := NewDefaultSettings()
	s.Provider = "ollama"
	s.Model = "some-other-model"
	s.Temperature = 0.1
	s.TopP = 0.5
	s.VisionEnabled = false
	s.ReasoningEffort = "low"

	preset, err := ApplyModelPreset(s, "Cvetka-R1-27B")
	if err != nil {
		t.Fatalf("ApplyModelPreset failed: %v", err)
	}
	if preset.ID != "cvetka-r1-27b" {
		t.Errorf("preset id = %q; want cvetka-r1-27b", preset.ID)
	}
	if s.Provider != "llamacpp" {
		t.Errorf("provider = %q; want llamacpp", s.Provider)
	}
	if s.Model != "Cvetka-R1-27B-Q4_K_M.gguf" {
		t.Errorf("model = %q; want Cvetka-R1-27B-Q4_K_M.gguf", s.Model)
	}
	if s.ContextWindowOverride != 24576 {
		t.Errorf("context_window_override = %d; want 24576", s.ContextWindowOverride)
	}
	if math.Abs(s.Temperature-0.6) > 1e-9 || math.Abs(s.TopP-0.95) > 1e-9 {
		t.Errorf("sampling = (%v, %v); want (0.6, 0.95)", s.Temperature, s.TopP)
	}
	if !s.VisionEnabled {
		t.Error("expected vision_enabled true")
	}
	if s.ReasoningEffort != "high" {
		t.Errorf("reasoning_effort = %q; want high", s.ReasoningEffort)
	}
	if s.ReasoningOpenTag != " thinking" || s.ReasoningCloseTag != "</think>" {
		t.Errorf("reasoning tags = (%q, %q)", s.ReasoningOpenTag, s.ReasoningCloseTag)
	}
	if got := ActivePresetID(s); got != "cvetka-r1-27b" {
		t.Errorf("ActivePresetID = %q; want cvetka-r1-27b", got)
	}
}

func TestApplyModelPresetErrors(t *testing.T) {
	s := NewDefaultSettings()
	if _, err := ApplyModelPreset(s, "does-not-exist"); err == nil {
		t.Error("expected error for unknown preset")
	} else if !strings.Contains(err.Error(), "unknown model preset") {
		t.Errorf("unexpected error: %v", err)
	}
	if _, err := ApplyModelPreset(nil, "cvetka-r1-27b"); err == nil {
		t.Error("expected error for nil settings")
	}
}

func TestActivePresetIDDetectsManualTuning(t *testing.T) {
	s := NewDefaultSettings()
	if _, err := ApplyModelPreset(s, "cvetka-r1-27b"); err != nil {
		t.Fatalf("ApplyModelPreset failed: %v", err)
	}

	tuned := *s
	tuned.Temperature = 0.2
	if got := ActivePresetID(&tuned); got != "" {
		t.Errorf("ActivePresetID after temperature tweak = %q; want empty", got)
	}

	noVision := *s
	noVision.VisionEnabled = false
	if got := ActivePresetID(&noVision); got != "" {
		t.Errorf("ActivePresetID after vision toggle = %q; want empty", got)
	}

	otherProvider := *s
	otherProvider.Provider = "ollama"
	if got := ActivePresetID(&otherProvider); got != "" {
		t.Errorf("ActivePresetID with different provider = %q; want empty", got)
	}

	if got := ActivePresetID(nil); got != "" {
		t.Errorf("ActivePresetID(nil) = %q; want empty", got)
	}
}

func TestPresetSettingsUpdateAndSerialize(t *testing.T) {
	s := NewDefaultSettings()
	body := map[string]any{
		"temperature":             0.75,
		"top_p":                   0.9,
		"vision_enabled":          false,
		"reasoning_open_tag":      " <reasoning> ",
		"reasoning_close_tag":     " </reasoning> ",
		"context_window_override": 16384,
	}
	if err := ApplySettingsUpdate(s, body); err != nil {
		t.Fatalf("ApplySettingsUpdate failed: %v", err)
	}
	if math.Abs(s.Temperature-0.75) > 1e-9 || math.Abs(s.TopP-0.9) > 1e-9 {
		t.Errorf("sampling = (%v, %v); want (0.75, 0.9)", s.Temperature, s.TopP)
	}
	if s.VisionEnabled {
		t.Error("expected vision_enabled false after update")
	}
	if s.ReasoningOpenTag != "<reasoning>" || s.ReasoningCloseTag != "</reasoning>" {
		t.Errorf("reasoning tags not trimmed: %q / %q", s.ReasoningOpenTag, s.ReasoningCloseTag)
	}

	dict := SerializeSettingsDict(s)
	if dict["vision_enabled"] != false {
		t.Errorf("serialized vision_enabled = %v; want false", dict["vision_enabled"])
	}
	if dict["temperature"] != 0.75 || dict["top_p"] != 0.9 {
		t.Errorf("serialized sampling = (%v, %v)", dict["temperature"], dict["top_p"])
	}
	if dict["reasoning_open_tag"] != "<reasoning>" || dict["reasoning_close_tag"] != "</reasoning>" {
		t.Errorf("serialized reasoning tags = (%v, %v)", dict["reasoning_open_tag"], dict["reasoning_close_tag"])
	}

	// Out-of-range values are clamped instead of rejected.
	if err := ApplySettingsUpdate(s, map[string]any{"temperature": 9.0, "top_p": 5.0}); err != nil {
		t.Fatalf("ApplySettingsUpdate clamp failed: %v", err)
	}
	if s.Temperature != 2.0 {
		t.Errorf("temperature clamp = %v; want 2.0", s.Temperature)
	}
	if s.TopP != 1.0 {
		t.Errorf("top_p clamp = %v; want 1.0", s.TopP)
	}
}
