// Package health probes local model servers and turns raw HTTP signals into
// short, plain-language Slovenian diagnostics with concrete fix instructions.
package health

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Severity levels used by Finding.Severity and Report.Status.
const (
	StatusOK    = "ok"
	StatusInfo  = "info"
	StatusWarn  = "warn"
	StatusError = "error"
)

// Stable diagnostic codes; safe to branch on from the UI or callers.
const (
	CodeHealthy             = "llamacpp_ok"
	CodeInvalidURL          = "llamacpp_invalid_url"
	CodeUnreachable         = "llamacpp_unreachable"
	CodeModelLoading        = "llamacpp_model_loading"
	CodeSlowResponse        = "llamacpp_slow_response"
	CodeHTTPError           = "llamacpp_http_error"
	CodeMissingMMProj       = "llamacpp_missing_mmproj"
	CodeContextTooSmall     = "llamacpp_context_too_small"
	CodeContextAboveTrain   = "llamacpp_context_above_train"
	CodeContextOverrideDiff = "llamacpp_context_override_mismatch"
	CodeModelMismatch       = "llamacpp_model_mismatch"
)

const (
	// DefaultBaseURL is the address llama.cpp listens on unless configured otherwise.
	DefaultBaseURL = "http://127.0.0.1:8080"
	// MinRecommendedContext is the smallest context window that fits Panj's system
	// prompt, tool definitions and a useful slice of conversation history.
	MinRecommendedContext = 8192
	// SuggestedContext is what we tell users to pass to "-c" when fixing a small context.
	SuggestedContext = 16384
	// DefaultProbeTimeout bounds a single HTTP probe so Settings never hangs.
	DefaultProbeTimeout = 5 * time.Second
	// DefaultModelFile and DefaultMMProjFile are example file names used in fix commands
	// when the user has not configured their own.
	DefaultModelFile  = "Cvetka-R1-27B-Q4_K_M.gguf"
	DefaultMMProjFile = "mmproj-Cvetka-R1-27B-f16.gguf"
)

// SlowResponseThreshold marks a probe slow enough to be worth mentioning.
// It is a variable so tests can lower it instead of waiting on slow hardware.
var SlowResponseThreshold = 2500 * time.Millisecond

// Finding is a single diagnostic result with a plain Slovenian explanation and fix.
type Finding struct {
	Code       string `json:"code"`
	Severity   string `json:"severity"`
	Title      string `json:"title"`
	Detail     string `json:"detail"`
	Fix        string `json:"fix,omitempty"`
	FixCommand string `json:"fix_command,omitempty"`
}

// Report is the complete llama.cpp / Cvetka health summary returned to the UI.
type Report struct {
	Status       string    `json:"status"`
	Provider     string    `json:"provider"`
	BaseURL      string    `json:"base_url"`
	Reachable    bool      `json:"reachable"`
	Model        string    `json:"model,omitempty"`
	ModelPath    string    `json:"model_path,omitempty"`
	ContextSize  int       `json:"context_size,omitempty"`
	TrainContext int       `json:"train_context,omitempty"`
	Vision       bool      `json:"vision"`
	ProbeMS      int64     `json:"probe_ms"`
	CheckedAt    string    `json:"checked_at"`
	Summary      string    `json:"summary"`
	Findings     []Finding `json:"findings"`
}

// LlamaCppOptions describes what to probe and what the user expects from the server.
type LlamaCppOptions struct {
	// BaseURL is the llama-server address, with or without a trailing /v1.
	BaseURL string
	// Model is the model configured in Panj settings (used for mismatch detection
	// and for building fix commands).
	Model string
	// MMProjPath is the projector file configured in Panj settings.
	MMProjPath string
	// VisionEnabled mirrors the "Slikovni vhod" settings toggle.
	VisionEnabled bool
	// OverrideContext is the manual context window override from settings (0 = automatic).
	OverrideContext int
	// Client overrides the HTTP client; used by tests.
	Client *http.Client
	// Now overrides the clock; used by tests.
	Now func() time.Time
}

type probeResult struct {
	Status  int
	Body    []byte
	Latency time.Duration
	Err     error
}

type llamaProps struct {
	ContextSize int
	Model       string
	ModelPath   string
	Vision      bool
}

type llamaModel struct {
	ID       string
	TrainCtx int
}

