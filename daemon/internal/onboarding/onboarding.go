// Package onboarding probes the local model servers a new Panj user is most
// likely to have running (llama.cpp, Ollama, LM Studio) and turns the results
// into a short first-run setup plan that ends straight in a working chat.
package onboarding

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"panj-daemon/internal/config"
	"panj-daemon/internal/health"
)

// Overall report status values.
const (
	// StatusReady means at least one local server offers a model to chat with.
	StatusReady = "ready"
	// StatusNeedsSetup means nothing can be chatted with yet, but the report
	// always carries a concrete next step and fix hints.
	StatusNeedsSetup = "needs_setup"
)

// Next-step hints; safe to branch on from the UI.
const (
	// StepChat: a local model is ready; the wizard can apply it and start chatting.
	StepChat = "chat"
	// StepStart: a server is reachable but has no usable model loaded yet.
	StepStart = "start"
	// StepInstall: no local server answered at all.
	StepInstall = "install"
)

// Local provider identifiers; they match the provider ids used in settings.
const (
	ProviderLlamaCpp = "llamacpp"
	ProviderOllama   = "ollama"
	ProviderLMStudio = "lmstudio"
)

// Default addresses of the local model servers and probe bounds.
const (
	DefaultLlamaCppURL  = "http://127.0.0.1:8080"
	DefaultOllamaURL    = "http://127.0.0.1:11434"
	DefaultLMStudioURL  = "http://127.0.0.1:1234"
	DefaultProbeTimeout = 2500 * time.Millisecond
)

// DefaultOllamaPull is the small starter model we suggest when Ollama runs but
// has nothing downloaded yet.
const DefaultOllamaPull = "llama3.2"

var providerLabels = map[string]string{
	ProviderLlamaCpp: "llama.cpp",
	ProviderOllama:   "Ollama",
	ProviderLMStudio: "LM Studio",
}

// Label returns the human-readable name of a local provider.
func Label(provider string) string {
	if label, ok := providerLabels[provider]; ok {
		return label
	}
	return provider
}

// Option describes one local backend the wizard can offer the user.
type Option struct {
	Provider   string   `json:"provider"`
	Label      string   `json:"label"`
	BaseURL    string   `json:"base_url"`
	Reachable  bool     `json:"reachable"`
	Ready      bool     `json:"ready"`
	Models     []string `json:"models"`
	Model      string   `json:"model,omitempty"`
	PresetID   string   `json:"preset_id,omitempty"`
	Issue      string   `json:"issue,omitempty"`
	Fix        string   `json:"fix,omitempty"`
	FixCommand string   `json:"fix_command,omitempty"`
	Notice     string   `json:"notice,omitempty"`
	ProbeMS    int64    `json:"probe_ms"`
}

// Recommendation is the local model Panj suggests for the first chat.
type Recommendation struct {
	Provider string `json:"provider"`
	Label    string `json:"label"`
	BaseURL  string `json:"base_url"`
	Model    string `json:"model"`
	PresetID string `json:"preset_id,omitempty"`
	Message  string `json:"message"`
}

// Report is the complete first-run probe result returned to the UI.
type Report struct {
	Status      string          `json:"status"`
	NextStep    string          `json:"next_step"`
	Summary     string          `json:"summary"`
	Detail      string          `json:"detail,omitempty"`
	CheckedAt   string          `json:"checked_at"`
	ProbeMS     int64           `json:"probe_ms"`
	Recommended *Recommendation `json:"recommended,omitempty"`
	Options     []Option        `json:"options"`
	// SavedProvider and SavedModel echo what Panj is currently configured to
	// use, so the wizard can tell a fresh install from an existing setup.
	SavedProvider string `json:"saved_provider,omitempty"`
	SavedModel    string `json:"saved_model,omitempty"`
	// Configured is true when the saved backend already answers and offers the
	// saved model; NeedsWizard is its inverse and tells the shell whether to
	// open the first-run wizard on startup.
	Configured  bool `json:"configured"`
	NeedsWizard bool `json:"needs_wizard"`
}

