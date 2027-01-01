package llm

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ToolCall represents a tool/function call requested by the LLM.
type ToolCall struct {
	ID               string         `json:"id"`
	Name             string         `json:"name"`
	Arguments        map[string]any `json:"arguments"`
	ThoughtSignature string         `json:"thought_signature,omitempty"`
}

// ImageAttachment represents an image attached to a message.
type ImageAttachment struct {
	Name     string `json:"name,omitempty"`
	MimeType string `json:"mime_type"`
	Data     string `json:"data"` // raw base64
}

// Message represents a single chat turn.
type Message struct {
	Role             string            `json:"role"`
	Content          string            `json:"content"`
	Thinking         string            `json:"thinking,omitempty"`
	ThoughtSignature string            `json:"thought_signature,omitempty"`
	RawParts         []map[string]any  `json:"raw_parts,omitempty"`
	ToolCalls        []ToolCall        `json:"tool_calls,omitempty"`
	ToolCallID       string            `json:"tool_call_id,omitempty"`
	ToolName         string            `json:"tool_name,omitempty"`
	Images           []ImageAttachment `json:"images,omitempty"`
}

// ChatOptions holds all parameters required to perform a chat completion.
type ChatOptions struct {
	Model                 string            `json:"model"`
	Provider              string            `json:"provider"`
	SystemPrompt          string            `json:"system_prompt"`
	Messages              []Message         `json:"messages"`
	Tools                 []map[string]any  `json:"tools,omitempty"`
	TimeoutSec            float64           `json:"timeout_sec,omitempty"`
	ContextWindowOverride int               `json:"context_window_override,omitempty"`
	MaxTokens             int               `json:"max_tokens,omitempty"`
	ReasoningEffort       string            `json:"reasoning_effort,omitempty"` // "auto", "low", "medium", "high", "max", "none"
	Temperature           float64           `json:"temperature,omitempty"`      // 0 = provider default
	TopP                  float64           `json:"top_p,omitempty"`            // 0 = provider default
	ThinkOpenTag          string            `json:"think_open_tag,omitempty"`   // optional custom reasoning open tag (e.g. "<think>")
	ThinkCloseTag         string            `json:"think_close_tag,omitempty"`  // optional custom reasoning close tag (e.g. "</think>")
	OllamaBaseURL         string            `json:"ollama_base_url,omitempty"`
	OllamaAPIBaseURL      string            `json:"ollama_api_base_url,omitempty"`
	APIKeys               map[string]string `json:"api_keys,omitempty"`
	BaseURLs              map[string]string `json:"base_urls,omitempty"`
}

// NormalizeEffort normalizes a user/API reasoning effort string into a canonical tier:
// "auto", "low", "medium", "high", "max", or "none".
func NormalizeEffort(effort string) string {
	switch strings.ToLower(strings.TrimSpace(effort)) {
	case "low", "minimal", "min":
		return "low"
	case "medium", "med", "balanced":
		return "medium"
	case "high":
		return "high"
	case "max", "xhigh", "extra_high", "maximum":
		return "max"
	case "none", "off", "disabled", "false":
		return "none"
	default:
		return "auto"
	}
}

// SupportsReasoningEffort returns true if the given model/provider supports reasoning effort / thinking depth controls.
func SupportsReasoningEffort(model string, provider string) bool {
	low := strings.ToLower(strings.TrimSpace(model))
	prov := strings.ToLower(strings.TrimSpace(provider))
	if prov == "" {
		prov = DetectProvider(model, "")
	}
	switch prov {
	case "anthropic":
		return strings.Contains(low, "-5") || strings.Contains(low, "-4") || strings.Contains(low, "3-7") || strings.Contains(low, "fable")
	case "google":
		return strings.Contains(low, "gemini-4") || strings.Contains(low, "gemini-3") || strings.Contains(low, "gemini-2.5") || strings.Contains(low, "antigravity") || strings.Contains(low, "deep-research") || strings.Contains(low, "pro") || strings.Contains(low, "flash")
	case "qwen":
		return strings.Contains(low, "qwen3") || strings.Contains(low, "qwq") || strings.Contains(low, "qvq") || strings.Contains(low, "deepseek") || strings.Contains(low, "glm-5") || strings.Contains(low, "qwen-max") || strings.Contains(low, "qwen-plus")
	case "kimi":
		return strings.Contains(low, "kimi-k") || strings.Contains(low, "thinking")
	case "openai":
		return strings.HasPrefix(low, "gpt-5") || strings.HasPrefix(low, "gpt-6") || strings.HasPrefix(low, "o1") || strings.HasPrefix(low, "o3") || strings.HasPrefix(low, "o4")
	case "xai":
		return strings.Contains(low, "grok-3") || strings.Contains(low, "grok-4")
	case "ollama", "ollama-api":
		return strings.Contains(low, "deepseek") || strings.Contains(low, "kimi") || strings.Contains(low, "glm") || strings.Contains(low, "qwen3") || strings.Contains(low, "qwq") || strings.Contains(low, "gemma-4") || strings.Contains(low, "gemma4") || strings.Contains(low, "cvetka") || strings.Contains(low, ":cloud")
	case "llamacpp", "lmstudio":
		return strings.Contains(low, "gemma-4") || strings.Contains(low, "gemma4") || strings.Contains(low, "cvetka") || strings.Contains(low, "deepseek") || strings.Contains(low, "qwen3") || strings.Contains(low, "qwq") || strings.Contains(low, "glm") || strings.Contains(low, "kimi") || strings.Contains(low, "reason") || strings.Contains(low, "thinking")
	default:
		return strings.Contains(low, "deepseek") || strings.Contains(low, "gemma-4") || strings.Contains(low, "gemma4") || strings.Contains(low, "cvetka") || strings.Contains(low, "reason") || strings.Contains(low, "thinking") || strings.Contains(low, "qwq")
	}
}