// CheckLlamaCpp probes a llama.cpp server and returns a diagnostic report.
// It never returns an error: every failure mode is reported as a Finding with
// plain Slovenian fix instructions so Settings can always render something useful.
func CheckLlamaCpp(ctx context.Context, opts LlamaCppOptions) Report {
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	if ctx == nil {
		ctx = context.Background()
	}

	base, urlErr := normalizeBaseURL(opts.BaseURL)
	rep := Report{
		Status:    StatusError,
		Provider:  "llamacpp",
		BaseURL:   base,
		CheckedAt: now().UTC().Format(time.RFC3339),
		Findings:  []Finding{},
	}
	if urlErr != nil {
		rep.BaseURL = strings.TrimSpace(opts.BaseURL)
		rep.Findings = append(rep.Findings, invalidURLFinding(opts.BaseURL, urlErr))
		rep.Status, rep.Summary = aggregate(rep.Findings)
		return rep
	}

	client := opts.Client
	if client == nil {
		client = &http.Client{Timeout: DefaultProbeTimeout}
	}

	healthRes := probeGET(ctx, client, base+"/health")
	rep.ProbeMS = healthRes.Latency.Milliseconds()

	if healthRes.Err != nil {
		rep.Findings = append(rep.Findings, unreachableFinding(base, opts, healthRes.Err))
		rep.Status, rep.Summary = aggregate(rep.Findings)
		return rep
	}

	if loading, msg := llamaLoading(healthRes.Status, healthRes.Body); loading {
		rep.Findings = append(rep.Findings, loadingFinding(msg))
		rep.Status, rep.Summary = aggregate(rep.Findings)
		return rep
	}

	// Older llama.cpp builds have no /health endpoint; fall back to /v1/models
	// before declaring the server broken.
	if healthRes.Status == http.StatusNotFound {
		if alt := probeGET(ctx, client, base+"/v1/models"); alt.Err == nil && alt.IsOK() {
			healthRes = alt
			rep.ProbeMS = alt.Latency.Milliseconds()
		}
	}

	if !healthRes.IsOK() {
		rep.Findings = append(rep.Findings, httpErrorFinding(base, healthRes))
		rep.Status, rep.Summary = aggregate(rep.Findings)
		return rep
	}
	rep.Reachable = true

	if healthRes.Latency > SlowResponseThreshold {
		rep.Findings = append(rep.Findings, slowFinding(healthRes.Latency))
	}

	props := probeProps(ctx, client, base)
	rep.ContextSize = props.ContextSize
	rep.ModelPath = props.ModelPath
	rep.Vision = props.Vision

	served := probeModels(ctx, client, base, opts.Model)
	if served.ID != "" {
		rep.Model = served.ID
	}
	rep.TrainContext = served.TrainCtx

	if opts.VisionEnabled && !rep.Vision {
		rep.Findings = append(rep.Findings, missingMMProjFinding(opts, rep, base))
	}

	rep.Findings = append(rep.Findings, contextFindings(opts, rep, base)...)

	if opts.Model != "" && rep.Model != "" && !modelsMatch(opts.Model, rep.Model) {
		rep.Findings = append(rep.Findings, modelMismatchFinding(opts.Model, rep.Model))
	}

	if len(rep.Findings) == 0 {
		rep.Findings = append(rep.Findings, healthyFinding(rep, base))
	}

	rep.Status, rep.Summary = aggregate(rep.Findings)
	return rep
}

// ---------------------------------------------------------------------------
// Probing helpers
// ---------------------------------------------------------------------------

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

func probeProps(ctx context.Context, client *http.Client, base string) llamaProps {
	var out llamaProps
	var raw struct {
		NCtx       int             `json:"n_ctx"`
		Model      string          `json:"model"`
		ModelPath  string          `json:"model_path"`
		Modalities map[string]bool `json:"modalities"`
		Default    struct {
			NCtx int `json:"n_ctx"`
		} `json:"default_generation_settings"`
	}
	if res := probeGET(ctx, client, base+"/props"); res.IsOK() && json.Unmarshal(res.Body, &raw) == nil {
		switch {
		case raw.Default.NCtx > 0:
			out.ContextSize = raw.Default.NCtx
		case raw.NCtx > 0:
			out.ContextSize = raw.NCtx
		}
		out.Model = strings.TrimSpace(raw.Model)
		out.ModelPath = strings.TrimSpace(raw.ModelPath)
		out.Vision = raw.Modalities["vision"]
	}
	if out.ContextSize == 0 {
		var slots []struct {
			NCtx int `json:"n_ctx"`
		}
		if res := probeGET(ctx, client, base+"/slots"); res.IsOK() && json.Unmarshal(res.Body, &slots) == nil {
			for _, s := range slots {
				if s.NCtx > 0 {
					out.ContextSize = s.NCtx
					break
				}
			}
		}
	}
	return out
}