// Options describes what to probe and what the user already configured.
type Options struct {
	// LlamaCppURL, OllamaURL and LMStudioURL override the saved addresses.
	// Empty values fall back to the defaults.
	LlamaCppURL string
	OllamaURL   string
	LMStudioURL string
	// Prefer is the provider currently saved in Panj; when it is usable it is
	// recommended ahead of the default order.
	Prefer string
	// PreferModel is the model currently saved in Panj; together with Prefer it
	// decides whether the saved setup already works.
	PreferModel string
	// Client overrides the HTTP client; used by tests.
	Client *http.Client
	// Timeout bounds an individual probe. Zero falls back to DefaultProbeTimeout.
	Timeout time.Duration
	// Now overrides the clock; used by tests.
	Now func() time.Time
}

// Probe checks llama.cpp, Ollama and LM Studio concurrently and returns a
// report that always ends in a concrete next step. It never returns an error:
// unreachable servers and invalid URLs are reported as per-option issues with
// plain Slovenian fix instructions.
func Probe(ctx context.Context, opts Options) Report {
	if ctx == nil {
		ctx = context.Background()
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultProbeTimeout
	}
	client := opts.Client
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}

	started := now()
	targets := []struct{ provider, base string }{
		{ProviderLlamaCpp, firstNonEmpty(opts.LlamaCppURL, DefaultLlamaCppURL)},
		{ProviderOllama, firstNonEmpty(opts.OllamaURL, DefaultOllamaURL)},
		{ProviderLMStudio, firstNonEmpty(opts.LMStudioURL, DefaultLMStudioURL)},
	}

	results := make([]Option, len(targets))
	var wg sync.WaitGroup
	for i, target := range targets {
		wg.Add(1)
		go func(i int, provider, base string) {
			defer wg.Done()
			results[i] = probeProvider(ctx, client, provider, base)
		}(i, target.provider, target.base)
	}
	wg.Wait()

	rep := Report{
		Status:    StatusNeedsSetup,
		NextStep:  StepInstall,
		CheckedAt: started.UTC().Format(time.RFC3339),
		ProbeMS:   now().Sub(started).Milliseconds(),
		Options:   results,
	}
	rep.Recommended = recommend(results, opts.Prefer)
	applySavedState(&rep, opts.Prefer, opts.PreferModel)
	summarize(&rep)
	return rep
}

// applySavedState records whether the user's existing configuration already
// points at a working local model, so the shell can skip the wizard on
// subsequent launches.
func applySavedState(rep *Report, provider, model string) {
	rep.SavedProvider = strings.TrimSpace(provider)
	rep.SavedModel = strings.TrimSpace(model)
	rep.Configured = false
	norm, ok := normalizeProvider(provider)
	if ok {
		for _, o := range rep.Options {
			if o.Provider != norm || !o.Ready {
				continue
			}
			if rep.SavedModel == "" || optionOffersModel(o, rep.SavedModel) {
				rep.Configured = true
			}
			break
		}
	}
	rep.NeedsWizard = !rep.Configured
}

// optionOffersModel reports whether a probed backend lists the given model,
// matching Ollama's "name:latest" shorthand as well as exact names.
func optionOffersModel(opt Option, model string) bool {
	want := strings.ToLower(strings.TrimSpace(model))
	if want == "" {
		return false
	}
	short := strings.TrimSuffix(want, ":latest")
	if opt.PresetID != "" && strings.EqualFold(strings.TrimSpace(opt.Model), want) {
		return true
	}
	for _, name := range opt.Models {
		have := strings.ToLower(strings.TrimSpace(name))
		if have == want || strings.TrimSuffix(have, ":latest") == short {
			return true
		}
	}
	return false
}