// StreamCallbacks receives streaming chunks in real time.
type StreamCallbacks struct {
	OnText       func(chunk string)
	OnThinking   func(chunk string)
	OnToolStream func(toolName string, totalBytes int, preview string)
}

// ChatResult contains the accumulated response from the LLM.
type ChatResult struct {
	Content          string           `json:"content"`
	Thinking         string           `json:"thinking"`
	ThoughtSignature string           `json:"thought_signature,omitempty"`
	RawParts         []map[string]any `json:"raw_parts,omitempty"`
	ToolCalls        []ToolCall       `json:"tool_calls"`
	StopReason       string           `json:"stop_reason,omitempty"`
	InputTokens      int              `json:"input_tokens"`
	OutputTokens     int              `json:"output_tokens"`
	CacheReadTokens  int              `json:"cache_read_tokens,omitempty"`
	CacheWriteTokens int              `json:"cache_write_tokens,omitempty"`
}

var knownProviders = map[string]bool{
	"ollama":     true,
	"ollama-api": true,
	"openai":     true,
	"anthropic":  true,
	"google":     true,
	"groq":       true,
	"mistral":    true,
	"xai":        true,
	"openrouter": true,
	"cerebras":   true,
	"kimi":       true,
	"qwen":       true,
	"lmstudio":   true,
	"llamacpp":   true,
}

type customProviderEntry struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	BaseURL string   `json:"base_url"`
	APIKey  string   `json:"api_key,omitempty"`
	Models  []string `json:"models"`
}

func loadCustomProvidersForLLM() []customProviderEntry {
	dir := os.Getenv("PANJ_CONFIG_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil
		}
		dir = filepath.Join(home, ".panj")
	}
	data, err := os.ReadFile(filepath.Join(dir, "custom_providers.json"))
	if err != nil || len(data) == 0 {
		return nil
	}
	var list []customProviderEntry
	if err := json.Unmarshal(data, &list); err != nil {
		return nil
	}
	return list
}