func probeModels(ctx context.Context, client *http.Client, base, want string) llamaModel {
	var raw struct {
		Data []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Meta struct {
				NCtxTrain int `json:"n_ctx_train"`
			} `json:"meta"`
		} `json:"data"`
	}
	res := probeGET(ctx, client, base+"/v1/models")
	if !res.IsOK() || json.Unmarshal(res.Body, &raw) != nil {
		return llamaModel{}
	}
	pick := func(i int) llamaModel {
		m := raw.Data[i]
		id := strings.TrimSpace(m.ID)
		if id == "" {
			id = strings.TrimSpace(m.Name)
		}
		return llamaModel{ID: id, TrainCtx: m.Meta.NCtxTrain}
	}
	if want != "" {
		for i := range raw.Data {
			if modelsMatch(want, raw.Data[i].ID) {
				return pick(i)
			}
		}
	}
	if len(raw.Data) > 0 {
		return pick(0)
	}
	return llamaModel{}
}

func normalizeBaseURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		trimmed = DefaultBaseURL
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
		return "", errors.New("manjka naslov strežnika (npr. 127.0.0.1:8080)")
	}
	return strings.TrimSuffix(trimmed, "/v1"), nil
}

func llamaLoading(status int, body []byte) (bool, string) {
	if status != http.StatusServiceUnavailable && status != http.StatusTooManyRequests {
		return false, ""
	}
	msg := extractErrorMessage(body)
	haystack := strings.ToLower(msg + " " + string(body))
	if strings.Contains(haystack, "loading") {
		if msg == "" {
			msg = "Loading model"
		}
		return true, msg
	}
	return false, ""
}

func extractErrorMessage(body []byte) string {
	var payload struct {
		Error   any    `json:"error"`
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &payload) != nil {
		return ""
	}
	switch e := payload.Error.(type) {
	case string:
		return strings.TrimSpace(e)
	case map[string]any:
		if m, ok := e["message"].(string); ok {
			return strings.TrimSpace(m)
		}
	}
	return strings.TrimSpace(payload.Message)
}

func modelsMatch(a, b string) bool {
	a = strings.ToLower(strings.TrimSpace(a))
	b = strings.ToLower(strings.TrimSpace(b))
	if a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}
	return strings.Contains(a, b) || strings.Contains(b, a)
}

// ---------------------------------------------------------------------------
// Findings
// ---------------------------------------------------------------------------

func invalidURLFinding(raw string, err error) Finding {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		raw = "(prazen)"
	}
	return Finding{
		Code:     CodeInvalidURL,
		Severity: StatusError,
		Title:    "Naslov strežnika ni veljaven",
		Detail:   fmt.Sprintf("Naslova »%s« ni mogoče uporabiti: %s.", raw, err.Error()),
		Fix:      "V nastavitvah vpiši naslov v obliki http://127.0.0.1:8080 (brez presledkov in brez poti /v1).",
	}
}

func unreachableFinding(base string, opts LlamaCppOptions, err error) Finding {
	detail := fmt.Sprintf("Povezava na %s ni uspela: %s.", base, transportReason(err))
	return Finding{
		Code:       CodeUnreachable,
		Severity:   StatusError,
		Title:      "Strežnik llama.cpp ni dosegljiv",
		Detail:     detail,
		Fix:        "Preveri, ali je llama-server zagnan in ali je naslov v nastavitvah pravilen. Zaženi ga v terminalu:",
		FixCommand: serverCommand(opts, SuggestedContext, opts.VisionEnabled),
	}
}

func transportReason(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "čas odziva je potekel"
	}
	var netErr interface{ Timeout() bool }
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "čas odziva je potekel"
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "refused"), strings.Contains(msg, "actively refused"), strings.Contains(msg, "connectex"):
		return "povezava je bila zavrnjena (strežnik ne posluša)"
	case strings.Contains(msg, "no such host"), strings.Contains(msg, "name or service not known"):
		return "imena strežnika ni mogoče razrešiti"
	case strings.Contains(msg, "no route to host"), strings.Contains(msg, "network is unreachable"):
		return "do strežnika ni mogoče priti (omrežje)"
	}
	return err.Error()
}

func loadingFinding(msg string) Finding {
	return Finding{
		Code:     CodeModelLoading,
		Severity: StatusWarn,
		Title:    "Model se še nalaga",
		Detail:   fmt.Sprintf("Strežnik deluje, a modela še ni v pomnilniku (llama.cpp je vrnil »%s«). Ob zagonu 27B modela je to običajno.", msg),
		Fix:      "Počakaj, da se nalaganje konča, in nato znova preizkusi. Če nalaganje traja več minut, preveri, da imaš dovolj prostega pomnilnika (RAM in VRAM) in da je datoteka .gguf na lokalnem disku.",
	}
}