// ApplySelection writes a chosen local backend into settings and applies the
// matching model preset when there is one. It does not persist anything; the
// caller saves the configuration and refreshes the harness afterwards.
func ApplySelection(s *config.Settings, provider, model, baseURL string) (string, error) {
	if s == nil {
		return "", errors.New("settings are not initialized")
	}
	norm, ok := normalizeProvider(provider)
	if !ok {
		return "", fmt.Errorf("unknown local provider: %s", strings.TrimSpace(provider))
	}
	model = strings.TrimSpace(model)
	if model == "" {
		return "", errors.New("model is required")
	}

	s.Provider = norm
	s.Model = model
	if base := strings.TrimSpace(baseURL); base != "" {
		switch norm {
		case ProviderLlamaCpp:
			s.LlamaCppBaseURL = base
		case ProviderOllama:
			s.OllamaBaseURL = base
		case ProviderLMStudio:
			s.LMStudioBaseURL = base
		}
	}

	presetID := ""
	if preset, ok := config.PresetForModel(model); ok {
		// A Micka preset carries a llama.cpp gguf profile; only apply it when the
		// chosen backend is actually llama.cpp so Ollama/LM Studio names survive.
		if preset.Provider == "" || strings.EqualFold(preset.Provider, norm) {
			if applied, err := config.ApplyModelPreset(s, preset.ID); err == nil {
				presetID = applied.ID
			}
		}
	}
	return presetID, nil
}

// ---------------------------------------------------------------------------
// Probing
// ---------------------------------------------------------------------------

func probeProvider(ctx context.Context, client *http.Client, provider, rawBase string) Option {
	start := time.Now()
	var opt Option
	switch provider {
	case ProviderLlamaCpp:
		opt = probeLlamaCpp(ctx, client, rawBase)
	case ProviderOllama:
		opt = probeOllama(ctx, client, rawBase)
	case ProviderLMStudio:
		opt = probeLMStudio(ctx, client, rawBase)
	default:
		opt = Option{Models: []string{}}
	}
	opt.Provider = provider
	opt.Label = Label(provider)
	opt.ProbeMS = time.Since(start).Milliseconds()
	if opt.Models == nil {
		opt.Models = []string{}
	}
	opt.PresetID = presetFor(provider, opt.Model)
	return opt
}

func probeLlamaCpp(ctx context.Context, client *http.Client, rawBase string) Option {
	base, err := normalizeLocalBase(rawBase, DefaultLlamaCppURL)
	opt := Option{Models: []string{}}
	if err != nil {
		opt.BaseURL = strings.TrimSpace(rawBase)
		opt.Issue = "Naslov strežnika llama.cpp ni veljaven."
		opt.Fix = "V nastavitvah popravi naslov (npr. " + DefaultLlamaCppURL + ")."
		return opt
	}

	report := health.CheckLlamaCpp(ctx, health.LlamaCppOptions{
		BaseURL:       base,
		VisionEnabled: true,
		Client:        client,
	})
	opt.BaseURL = report.BaseURL
	if opt.BaseURL == "" {
		opt.BaseURL = base
	}
	opt.Reachable = report.Reachable
	if report.Model != "" {
		opt.Models = []string{report.Model}
		opt.Model = report.Model
	}

	if !report.Reachable {
		// Unreachable, still loading, or an HTTP error: reuse the diagnostics
		// health already phrased for the Settings screen.
		if f := blockingFinding(report.Findings); f != nil {
			opt.Issue = f.Title
			opt.Fix = f.Fix
			opt.FixCommand = f.FixCommand
		}
		return opt
	}
	if opt.Model == "" {
		opt.Issue = "Strežnik llama.cpp teče, vendar ni sporočil naloženega modela."
		opt.Fix = "Zaženi llama-server z modelom (zastavica -m) in nato znova preveri."
		return opt
	}
	opt.Ready = true

	// Non-blocking advice (missing projector, small context) is surfaced as a
	// notice so the wizard can still send the user straight into chat.
	if f := advisoryFinding(report.Findings); f != nil {
		opt.Notice = f.Title
		if f.Fix != "" {
			opt.Notice += ": " + f.Fix
		}
	}
	return opt
}

