package config

import (
	"flag"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Default paths and values
var (
	DefaultConfigDir   string
	DefaultConfigPath  string
	DefaultKeysPath    string
	DefaultMCPPath     string
	DefaultIgnoreRules = []string{
		".git", "__pycache__", "node_modules", ".venv", "venv",
		".mypy_cache", ".pytest_cache", ".ruff_cache", "dist", "build",
		"*.pyc", "*.pyo", ".DS_Store", "Thumbs.db",
	}
)

func init() {
	if envDir := strings.TrimSpace(os.Getenv("PANJ_CONFIG_DIR")); envDir != "" {
		DefaultConfigDir = envDir
	} else if isRunningUnderGoTest() {
		if tmpDir, err := os.MkdirTemp("", "panj_test_cfg_*"); err == nil {
			DefaultConfigDir = tmpDir
		} else {
			DefaultConfigDir = filepath.Join(os.TempDir(), "panj_test_cfg")
		}
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		DefaultConfigDir = filepath.Join(home, ".panj")
	}
	DefaultConfigPath = filepath.Join(DefaultConfigDir, "config.yaml")
	DefaultKeysPath = filepath.Join(DefaultConfigDir, "keys.yaml")
	DefaultMCPPath = filepath.Join(DefaultConfigDir, "mcp.json")
}

func isRunningUnderGoTest() bool {
	if flag.Lookup("test.v") != nil || flag.Lookup("test.run") != nil {
		return true
	}
	if len(os.Args) > 0 {
		arg0 := strings.ToLower(filepath.Base(os.Args[0]))
		if strings.HasSuffix(arg0, ".test") || strings.HasSuffix(arg0, ".test.exe") || strings.Contains(arg0, "_test") {
			return true
		}
	}
	return false
}

// Settings holds all runtime configuration for Panj.
type Settings struct {
	// Model / Provider
	Provider string `yaml:"provider" json:"provider"`
	Model    string `yaml:"model" json:"model"`

	// API Keys (saved in keys.yaml, not config.yaml)
	APIKeys    map[string]string   `yaml:"api_keys,omitempty" json:"api_keys"`
	APIKeyPool map[string][]string `yaml:"api_key_pool,omitempty" json:"api_key_pool,omitempty"`

	// Base URLs for LLM backends
	OllamaBaseURL    string `yaml:"ollama_base_url" json:"ollama_base_url"`
	OllamaAPIBaseURL string `yaml:"ollama_api_base_url" json:"ollama_api_base_url"`
	LlamaCppBaseURL  string `yaml:"llamacpp_base_url" json:"llamacpp_base_url"`
	LMStudioBaseURL  string `yaml:"lmstudio_base_url" json:"lmstudio_base_url"`
	OpenAIBaseURL    string `yaml:"openai_base_url" json:"openai_base_url"`
	KimiBaseURL      string `yaml:"kimi_base_url" json:"kimi_base_url"`
	QwenBaseURL      string `yaml:"qwen_base_url" json:"qwen_base_url"`

	// Workspace
	Workspace string `yaml:"workspace,omitempty" json:"workspace"`

	// Fallback Chain & Starred Models
	FallbackChain []string `yaml:"fallback_chain" json:"fallback_chain"`
	StarredModels []string `yaml:"starred_models,omitempty" json:"starred_models"`

	// Mobile Companion & Security
	MobilePin          string `yaml:"mobile_pin" json:"mobile_pin"`
	EnablePinAuth      bool   `yaml:"enable_pin_auth" json:"enable_pin_auth"`
	AllowNetworkAccess bool   `yaml:"allow_network_access" json:"allow_network_access"`
	NetworkPort        int    `yaml:"network_port" json:"network_port"`
	MobileEnabled      bool   `yaml:"mobile_enabled" json:"mobile_enabled"`
	MobilePort         int    `yaml:"mobile_port" json:"mobile_port"`

	// Behavior & Execution
	MaxIterations          int     `yaml:"max_iterations" json:"max_iterations"`
	SubagentMaxTurns       int     `yaml:"subagent_max_turns" json:"subagent_max_turns"`
	SubagentModel          string  `yaml:"subagent_model" json:"subagent_model"`
	AskBeforeSubagentSpawn bool    `yaml:"ask_before_subagent_spawn" json:"ask_before_subagent_spawn"`
	ConfirmCommands        bool    `yaml:"confirm_commands" json:"confirm_commands"`
	StrictWorkspaceSandbox bool    `yaml:"strict_workspace_sandbox" json:"strict_workspace_sandbox"`
	CommandTimeout         int     `yaml:"command_timeout" json:"command_timeout"`
	LLMTimeout             float64 `yaml:"llm_timeout" json:"llm_timeout"`
	EnableStuckDetection   bool    `yaml:"enable_stuck_detection" json:"enable_stuck_detection"`

	// Display & Theme
	Verbosity   string `yaml:"verbosity" json:"verbosity"`
	ShowDiffs   bool   `yaml:"show_diffs" json:"show_diffs"`
	ShowCost    bool   `yaml:"show_cost" json:"show_cost"`
	ShowStats   bool   `yaml:"show_stats" json:"show_stats"`
	AccentColor string `yaml:"accent_color" json:"accent_color"`

	// Budget & Free Mode
	MaxCostPerSession   float64 `yaml:"max_cost_per_session" json:"max_cost_per_session"`
	MaxTokensPerMessage int     `yaml:"max_tokens_per_message" json:"max_tokens_per_message"`
	FreeModeEnabled     bool    `yaml:"free_mode_enabled" json:"free_mode_enabled"`

	// Planning Mode & Context
	PlanningMode          string `yaml:"planning_mode" json:"planning_mode"`
	ReasoningEffort       string `yaml:"reasoning_effort" json:"reasoning_effort"`
	EnableCompaction      bool   `yaml:"enable_compaction" json:"enable_compaction"`
	ContextWindowOverride int    `yaml:"context_window_override" json:"context_window_override"`

	// Generation, Vision & Reasoning (applied by Micka model presets).
	// A zero Temperature or TopP means "leave it to the provider default".
	Temperature       float64 `yaml:"temperature,omitempty" json:"temperature"`
	TopP              float64 `yaml:"top_p,omitempty" json:"top_p"`
	VisionEnabled     bool    `yaml:"vision_enabled" json:"vision_enabled"`
	ReasoningOpenTag  string  `yaml:"reasoning_open_tag,omitempty" json:"reasoning_open_tag,omitempty"`
	ReasoningCloseTag string  `yaml:"reasoning_close_tag,omitempty" json:"reasoning_close_tag,omitempty"`

	// RAG / Embeddings
	EnableRAG bool `yaml:"enable_rag" json:"enable_rag"`

	// Localization
	Language string `yaml:"language" json:"language"`

	// Virtual / Studio Sandbox Mode
	VirtualMode bool `yaml:"virtual_mode" json:"virtual_mode"`

	// Display, Theme & Notifications
	EnableCompletionSound bool `yaml:"enable_completion_sound" json:"enable_completion_sound"`

	// Frontier & Worktree v2.1.0
	ShadowWorktreeMode bool `yaml:"shadow_worktree_mode" json:"shadow_worktree_mode"`
	SmartModelRouting  bool `yaml:"smart_model_routing" json:"smart_model_routing"`

	// Auto-Updater
	AutoUpdateEnabled bool   `yaml:"auto_update_enabled" json:"auto_update_enabled"`
	UpdateServerURL   string `yaml:"update_server_url" json:"update_server_url"`

	// Ignore Patterns
	IgnorePatterns []string `yaml:"ignore_patterns" json:"ignore_patterns"`
}

// NewDefaultSettings returns a Settings instance populated with all defaults.
func NewDefaultSettings() *Settings {
	ignorePatterns := make([]string, len(DefaultIgnoreRules))
	copy(ignorePatterns, DefaultIgnoreRules)

	return &Settings{
		Provider:               "llamacpp",
		Model:                  "Cvetka-R1-27B-Q4_K_M.gguf",
		APIKeys:                make(map[string]string),
		APIKeyPool:             make(map[string][]string),
		OllamaBaseURL:          "http://127.0.0.1:11434",
		OllamaAPIBaseURL:       "https://ollama.com",
		LlamaCppBaseURL:        "http://127.0.0.1:8080",
		LMStudioBaseURL:        "http://127.0.0.1:1234",
		OpenAIBaseURL:          "https://api.openai.com/v1",
		KimiBaseURL:            "https://api.moonshot.ai/v1",
		QwenBaseURL:            "https://dashscope-intl.aliyuncs.com/compatible-mode/v1",
		Workspace:              ".",
		FallbackChain:          []string{},
		StarredModels:          []string{},
		MobilePin:              "",
		EnablePinAuth:          false,
		AllowNetworkAccess:     true,
		NetworkPort:            9758,
		MobileEnabled:          false,
		MobilePort:             9758,
		MaxIterations:          40,
		SubagentMaxTurns:       60,
		SubagentModel:          "inherit",
		AskBeforeSubagentSpawn: false,
		ConfirmCommands:        true,
		StrictWorkspaceSandbox: true,
		CommandTimeout:         120,
		LLMTimeout:             300.0,
		EnableStuckDetection:   true,
		Verbosity:              "normal",
		ShowDiffs:              true,
		ShowCost:               true,
		ShowStats:              true,
		EnableCompletionSound:  false,
		AccentColor:            "#d99b1e",
		MaxCostPerSession:      0.0,
		MaxTokensPerMessage:    0,
		FreeModeEnabled:        false,
		PlanningMode:           "auto",
		ReasoningEffort:        "high",
		EnableCompaction:       true,
		ContextWindowOverride:  0,
		Temperature:            0,
		TopP:                   0,
		VisionEnabled:          true,
		EnableRAG:              false,
		Language:               "sl",
		VirtualMode:            false,
		ShadowWorktreeMode:     false,
		SmartModelRouting:      false,
		AutoUpdateEnabled:      false,
		UpdateServerURL:        "https://panj.si/releases/version.json",
		IgnorePatterns:         ignorePatterns,
	}
}

// envKeyMap maps environment variable names to internal provider identifiers.
var envKeyMap = map[string]string{
	"OPENAI_API_KEY":     "openai",
	"ANTHROPIC_API_KEY":  "anthropic",
	"GOOGLE_API_KEY":     "google",
	"GEMINI_API_KEY":     "google",
	"GROQ_API_KEY":       "groq",
	"MISTRAL_API_KEY":    "mistral",
	"XAI_API_KEY":        "xai",
	"OPENROUTER_API_KEY": "openrouter",
	"CEREBRAS_API_KEY":   "cerebras",
	"MOONSHOT_API_KEY":   "kimi",
	"KIMI_API_KEY":       "kimi",
	"DASHSCOPE_API_KEY":  "qwen",
	"QWEN_API_KEY":       "qwen",
	"OLLAMA_API_KEY":     "ollama-api",
}

// loadEnvKeys merges API keys from environment variables into settings.
func loadEnvKeys(s *Settings) {
	if s.APIKeys == nil {
		s.APIKeys = make(map[string]string)
	}
	for envVar, providerName := range envKeyMap {
		val := os.Getenv(envVar)
		if val != "" {
			if curr, exists := s.APIKeys[providerName]; !exists || curr == "" {
				s.APIKeys[providerName] = val
			}
		}
	}

	// Backward compatibility: if ollama key was saved previously under 'ollama'
	if s.APIKeys["ollama-api"] == "" {
		legacyKey := s.APIKeys["ollama"]
		if legacyKey != "" && legacyKey != "ollama" {
			s.APIKeys["ollama-api"] = legacyKey
		}
	}
}

// loadSavedKeys reads ~/.panj/keys.yaml and returns active keys and key pools.
func loadSavedKeys(keysPath string) (map[string]string, map[string][]string) {
	keys := make(map[string]string)
	pool := make(map[string][]string)
	if keysPath == "" {
		keysPath = DefaultKeysPath
	}
	data, err := os.ReadFile(keysPath)
	if err != nil {
		return keys, pool
	}
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil || raw == nil {
		return keys, pool
	}

	if poolRaw, ok := raw["key_pool"].(map[string]any); ok {
		for k, v := range poolRaw {
			if list, ok := v.([]any); ok {
				var strList []string
				for _, item := range list {
					if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
						strList = append(strList, strings.TrimSpace(s))
					}
				}
				if len(strList) > 0 {
					pool[k] = strList
				}
			}
		}
	}

	for k, v := range raw {
		if k == "key_pool" {
			continue
		}
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			keys[k] = strings.TrimSpace(s)
		}
	}
	return keys, pool
}