func slowFinding(latency time.Duration) Finding {
	return Finding{
		Code:     CodeSlowResponse,
		Severity: StatusWarn,
		Title:    "Strežnik se odziva počasi",
		Detail:   fmt.Sprintf("Preizkus je trajal %s, kar je več od pričakovanih %s. Model se morda še nalaga ali pa je računalnik preobremenjen.", formatSeconds(latency), formatSeconds(SlowResponseThreshold)),
		Fix:      "Zapri druge zahtevne programe in preizkusi znova. Če je model že naložen, poskusi z manjšim kontekstom (-c) ali z manj sloji na grafični kartici.",
	}
}

func httpErrorFinding(base string, res probeResult) Finding {
	snippet := strings.TrimSpace(string(res.Body))
	if len(snippet) > 160 {
		snippet = snippet[:160] + "…"
	}
	detail := fmt.Sprintf("Strežnik na %s je vrnil HTTP %d.", base, res.Status)
	if snippet != "" {
		detail += " Odgovor: " + snippet
	}
	return Finding{
		Code:     CodeHTTPError,
		Severity: StatusError,
		Title:    "Strežnik llama.cpp je vrnil napako",
		Detail:   detail,
		Fix:      "Poglej izpis v oknu, kjer teče llama-server. Pomaga ponoven zagon strežnika ali preverjanje, ali je datoteka .gguf nepoškodovana.",
	}
}

func missingMMProjFinding(opts LlamaCppOptions, rep Report, base string) Finding {
	mmproj := strings.TrimSpace(opts.MMProjPath)
	if mmproj == "" {
		mmproj = DefaultMMProjFile
	}
	return Finding{
		Code:       CodeMissingMMProj,
		Severity:   StatusWarn,
		Title:      "Manjka projektor za slike (mmproj)",
		Detail:     fmt.Sprintf("Slikovni vhod je vklopljen, a strežnik na %s ne poroča o podpori za slike. Brez projektorja (mmproj) Cvetka ne more brati slik, skeniranih dokumentov in računov.", base),
		Fix:        fmt.Sprintf("Ustavi llama-server in ga zaženi znova z zastavico --mmproj ter datoteko projektorja (npr. %s):", mmproj),
		FixCommand: serverCommandWithMMProj(opts, rep.ContextSize, mmproj),
	}
}

func contextFindings(opts LlamaCppOptions, rep Report, base string) []Finding {
	var out []Finding
	ctx := rep.ContextSize
	if ctx <= 0 {
		return out
	}

	if opts.OverrideContext > 0 && opts.OverrideContext != ctx {
		out = append(out, Finding{
			Code:       CodeContextOverrideDiff,
			Severity:   StatusWarn,
			Title:      "Ročno nastavljen kontekst se ne ujema s strežnikom",
			Detail:     fmt.Sprintf("V nastavitvah je ročno nastavljeno kontekstno okno %d žetonov, strežnik na %s pa jih ponuja %d.", opts.OverrideContext, base, ctx),
			Fix:        fmt.Sprintf("Odstrani ročno vrednost, da Panj uporabi dejanski kontekst strežnika (%d), ali znova zaženi strežnik z -c %d.", ctx, opts.OverrideContext),
			FixCommand: serverCommandWithContext(opts, rep, opts.OverrideContext),
		})
	}

	if ctx < MinRecommendedContext {
		out = append(out, Finding{
			Code:       CodeContextTooSmall,
			Severity:   StatusWarn,
			Title:      "Kontekstno okno je premajhno",
			Detail:     fmt.Sprintf("Strežnik ima nastavljen kontekst %d žetonov. Panj za sistemska navodila, orodja in pogovor potrebuje vsaj %d.", ctx, MinRecommendedContext),
			Fix:        fmt.Sprintf("Ustavi llama-server in ga zaženi znova z večjim kontekstom (-c %d):", SuggestedContext),
			FixCommand: serverCommandWithContext(opts, rep, SuggestedContext),
		})
	}

	if rep.TrainContext > 0 && ctx > rep.TrainContext {
		out = append(out, Finding{
			Code:       CodeContextAboveTrain,
			Severity:   StatusWarn,
			Title:      "Kontekst presega dolžino učenja modela",
			Detail:     fmt.Sprintf("Strežnik ima nastavljen kontekst %d žetonov, model pa je bil učen na %d. Odgovori bodo manj zanesljivi.", ctx, rep.TrainContext),
			Fix:        fmt.Sprintf("Zmanjšaj kontekst na %d žetonov in znova zaženi strežnik:", rep.TrainContext),
			FixCommand: serverCommandWithContext(opts, rep, rep.TrainContext),
		})
	}

	return out
}