func probeOllama(ctx context.Context, client *http.Client, rawBase string) Option {
	base, err := normalizeLocalBase(rawBase, DefaultOllamaURL)
	opt := Option{Models: []string{}}
	if err != nil {
		opt.BaseURL = strings.TrimSpace(rawBase)
		opt.Issue = "Naslov strežnika Ollama ni veljaven."
		opt.Fix = "V nastavitvah popravi naslov (npr. " + DefaultOllamaURL + ")."
		return opt
	}
	opt.BaseURL = base

	res := probeGET(ctx, client, base+"/api/tags")
	if res.Err != nil {
		opt.Issue = "Ollama se ne odziva."
		opt.Fix = "Zaženi Ollamo (v terminalu) in nato znova preveri:"
		opt.FixCommand = "ollama serve"
		return opt
	}
	if !res.IsOK() {
		opt.Issue = fmt.Sprintf("Ollama je vrnila HTTP %d.", res.Status)
		opt.Fix = "Preveri, ali je v nastavitvah pravi naslov Ollame."
		return opt
	}

	var payload struct {
		Models []struct {
			Name       string `json:"name"`
			Model      string `json:"model"`
			RemoteHost string `json:"remote_host"`
		} `json:"models"`
	}
	if err := json.Unmarshal(res.Body, &payload); err != nil {
		opt.Issue = "Ollama je vrnila neberljiv odgovor."
		opt.Fix = "Preveri, ali na tem naslovu res teče Ollama."
		return opt
	}

	opt.Reachable = true
	for _, m := range payload.Models {
		name := strings.TrimSpace(m.Name)
		if name == "" {
			name = strings.TrimSpace(m.Model)
		}
		if name == "" {
			continue
		}
		// Cloud models need an account and API key; the first-run wizard only
		// offers models that already run locally.
		if strings.Contains(strings.ToLower(name), ":cloud") || strings.TrimSpace(m.RemoteHost) != "" {
			continue
		}
		opt.Models = append(opt.Models, name)
	}

	opt.Model = pickChatModel(opt.Models)
	if opt.Model == "" {
		opt.Issue = "Ollama teče, vendar nima prenesenega modela."
		opt.Fix = "Prenesi manjši model in nato znova preveri:"
		opt.FixCommand = "ollama pull " + DefaultOllamaPull
		return opt
	}
	opt.Ready = true
	return opt
}

type lmStudioListing struct {
	models  []string
	loaded  map[string]bool
	reached bool
	status  int
	err     error
}

func (l lmStudioListing) pick() string {
	for _, name := range l.models {
		if l.loaded[strings.ToLower(name)] {
			return name
		}
	}
	if len(l.models) > 0 {
		return l.models[0]
	}
	return ""
}

func probeLMStudio(ctx context.Context, client *http.Client, rawBase string) Option {
	base, err := normalizeLocalBase(rawBase, DefaultLMStudioURL)
	opt := Option{Models: []string{}}
	if err != nil {
		opt.BaseURL = strings.TrimSpace(rawBase)
		opt.Issue = "Naslov strežnika LM Studio ni veljaven."
		opt.Fix = "V nastavitvah popravi naslov (npr. " + DefaultLMStudioURL + ")."
		return opt
	}
	opt.BaseURL = base

	listing := fetchLMStudio(ctx, client, base)
	if !listing.reached {
		opt.Issue = "LM Studio se ne odziva."
		opt.Fix = "Zaženi LM Studio in vklopi lokalni strežnik (Developer → Start Server), nato znova preveri."
		return opt
	}
	opt.Reachable = true
	opt.Models = listing.models
	opt.Model = listing.pick()
	if opt.Model == "" {
		opt.Issue = "LM Studio teče, vendar nima na voljo nobenega modela."
		opt.Fix = "V LM Studiu naloži model (zavihek Chat) in nato znova preveri."
		return opt
	}
	opt.Ready = true
	return opt
}