// DetectProvider auto-detects the provider name from the model identifier.
func DetectProvider(model string, configuredProvider string) string {
	m := strings.TrimSpace(model)
	lower := strings.ToLower(m)
	customList := loadCustomProvidersForLLM()

	normConfigured := strings.ToLower(strings.TrimSpace(configuredProvider))
	switch normConfigured {
	case "llama.cpp":
		normConfigured = "llamacpp"
	case "lm studio":
		normConfigured = "lmstudio"
	case "ollama cloud (local)", "ollama (local)", "ollama local":
		normConfigured = "ollama"
	case "ollama api", "ollama cloud":
		normConfigured = "ollama-api"
	}

	// 1. If model has explicit provider/model prefix (for known or custom providers), split and return provider.
	if idx := strings.Index(lower, "/"); idx != -1 {
		prefix := lower[:idx]
		if knownProviders[prefix] {
			return prefix
		}
		for _, cp := range customList {
			if strings.EqualFold(cp.ID, prefix) {
				return strings.ToLower(cp.ID)
			}
		}
	}

	for _, cp := range customList {
		for _, cm := range cp.Models {
			if strings.EqualFold(strings.TrimSpace(cm), m) {
				return strings.ToLower(cp.ID)
			}
		}
	}

	// 2. Identify local file paths, GGUF files, or local llama.cpp models like Cvetka (e.g. E:\models\..., /home/..., model.gguf, cvetka-r1-27b)
	isWindowsPath := len(m) >= 2 && ((m[0] >= 'a' && m[0] <= 'z') || (m[0] >= 'A' && m[0] <= 'Z')) && m[1] == ':'
	hasPathSep := strings.Contains(m, "\\") || strings.HasPrefix(m, "/") || strings.HasPrefix(m, "./") || strings.HasPrefix(m, "../")
	isGGUF := strings.HasSuffix(lower, ".gguf") || strings.Contains(lower, ".gguf") || strings.HasSuffix(lower, ".bin")
	isKnownLlamaCpp := strings.Contains(lower, "cvetka")

	if isWindowsPath || hasPathSep || isGGUF || isKnownLlamaCpp {
		if normConfigured == "lmstudio" {
			return "lmstudio"
		}
		return "llamacpp"
	}

	// 3. If configuredProvider is explicitly a local server or Ollama Cloud API, retain it!
	// Do not let model naming heuristics (e.g. ':cloud' forcing local 'ollama', or 'deepseek-v4'/'glm-5' hijacking to 'qwen')
	// override an explicit provider selection.
	if normConfigured == "llamacpp" || normConfigured == "lmstudio" || normConfigured == "ollama-api" {
		return normConfigured
	}

	// 4. If model ends with :cloud, use "ollama".
	if strings.HasSuffix(lower, ":cloud") {
		return "ollama"
	}

	// 5. If model contains : (e.g. ornith-1.5:9b, qwen2.5-coder:7b), return "ollama".
	// Must NOT match URLs or Windows drive letters!
	if strings.Contains(lower, ":") && !strings.HasPrefix(lower, "http:") && !strings.HasPrefix(lower, "https:") && !isWindowsPath {
		return "ollama"
	}

	// 6. Cloud model prefix heuristics

	// Google Gemini / Gemma / Antigravity / Deep Research cloud models
	if strings.HasPrefix(lower, "gemini-") || strings.HasPrefix(lower, "gemma-") || strings.HasPrefix(lower, "antigravity-") || strings.HasPrefix(lower, "deep-research-") || strings.HasPrefix(lower, "learnlm-") {
		return "google"
	}

	// OpenAI GPT / o-series reasoning models
	if strings.HasPrefix(lower, "gpt-") || strings.HasPrefix(lower, "o1") || strings.HasPrefix(lower, "o3") || strings.HasPrefix(lower, "o4") || strings.HasPrefix(lower, "chatgpt-") {
		return "openai"
	}

	// Anthropic Claude models
	if strings.HasPrefix(lower, "claude-") {
		return "anthropic"
	}

	// xAI Grok models
	if strings.HasPrefix(lower, "grok-") {
		return "xai"
	}

	// Mistral models (when not local Ollama tag with ':')
	if strings.HasPrefix(lower, "codestral-") || strings.HasPrefix(lower, "pixtral-") || strings.HasPrefix(lower, "ministral-") || strings.HasPrefix(lower, "mistral-") {
		return "mistral"
	}

	// Moonshot Kimi models (when not ':cloud')
	if strings.HasPrefix(lower, "kimi-") || strings.HasPrefix(lower, "moonshot-") {
		return "kimi"
	}

	// Alibaba QwenCloud / DashScope models (when not local Ollama tag with ':')
	// Matches qwen3.8-max, qwen3-coder-plus, qwen3.7-plus, qwen2.5-max, qwen-max, qwq-plus, qvq-max, etc.
	if strings.HasPrefix(lower, "qwen") || strings.HasPrefix(lower, "qwq") || strings.HasPrefix(lower, "qvq") {
		return "qwen"
	}

	// QwenCloud also hosts non-colon deepseek-v4-* and glm-5.* models
	if strings.HasPrefix(lower, "deepseek-v4") || strings.HasPrefix(lower, "glm-5") {
		return "qwen"
	}

	// Otherwise return configuredProvider (default "ollama").
	if configuredProvider != "" {
		return configuredProvider
	}
	return "ollama"
}

// cleanModel strips provider prefixes (e.g. "openai/gpt-4o" -> "gpt-4o",
// but preserves model names for providers like openrouter: "openrouter/anthropic/claude" -> "anthropic/claude").
func cleanModel(model string, provider string) string {
	m := strings.TrimSpace(model)
	lower := strings.ToLower(m)
	if idx := strings.Index(lower, "/"); idx != -1 {
		prefix := lower[:idx]
		if prefix == strings.ToLower(provider) || knownProviders[prefix] {
			return m[idx+1:]
		}
		for _, cp := range loadCustomProvidersForLLM() {
			if strings.EqualFold(cp.ID, prefix) {
				return m[idx+1:]
			}
		}
	}
	return m
}