// SaveKeys persists API keys and key pool to keys.yaml (0600 permissions).
func SaveKeys(apiKeys map[string]string, apiKeyPool map[string][]string, path string) error {
	if path == "" {
		path = DefaultKeysPath
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	toSave := make(map[string]any)
	for k, v := range apiKeys {
		trimmed := strings.TrimSpace(v)
		if trimmed != "" {
			toSave[k] = trimmed
		}
	}

	if apiKeyPool != nil {
		poolClean := make(map[string][]string)
		for k, vList := range apiKeyPool {
			var cleanList []string
			for _, item := range vList {
				trimmed := strings.TrimSpace(item)
				if trimmed != "" {
					cleanList = append(cleanList, trimmed)
				}
			}
			if len(cleanList) > 0 {
				poolClean[k] = cleanList
			}
		}
		if len(poolClean) > 0 {
			toSave["key_pool"] = poolClean
		}
	}

	if len(toSave) == 0 {
		if _, err := os.Stat(path); err == nil {
			_ = os.WriteFile(path, []byte(""), 0600)
		}
		return nil
	}

	data, err := yaml.Marshal(toSave)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	_ = os.Chmod(path, 0600)
	return nil
}

// LoadConfig loads ~/.panj/config.yaml, merges ~/.panj/keys.yaml, and overlays environment variables.
func LoadConfig() *Settings {
	return LoadConfigFromPath(DefaultConfigPath, DefaultKeysPath)
}

// LoadConfigFromPath loads configuration from specific config and keys paths.
func LoadConfigFromPath(configPath, keysPath string) *Settings {
	s := NewDefaultSettings()
	if configPath == "" {
		configPath = DefaultConfigPath
	}
	if keysPath == "" {
		keysPath = DefaultKeysPath
	}

	if data, err := os.ReadFile(configPath); err == nil {
		_ = yaml.Unmarshal(data, s)
	}

	// Merge saved keys from keys.yaml
	savedKeys, savedPool := loadSavedKeys(keysPath)
	for provider, key := range savedKeys {
		if _, exists := s.APIKeys[provider]; !exists || s.APIKeys[provider] == "" {
			s.APIKeys[provider] = key
		}
	}
	for provider, poolList := range savedPool {
		if _, exists := s.APIKeyPool[provider]; !exists || len(s.APIKeyPool[provider]) == 0 {
			s.APIKeyPool[provider] = poolList
		}
	}

	// Overlay environment variables
	loadEnvKeys(s)

	// Resolve default model if empty
	if s.Model == "" && s.Provider != "" {
		defaults := map[string]string{
			"google":     "gemini-2.5-flash",
			"openai":     "gpt-4o-mini",
			"anthropic":  "claude-3-5-sonnet-latest",
			"groq":       "llama-3.3-70b-versatile",
			"mistral":    "codestral-latest",
			"xai":        "grok-2-1212",
			"openrouter": "openrouter/free",
			"cerebras":   "zai-glm-4.7",
			"ollama":     "qwen2.5-coder:7b",
			"ollama-api": "llama3.3",
			"llamacpp":   "llamacpp",
		}
		if def, ok := defaults[s.Provider]; ok {
			s.Model = def
		}
	}
	if s.Model == "" {
		s.Model = "qwen2.5-coder:7b"
	}
	if s.Provider == "" {
		s.Provider = "ollama"
	}

	return s
}

// SaveConfig persists the current Settings to ~/.panj/config.yaml and saves API keys to ~/.panj/keys.yaml.
func SaveConfig(s *Settings) error {
	return SaveConfigToPath(s, DefaultConfigPath, DefaultKeysPath)
}

// SaveConfigToPath persists Settings to specific config and keys paths.
// Workspace, APIKeys, and APIKeyPool are stripped from config.yaml.
func SaveConfigToPath(s *Settings, configPath, keysPath string) error {
	if s == nil {
		s = NewDefaultSettings()
	}
	if configPath == "" {
		configPath = DefaultConfigPath
	}
	if keysPath == "" {
		keysPath = DefaultKeysPath
	}

	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	clone := *s
	clone.Workspace = ""
	clone.APIKeys = nil
	clone.APIKeyPool = nil

	data, err := yaml.Marshal(&clone)
	if err != nil {
		return err
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return err
	}

	if len(s.APIKeys) == 0 && len(s.APIKeyPool) == 0 {
		// Never wipe existing saved keys on disk when SaveConfig is called with an uninitialized/empty APIKeys map
		savedKeys, savedPool := loadSavedKeys(keysPath)
		if len(savedKeys) > 0 {
			if s.APIKeys == nil {
				s.APIKeys = make(map[string]string)
			}
			for k, v := range savedKeys {
				s.APIKeys[k] = v
			}
		}
		if len(savedPool) > 0 {
			if s.APIKeyPool == nil {
				s.APIKeyPool = make(map[string][]string)
			}
			for k, v := range savedPool {
				s.APIKeyPool[k] = v
			}
		}
	}

	if len(s.APIKeys) > 0 || len(s.APIKeyPool) > 0 {
		if err := SaveKeys(s.APIKeys, s.APIKeyPool, keysPath); err != nil {
			return err
		}
	}
	return nil
}