// fetchLMStudio reads LM Studio's OpenAI-compatible model list and, when
// available, its native list that reports which model is already loaded.
func fetchLMStudio(ctx context.Context, client *http.Client, base string) lmStudioListing {
	out := lmStudioListing{loaded: map[string]bool{}}

	v1 := probeGET(ctx, client, base+"/v1/models")
	v0 := probeGET(ctx, client, base+"/api/v0/models")
	out.err = v1.Err
	if v1.Err == nil {
		out.reached = true
		out.status = v1.Status
	}
	if v0.Err == nil {
		out.reached = true
		if out.status == 0 {
			out.status = v0.Status
		}
	}
	if !out.reached {
		return out
	}

	seen := map[string]bool{}
	add := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" || seen[strings.ToLower(name)] {
			return
		}
		seen[strings.ToLower(name)] = true
		out.models = append(out.models, name)
	}

	var loaded []string
	var unloaded []string
	if v1.IsOK() {
		var payload struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if json.Unmarshal(v1.Body, &payload) == nil {
			for _, m := range payload.Data {
				add(m.ID)
			}
		}
	}
	if v0.IsOK() {
		var payload struct {
			Data []struct {
				ID    string `json:"id"`
				State string `json:"state"`
			} `json:"data"`
		}
		if json.Unmarshal(v0.Body, &payload) == nil {
			for _, m := range payload.Data {
				name := strings.TrimSpace(m.ID)
				if name == "" {
					continue
				}
				if strings.EqualFold(strings.TrimSpace(m.State), "loaded") {
					out.loaded[strings.ToLower(name)] = true
					loaded = append(loaded, name)
				} else {
					unloaded = append(unloaded, name)
				}
			}
		}
	}

	// Put already-loaded models first so the recommendation points at a model
	// LM Studio can serve without another load step.
	if len(loaded) > 0 {
		ordered := make([]string, 0, len(out.models))
		seen = map[string]bool{}
		for _, name := range append(append([]string{}, loaded...), append(out.models, unloaded...)...) {
			key := strings.ToLower(strings.TrimSpace(name))
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			ordered = append(ordered, strings.TrimSpace(name))
		}
		out.models = ordered
	} else {
		for _, name := range unloaded {
			add(name)
		}
	}
	if out.models == nil {
		out.models = []string{}
	}
	return out
}

// ---------------------------------------------------------------------------
// Recommendation and summary
// ---------------------------------------------------------------------------

// providerRank orders local backends when the user has no preference yet:
// llama.cpp is Panj's default, Ollama is the most common alternative and
// LM Studio comes last.
func providerRank(provider string) int {
	switch provider {
	case ProviderLlamaCpp:
		return 0
	case ProviderOllama:
		return 1
	case ProviderLMStudio:
		return 2
	}
	return 3
}

func recommend(options []Option, prefer string) *Recommendation {
	var ready []Option
	for _, o := range options {
		if o.Ready {
			ready = append(ready, o)
		}
	}
	if len(ready) == 0 {
		return nil
	}

	pick := ready[0]
	for _, o := range ready[1:] {
		if providerRank(o.Provider) < providerRank(pick.Provider) {
			pick = o
		}
	}
	if norm, ok := normalizeProvider(prefer); ok {
		for _, o := range ready {
			if o.Provider == norm {
				pick = o
				break
			}
		}
	}

	return &Recommendation{
		Provider: pick.Provider,
		Label:    pick.Label,
		BaseURL:  pick.BaseURL,
		Model:    pick.Model,
		PresetID: pick.PresetID,
		Message:  fmt.Sprintf("%s je pripravljen z modelom %s.", pick.Label, pick.Model),
	}
}