func modelMismatchFinding(configured, served string) Finding {
	return Finding{
		Code:     CodeModelMismatch,
		Severity: StatusWarn,
		Title:    "Izbran je drug model",
		Detail:   fmt.Sprintf("V nastavitvah je izbran »%s«, strežnik pa ponuja »%s«.", configured, served),
		Fix:      fmt.Sprintf("V nastavitvah izberi »%s« na seznamu modelov ali pa zaženi strežnik z modelom, ki je izbran.", served),
	}
}

func healthyFinding(rep Report, base string) Finding {
	parts := []string{fmt.Sprintf("Strežnik na %s deluje.", base)}
	if rep.Model != "" {
		parts = append(parts, fmt.Sprintf("Model: %s.", rep.Model))
	}
	if rep.ContextSize > 0 {
		parts = append(parts, fmt.Sprintf("Kontekst: %d žetonov.", rep.ContextSize))
	}
	if rep.Vision {
		parts = append(parts, "Slikovni vhod je na voljo.")
	}
	return Finding{
		Code:     CodeHealthy,
		Severity: StatusOK,
		Title:    "Cvetka je pripravljena",
		Detail:   strings.Join(parts, " "),
	}
}

// ---------------------------------------------------------------------------
// Fix command helpers
// ---------------------------------------------------------------------------

func serverCommand(opts LlamaCppOptions, ctx int, withMMProj bool) string {
	mmproj := ""
	if withMMProj {
		mmproj = strings.TrimSpace(opts.MMProjPath)
		if mmproj == "" {
			mmproj = DefaultMMProjFile
		}
	}
	return buildCommand(opts.Model, mmproj, ctx)
}

func serverCommandWithMMProj(opts LlamaCppOptions, ctx int, mmproj string) string {
	return buildCommand(opts.Model, mmproj, ctx)
}

func serverCommandWithContext(opts LlamaCppOptions, rep Report, ctx int) string {
	mmproj := ""
	if opts.VisionEnabled {
		mmproj = strings.TrimSpace(opts.MMProjPath)
		if mmproj == "" && rep.Vision {
			mmproj = DefaultMMProjFile
		}
	}
	return buildCommand(modelForCommand(opts.Model, rep.ModelPath, rep.Model), mmproj, ctx)
}

func modelForCommand(configured, modelPath, served string) string {
	for _, candidate := range []string{configured, served, modelPath} {
		if strings.TrimSpace(candidate) != "" {
			return strings.TrimSpace(candidate)
		}
	}
	return DefaultModelFile
}

func buildCommand(model, mmproj string, ctx int) string {
	if strings.TrimSpace(model) == "" {
		model = DefaultModelFile
	}
	parts := []string{"llama-server", "-m", quoteArg(model)}
	if ctx > 0 {
		parts = append(parts, "-c", strconv.Itoa(ctx))
	}
	if strings.TrimSpace(mmproj) != "" {
		parts = append(parts, "--mmproj", quoteArg(mmproj))
	}
	return strings.Join(parts, " ")
}

func quoteArg(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return `""`
	}
	if strings.ContainsAny(s, " \t") {
		return `"` + s + `"`
	}
	return s
}

func formatSeconds(d time.Duration) string {
	return strconv.FormatFloat(d.Seconds(), 'f', 1, 64) + " s"
}

// ---------------------------------------------------------------------------
// Aggregation
// ---------------------------------------------------------------------------

// aggregate derives the overall status and a one-line Slovenian summary.
func aggregate(findings []Finding) (string, string) {
	status := StatusOK
	primary := ""
	notable := 0
	for _, f := range findings {
		switch f.Severity {
		case StatusError:
			status = StatusError
			if primary == "" {
				primary = f.Title
			}
			notable++
		case StatusWarn:
			if status != StatusError {
				status = StatusWarn
			}
			if primary == "" {
				primary = f.Title
			}
			notable++
		case StatusOK:
			if primary == "" && status == StatusOK {
				primary = f.Title
			}
		}
	}
	if primary == "" && len(findings) > 0 {
		primary = findings[0].Title
	}
	if primary == "" {
		primary = "Cvetka je pripravljena"
	}
	if notable > 1 {
		return status, fmt.Sprintf("%s (še %d)", primary, notable-1)
	}
	return status, primary
}