// ChatStream executes a streaming chat completion with the detected/specified LLM provider.
func ChatStream(ctx context.Context, opts ChatOptions, cb StreamCallbacks) (*ChatResult, error) {
	if opts.Provider == "" {
		opts.Provider = DetectProvider(opts.Model, "")
	}
	if opts.Provider == "kimi" {
		if getAPIKey(opts, "kimi", "moonshot", "MOONSHOT_API_KEY", "KIMI_API_KEY") == "" &&
			getAPIKey(opts, "qwen", "dashscope", "DASHSCOPE_API_KEY", "QWEN_API_KEY") != "" {
			opts.Provider = "qwen"
		}
	}
	opts.Model = cleanModel(opts.Model, opts.Provider)

	for _, cp := range loadCustomProvidersForLLM() {
		if strings.EqualFold(cp.ID, opts.Provider) {
			provID := strings.ToLower(cp.ID)
			opts.Provider = provID
			if opts.BaseURLs == nil {
				opts.BaseURLs = make(map[string]string)
			}
			if opts.BaseURLs[provID] == "" && cp.BaseURL != "" {
				opts.BaseURLs[provID] = cp.BaseURL
			}
			if opts.APIKeys == nil {
				opts.APIKeys = make(map[string]string)
			}
			if opts.APIKeys[provID] == "" && cp.APIKey != "" {
				opts.APIKeys[provID] = cp.APIKey
			}
			break
		}
	}

	timeout := 600 * time.Second
	if opts.TimeoutSec > 0 {
		timeout = time.Duration(opts.TimeoutSec * float64(time.Second))
		effort := NormalizeEffort(opts.ReasoningEffort)
		if (effort == "high" || effort == "max") && timeout < 600*time.Second && SupportsReasoningEffort(opts.Model, opts.Provider) {
			timeout = 600 * time.Second
		}
	}
	dispatchOnce := func(callCtx context.Context, callCb StreamCallbacks) (*ChatResult, error) {
		switch opts.Provider {
		case "ollama", "ollama-api":
			return streamOllama(callCtx, opts, callCb)
		case "anthropic":
			return streamAnthropic(callCtx, opts, callCb)
		case "google":
			return streamGemini(callCtx, opts, callCb)
		case "openai", "groq", "openrouter", "mistral", "xai", "cerebras", "kimi", "qwen", "lmstudio", "llamacpp":
			return streamOpenAICompat(callCtx, opts, callCb)
		default:
			return streamOpenAICompat(callCtx, opts, callCb)
		}
	}

	const maxRetries = 3
	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var textEmitted, thinkEmitted bool
		wrappedCb := StreamCallbacks{
			OnText: func(chunk string) {
				if chunk != "" {
					textEmitted = true
				}
				if cb.OnText != nil {
					cb.OnText(chunk)
				}
			},
			OnThinking: func(chunk string) {
				if chunk != "" {
					thinkEmitted = true
				}
				if cb.OnThinking != nil {
					cb.OnThinking(chunk)
				}
			},
			OnToolStream: cb.OnToolStream,
		}

		reqCtx, cancel := context.WithTimeout(ctx, timeout)
		res, err := dispatchOnce(reqCtx, wrappedCb)
		cancel()
		if err == nil {
			return res, nil
		}
		lastErr = err
		if attempt < maxRetries && !textEmitted && !thinkEmitted && IsTransientLLMError(err) {
			backoff := time.Duration(1500*(1<<attempt)) * time.Millisecond
			select {
			case <-time.After(backoff):
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		break
	}
	return nil, lastErr
}

// IsTransientLLMError returns true if err represents an HTTP 503 (High Demand / Overloaded /
// Service Unavailable), HTTP 429 (Rate Limit), or temporary upstream gateway error.
func IsTransientLLMError(err error) bool {
	if err == nil {
		return false
	}
	low := strings.ToLower(err.Error())
	return strings.Contains(low, "503") ||
		strings.Contains(low, "high demand") ||
		strings.Contains(low, "overloaded") ||
		strings.Contains(low, "service unavailable") ||
		strings.Contains(low, "\"unavailable\"") ||
		strings.Contains(low, "resource_exhausted") ||
		strings.Contains(low, "429") ||
		strings.Contains(low, "rate limit") ||
		strings.Contains(low, "too many requests") ||
		strings.Contains(low, "502") ||
		strings.Contains(low, "504") ||
		strings.Contains(low, "529") ||
		strings.Contains(low, "connection reset")
}

// nextPowerOf2 computes the smallest power of 2 greater than or equal to n.
func nextPowerOf2(n int) int {
	if n <= 1 {
		return 1
	}
	p := 1
	for p < n {
		p <<= 1
	}
	return p
}

// estimateTokens estimates total token count from system prompt, messages, and tools.
func estimateTokens(opts ChatOptions) int {
	chars := len(opts.SystemPrompt)
	for _, msg := range opts.Messages {
		chars += len(msg.Content)
		chars += len(msg.Thinking)
		chars += len(msg.ToolName)
		chars += len(msg.ToolCallID)
		for _, tc := range msg.ToolCalls {
			chars += len(tc.Name)
			if len(tc.Arguments) > 0 {
				if b, err := json.Marshal(tc.Arguments); err == nil {
					chars += len(b)
				}
			}
		}
	}
	if len(opts.Tools) > 0 {
		if b, err := json.Marshal(opts.Tools); err == nil {
			chars += len(b)
		}
	}
	return chars / 3
}

// computeOllamaNumCtx computes dynamic num_ctx: max(16384, nextPowerOf2(estimatedTokens + 4096)), capped at 65536.
func computeOllamaNumCtx(opts ChatOptions) int {
	if opts.ContextWindowOverride > 0 {
		return opts.ContextWindowOverride
	}
	estTokens := estimateTokens(opts)
	target := estTokens + 4096
	numCtx := nextPowerOf2(target)
	if numCtx < 16384 {
		numCtx = 16384
	}
	if numCtx > 65536 {
		numCtx = 65536
	}
	return numCtx
}

// getAPIKey retrieves the API key for a provider from options or environment variables.
func getAPIKey(opts ChatOptions, provider string, envVars ...string) string {
	if opts.APIKeys != nil {
		if k, ok := opts.APIKeys[provider]; ok && strings.TrimSpace(k) != "" {
			return strings.TrimSpace(k)
		}
		if provider == "google" || provider == "gemini" {
			if k, ok := opts.APIKeys["google"]; ok && strings.TrimSpace(k) != "" {
				return strings.TrimSpace(k)
			}
			if k, ok := opts.APIKeys["gemini"]; ok && strings.TrimSpace(k) != "" {
				return strings.TrimSpace(k)
			}
		} else if provider == "ollama-api" || provider == "ollama" {
			if k, ok := opts.APIKeys["ollama-api"]; ok && strings.TrimSpace(k) != "" {
				return strings.TrimSpace(k)
			}
			if k, ok := opts.APIKeys["ollama"]; ok && strings.TrimSpace(k) != "" {
				return strings.TrimSpace(k)
			}
		}
	}
	for _, env := range envVars {
		if val := strings.TrimSpace(os.Getenv(env)); val != "" {
			return val
		}
	}
	return ""
}

// getBaseURL retrieves the base URL for a provider from options or defaults.
func getBaseURL(opts ChatOptions, provider string, defaultURL string) string {
	if opts.BaseURLs != nil {
		if u, ok := opts.BaseURLs[provider]; ok && u != "" {
			return strings.TrimRight(u, "/")
		}
	}
	return strings.TrimRight(defaultURL, "/")
}

// sanitizeSchema recursively strips unsupported keys for strict JSON Schema validators (e.g. Google Gemini).
func sanitizeSchema(val any) any {
	switch v := val.(type) {
	case map[string]any:
		cleaned := make(map[string]any, len(v))
		for k, item := range v {
			if k == "$schema" || k == "additionalProperties" || k == "$ref" || k == "definitions" || k == "$defs" {
				continue
			}
			cleaned[k] = sanitizeSchema(item)
		}
		return cleaned
	case []any:
		cleaned := make([]any, len(v))
		for i, item := range v {
			cleaned[i] = sanitizeSchema(item)
		}
		return cleaned
	default:
		return val
	}
}

const (
	openThinkTag  = "<think>"
	closeThinkTag = "</think>"
)

var thinkTagReplacements = []struct {
	from string
	to   string
}{
	{"<|channel>thought\r\n", openThinkTag},
	{"<|channel>thought\n", openThinkTag},
	{"<|channel>thought", openThinkTag},
	{"<channel|>", closeThinkTag},
	{"<|thought|>", openThinkTag},
	{"<|/thought|>", closeThinkTag},
	{"⸢CHANNEL⸥thought\r\n", openThinkTag},
	{"⸢CHANNEL⸥thought\n", openThinkTag},
	{"⸢CHANNEL⸥thought", openThinkTag},
	{"⸢/CHANNEL⸥", closeThinkTag},
}

var thoughtTagPrefixes = []string{
	"<|channel>thought",
	"<channel|>",
	"<|thought|>",
	"<|/thought|>",
	"⸢CHANNEL⸥thought",
	"⸢/CHANNEL⸥",
	"<tool_call>",
	"<|tool_call",
	openThinkTag,
	closeThinkTag,
}

type thinkParseStage int

const (
	stageInit thinkParseStage = iota
	stagePlainThought
	stageTagStream
)

// ThinkStreamParser separates inline <think>...</think>, Gemma-4 channel blocks,
// and plain leading "thought\n" blocks from user-facing content during streaming.
type ThinkStreamParser struct {
	cb                 StreamCallbacks
	stage              thinkParseStage
	inThink            bool
	plainParaConfirmed bool
	buf                string
	plainBuf           string
	thoughtParaCount   int
	content            strings.Builder
	thinking           strings.Builder
	openTag            string
	closeTag           string
}

// NewThinkStreamParser creates a new ThinkStreamParser.
func NewThinkStreamParser(cb StreamCallbacks) *ThinkStreamParser {
	return &ThinkStreamParser{cb: cb, openTag: openThinkTag, closeTag: closeThinkTag}
}

// WithTags configures custom reasoning delimiter tags (e.g. "<reasoning>" and
// "</reasoning>"). Empty values keep the built-in  thinking/</think> tags.
// The tags are normalized into the canonical pair during streaming so custom
// delimiters, partial chunks and tool calls all follow the same code path.
func (p *ThinkStreamParser) WithTags(open, close string) *ThinkStreamParser {
	open = strings.TrimSpace(open)
	close = strings.TrimSpace(close)
	if open != "" {
		p.openTag = open
	}
	if close != "" {
		p.closeTag = close
	}
	if p.openTag == "" {
		p.openTag = openThinkTag
	}
	if p.closeTag == "" {
		p.closeTag = closeThinkTag
	}
	return p
}

// normalizeTags maps custom delimiters and model-specific aliases to the
// canonical  thinking/</think> pair.
func (p *ThinkStreamParser) normalizeTags(s string) string {
	if p.openTag != "" && p.openTag != openThinkTag && strings.Contains(s, p.openTag) {
		s = strings.ReplaceAll(s, p.openTag, openThinkTag)
	}
	if p.closeTag != "" && p.closeTag != closeThinkTag && strings.Contains(s, p.closeTag) {
		s = strings.ReplaceAll(s, p.closeTag, closeThinkTag)
	}
	return normalizeThinkTags(s)
}

// partialTagSuffixLen returns how many trailing bytes of s could be the start
// of a known tag (including custom delimiters configured via WithTags).
func (p *ThinkStreamParser) partialTagSuffixLen(s string) int {
	keep := partialTagSuffixLen(s)
	for _, tag := range []string{p.openTag, p.closeTag} {
		if tag == "" || tag == openThinkTag || tag == closeThinkTag {
			continue
		}
		for i := 1; i < len(tag) && i <= len(s); i++ {
			if strings.HasPrefix(tag, s[len(s)-i:]) && i > keep {
				keep = i
			}
		}
	}
	return keep
}

func (p *ThinkStreamParser) emitContent(chunk string) {
	if chunk == "" {
		return
	}
	p.content.WriteString(chunk)
	if p.cb.OnText != nil {
		p.cb.OnText(chunk)
	}
}

// FeedThinking feeds explicitly separated thinking tokens.
func (p *ThinkStreamParser) FeedThinking(text string) {
	if text == "" {
		return
	}
	p.thinking.WriteString(text)
	if p.cb.OnThinking != nil {
		p.cb.OnThinking(text)
	}
}

func normalizeThinkTags(s string) string {
	for _, rep := range thinkTagReplacements {
		if strings.Contains(s, rep.from) {
			s = strings.ReplaceAll(s, rep.from, rep.to)
		}
	}
	return s
}

func partialTagSuffixLen(s string) int {
	keep := 0
	for _, tag := range thoughtTagPrefixes {
		for i := 1; i < len(tag) && i <= len(s); i++ {
			if strings.HasPrefix(tag, s[len(s)-i:]) && i > keep {
				keep = i
			}
		}
	}
	return keep
}

func isDirectAnswerHead(s string) bool {
	trimmed := strings.TrimLeft(s, " \t\r\n")
	return strings.HasPrefix(trimmed, "#") ||
		strings.HasPrefix(trimmed, "```") ||
		strings.HasPrefix(trimmed, "<tool_call>") ||
		strings.HasPrefix(trimmed, "---") ||
		strings.HasPrefix(trimmed, "- ") ||
		strings.HasPrefix(trimmed, "* ")
}

var thoughtLeadPrefixes = []string{
	"the user", "user ", "i should", "i need", "i will", "i can", "i'll", "i'm ",
	"i am ", "the user's", "so i ", "my goal", "here's ", "keep it", "be concise", "briefly",
	"let me", "let's", "no tools", "first,", "second,", "wait,", "okay,",
	"now i", "looking at", "since the user", "this is a", "according to",
	"we need", "we should", "to answer this", "my role", "check if",
}

func isThoughtParagraph(para string) bool {
	trimmed := strings.TrimSpace(para)
	if trimmed == "" || isDirectAnswerHead(trimmed) {
		return false
	}
	lower := strings.ToLower(trimmed)
	for _, pref := range thoughtLeadPrefixes {
		if strings.HasPrefix(lower, pref) {
			return true
		}
	}
	markers := []string{
		"in slovenian", "without tools", "friendly response", "tool_call", "system prompt",
	}
	for _, mk := range markers {
		if strings.Contains(lower, mk) {
			return true
		}
	}
	return false
}

func couldBeThoughtPrefix(s string) bool {
	lower := strings.ToLower(strings.TrimLeft(s, " \t\r\n"))
	if lower == "" || len(lower) >= 20 {
		return false
	}
	for _, pref := range thoughtLeadPrefixes {
		if strings.HasPrefix(pref, lower) {
			return true
		}
	}
	return false
}

// FeedContent feeds text content chunks, extracting any <think>...</think>, channel, or plain thought blocks in real time.
func (p *ThinkStreamParser) FeedContent(text string) {
	if text == "" {
		return
	}
	p.buf = p.normalizeTags(p.buf + text)

	if p.stage == stageInit {
		trimmed := strings.TrimLeft(p.buf, " \t\r\n")
		if trimmed == "" {
			return
		}
		if strings.HasPrefix(trimmed, "thought\r\n") || strings.HasPrefix(trimmed, "thought\n") || strings.HasPrefix(trimmed, "thought ") {
			p.buf = ""
			after := strings.TrimPrefix(trimmed, "thought")
			after = strings.TrimPrefix(after, "\r\n")
			after = strings.TrimPrefix(after, "\n")
			after = strings.TrimPrefix(after, " ")
			p.stage = stagePlainThought
			p.plainParaConfirmed = true
			p.plainBuf = strings.ReplaceAll(after, "\r\n", "\n")
			p.drainPlainThought(false)
			return
		}
		// Hold briefly only if trimmed is a strict prefix of "thought\n" or of a known tag
		if len(trimmed) <= 8 && (strings.HasPrefix("thought\n", trimmed) || strings.HasPrefix("thought ", trimmed) || strings.HasPrefix("thought\r\n", trimmed)) {
			return
		}
		if p.partialTagSuffixLen(trimmed) == len(trimmed) {
			return
		}
		p.stage = stageTagStream
	}

	if p.stage == stagePlainThought {
		p.plainBuf += strings.ReplaceAll(p.buf, "\r\n", "\n")
		p.buf = ""
		p.drainPlainThought(false)
		return
	}

	p.drainTagStream()
}

func (p *ThinkStreamParser) drainPlainThought(flush bool) {
	switchToContent := func() {
		rest := p.plainBuf
		p.plainBuf = ""
		p.stage = stageTagStream
		p.inThink = false
		p.plainParaConfirmed = false
		p.buf = rest
		p.drainTagStream()
	}

	for len(p.plainBuf) > 0 {
		if idx := strings.Index(p.plainBuf, closeThinkTag); idx != -1 {
			if idx > 0 {
				p.FeedThinking(p.plainBuf[:idx])
			}
			p.plainBuf = p.plainBuf[idx+len(closeThinkTag):]
			switchToContent()
			return
		}

		tcIdx := -1
		for _, tag := range []string{"<tool_call>", "<|tool_call"} {
			if idx := strings.Index(p.plainBuf, tag); idx != -1 && (tcIdx == -1 || idx < tcIdx) {
				tcIdx = idx
			}
		}
		if tcIdx != -1 {
			if tcIdx > 0 {
				p.FeedThinking(p.plainBuf[:tcIdx])
			}
			p.plainBuf = p.plainBuf[tcIdx:]
			switchToContent()
			return
		}

		if p.plainParaConfirmed {
			if idx := strings.Index(p.plainBuf, "\n\n"); idx != -1 {
				p.FeedThinking(p.plainBuf[:idx+2])
				p.thoughtParaCount++
				p.plainParaConfirmed = false
				p.plainBuf = strings.TrimLeft(p.plainBuf[idx+2:], "\n")
				continue
			}
			if flush {
				p.FeedThinking(p.plainBuf)
				p.plainBuf = ""
				p.stage = stageTagStream
				p.plainParaConfirmed = false
				return
			}
			keep := p.partialTagSuffixLen(p.plainBuf)
			if keep == 0 && strings.HasSuffix(p.plainBuf, "\n") {
				keep = 1
			}
			emitLen := len(p.plainBuf) - keep
			if emitLen > 0 {
				p.FeedThinking(p.plainBuf[:emitLen])
				p.plainBuf = p.plainBuf[emitLen:]
			}
			return
		}

		// Start of paragraph 1+ right after "\n\n": decide quickly whether it's still reasoning or the real answer.
		if isDirectAnswerHead(p.plainBuf) {
			switchToContent()
			return
		}
		if isThoughtParagraph(p.plainBuf) {
			p.plainParaConfirmed = true
			continue
		}

		trimmedLead := strings.TrimLeft(p.plainBuf, " \t\r\n")
		nl := strings.IndexByte(p.plainBuf, '\n')
		if (nl > 0 && !isThoughtParagraph(p.plainBuf[:nl])) ||
			(nl == -1 && len(trimmedLead) >= 36 && !couldBeThoughtPrefix(trimmedLead)) {
			switchToContent()
			return
		}

		if idx := strings.Index(p.plainBuf, "\n\n"); idx != -1 {
			para := p.plainBuf[:idx]
			if isThoughtParagraph(para) {
				p.FeedThinking(para + "\n\n")
				p.thoughtParaCount++
				p.plainBuf = strings.TrimLeft(p.plainBuf[idx+2:], "\n")
				continue
			}
			switchToContent()
			return
		}

		if !flush {
			return
		}

		rem := p.plainBuf
		p.plainBuf = ""
		p.stage = stageTagStream
		if isThoughtParagraph(rem) {
			p.FeedThinking(rem)
		} else {
			p.emitContent(rem)
		}
		return
	}
}

func (p *ThinkStreamParser) drainTagStream() {
	for len(p.buf) > 0 {
		if !p.inThink {
			idx := strings.Index(p.buf, openThinkTag)
			if idx != -1 {
				if idx > 0 {
					p.emitContent(p.buf[:idx])
				}
				p.inThink = true
				p.buf = p.buf[idx+len(openThinkTag):]
				continue
			}

			keep := p.partialTagSuffixLen(p.buf)
			emitLen := len(p.buf) - keep
			if emitLen > 0 {
				p.emitContent(p.buf[:emitLen])
				p.buf = p.buf[emitLen:]
			}
			break
		} else {
			idx := strings.Index(p.buf, closeThinkTag)
			if idx != -1 {
				if idx > 0 {
					p.FeedThinking(p.buf[:idx])
				}
				p.inThink = false
				p.buf = p.buf[idx+len(closeThinkTag):]
				continue
			}

			keep := p.partialTagSuffixLen(p.buf)
			emitLen := len(p.buf) - keep
			if emitLen > 0 {
				p.FeedThinking(p.buf[:emitLen])
				p.buf = p.buf[emitLen:]
			}
			break
		}
	}
}

// Flush flushes any remaining buffered text.
func (p *ThinkStreamParser) Flush() {
	if p.stage == stageInit && len(p.buf) > 0 {
		trimmed := strings.TrimLeft(p.buf, " \t\r\n")
		if strings.HasPrefix(trimmed, "thought\r\n") || strings.HasPrefix(trimmed, "thought\n") || strings.HasPrefix(trimmed, "thought ") {
			p.buf = ""
			after := strings.TrimPrefix(trimmed, "thought")
			after = strings.TrimPrefix(after, "\r\n")
			after = strings.TrimPrefix(after, "\n")
			after = strings.TrimPrefix(after, " ")
			p.stage = stagePlainThought
			p.plainParaConfirmed = true
			p.plainBuf = strings.ReplaceAll(after, "\r\n", "\n")
		} else {
			p.stage = stageTagStream
		}
	}
	if p.stage == stagePlainThought {
		if len(p.buf) > 0 {
			p.plainBuf += strings.ReplaceAll(p.buf, "\r\n", "\n")
			p.buf = ""
		}
		p.drainPlainThought(true)
	}
	if len(p.buf) > 0 {
		if p.inThink {
			p.FeedThinking(p.buf)
		} else {
			p.emitContent(p.buf)
		}
		p.buf = ""
	}
}

// Result returns the finalized content and thinking text.
func (p *ThinkStreamParser) Result() (string, string) {
	p.Flush()
	return p.content.String(), p.thinking.String()
}