func summarize(rep *Report) {
	if rec := rep.Recommended; rec != nil {
		rep.Status = StatusReady
		rep.NextStep = StepChat
		rep.Summary = fmt.Sprintf("%s je pripravljen (%s).", rec.Label, rec.Model)
		rep.Detail = "Klikni »Začni pogovor« in Panj bo takoj uporabil ta model."
		if rec.PresetID != "" {
			rep.Detail = "Klikni »Začni pogovor« — Panj bo uporabil ta model in zanj uveljavil pripravljeni profil."
		}
		return
	}

	for _, o := range rep.Options {
		if o.Reachable {
			rep.Status = StatusNeedsSetup
			rep.NextStep = StepStart
			rep.Summary = fmt.Sprintf("%s teče, vendar še ni pripravljen noben model.", o.Label)
			rep.Detail = "Poglej spodaj, kako pripraviš model, in nato klikni »Znova preveri«."
			return
		}
	}

	rep.Status = StatusNeedsSetup
	rep.NextStep = StepInstall
	rep.Summary = "Nobenega lokalnega strežnika modelov ni bilo mogoče najti."
	rep.Detail = "Zaženi llama.cpp, Ollama ali LM Studio in klikni »Znova preveri«. Lahko pa preskočiš in model nastaviš pozneje v nastavitvah."
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

type probeResult struct {
	Status  int
	Body    []byte
	Latency time.Duration
	Err     error
}

func (r probeResult) IsOK() bool { return r.Err == nil && r.Status >= 200 && r.Status < 300 }

func probeGET(ctx context.Context, client *http.Client, target string) probeResult {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return probeResult{Err: err}
	}
	start := time.Now()
	resp, err := client.Do(req)
	latency := time.Since(start)
	if err != nil {
		return probeResult{Latency: latency, Err: err}
	}
	defer resp.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if readErr != nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return probeResult{Latency: latency, Status: resp.StatusCode, Err: readErr}
	}
	return probeResult{Status: resp.StatusCode, Body: body, Latency: latency}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

// normalizeLocalBase trims the address, adds http:// when no scheme was given
// and drops a trailing /v1 or /api suffix so probe paths can be appended.
func normalizeLocalBase(raw, fallback string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		trimmed = fallback
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "http://" + trimmed
	}
	trimmed = strings.TrimRight(trimmed, "/")
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("naslova ni mogoče razčleniti: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("naslov se mora začeti z http:// ali https://")
	}
	if u.Host == "" {
		return "", errors.New("manjka naslov strežnika (npr. 127.0.0.1:11434)")
	}
	out := strings.TrimSuffix(trimmed, "/v1")
	out = strings.TrimSuffix(out, "/api")
	return strings.TrimRight(out, "/"), nil
}

func normalizeProvider(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "llamacpp", "llama.cpp", "llama_cpp", "llama-server", "llama_server":
		return ProviderLlamaCpp, true
	case "ollama":
		return ProviderOllama, true
	case "lmstudio", "lm-studio", "lm_studio":
		return ProviderLMStudio, true
	}
	return "", false
}

func presetFor(provider, model string) string {
	if strings.TrimSpace(model) == "" {
		return ""
	}
	preset, ok := config.PresetForModel(model)
	if !ok {
		return ""
	}
	if preset.Provider != "" && !strings.EqualFold(preset.Provider, provider) {
		return ""
	}
	return preset.ID
}

// embedHints marks model names that usually power embeddings instead of chat.
var embedHints = []string{"embed", "bge-", "minilm", "nomic-embed", "e5-small", "arctic-embed"}

// pickChatModel returns the first model that looks like a chat model, falling
// back to the first listed model when every name looks like an embedding.
func pickChatModel(models []string) string {
	for _, name := range models {
		lower := strings.ToLower(name)
		isEmbed := false
		for _, hint := range embedHints {
			if strings.Contains(lower, hint) {
				isEmbed = true
				break
			}
		}
		if !isEmbed {
			return name
		}
	}
	if len(models) > 0 {
		return models[0]
	}
	return ""
}

// blockingFinding returns the first error/warn finding that prevented a usable
// llama.cpp server; health already phrases these with Slovenian fix text.
func blockingFinding(findings []health.Finding) *health.Finding {
	for i := range findings {
		if findings[i].Severity == health.StatusError || findings[i].Severity == health.StatusWarn {
			return &findings[i]
		}
	}
	if len(findings) > 0 {
		return &findings[0]
	}
	return nil
}

// advisoryFinding returns the first non-blocking warning for a reachable server.
func advisoryFinding(findings []health.Finding) *health.Finding {
	for i := range findings {
		if findings[i].Severity == health.StatusWarn {
			return &findings[i]
		}
	}
	return nil
}
