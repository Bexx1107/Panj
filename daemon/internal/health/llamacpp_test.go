package health

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeLlamaServer serves the subset of llama.cpp endpoints the probe reads.
type fakeLlama struct {
	healthStatus  int
	healthBody    any
	healthDelay   time.Duration
	props         any
	propsStatus   int
	slots         any
	models        any
	modelsStatus  int
	paths         []string
	healthContent string
}

func (f *fakeLlama) start(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.paths = append(f.paths, r.URL.Path)
		switch r.URL.Path {
		case "/health":
			if f.healthDelay > 0 {
				time.Sleep(f.healthDelay)
			}
			if f.healthContent != "" {
				status := f.healthStatus
				if status == 0 {
					status = http.StatusOK
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				_, _ = w.Write([]byte(f.healthContent))
				return
			}
			status := f.healthStatus
			if status == 0 {
				status = http.StatusOK
			}
			w.WriteHeader(status)
			writeBody(w, f.healthBody, map[string]any{"status": "ok"})
		case "/props":
			status := f.propsStatus
			if status != 0 {
				w.WriteHeader(status)
				return
			}
			writeBody(w, f.props, map[string]any{
				"n_ctx":                       24576,
				"modalities":                  map[string]bool{"vision": true},
				"default_generation_settings": map[string]any{"n_ctx": 24576},
			})
		case "/slots":
			writeBody(w, f.slots, []map[string]any{{"n_ctx": 12288}})
		case "/v1/models":
			status := f.modelsStatus
			if status != 0 {
				w.WriteHeader(status)
				return
			}
			writeBody(w, f.models, map[string]any{
				"data": []map[string]any{{
					"id":   "Cvetka-R1-27B-Q4_K_M.gguf",
					"meta": map[string]any{"n_ctx_train": 32768},
				}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func writeBody(w http.ResponseWriter, body any, fallback any) {
	if body == nil {
		body = fallback
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

func findingByCode(rep Report, code string) (Finding, bool) {
	for _, f := range rep.Findings {
		if f.Code == code {
			return f, true
		}
	}
	return Finding{}, false
}

func requireFinding(t *testing.T, rep Report, code, severity string) Finding {
	t.Helper()
	f, ok := findingByCode(rep, code)
	if !ok {
		t.Fatalf("expected finding %q, got findings: %+v", code, rep.Findings)
	}
	if f.Severity != severity {
		t.Errorf("finding %q severity = %q, want %q", code, f.Severity, severity)
	}
	if strings.TrimSpace(f.Title) == "" || strings.TrimSpace(f.Detail) == "" {
		t.Errorf("finding %q must carry a title and detail, got %+v", code, f)
	}
	return f
}

func requireNoFinding(t *testing.T, rep Report, code string) {
	t.Helper()
	if f, ok := findingByCode(rep, code); ok {
		t.Fatalf("did not expect finding %q, got %+v", code, f)
	}
}

func TestCheckLlamaCpp_UnreachableServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close() // nothing listens here anymore

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:       url,
		Model:         "Cvetka-R1-27B-Q4_K_M.gguf",
		VisionEnabled: true,
		Client:        &http.Client{Timeout: 2 * time.Second},
	})

	if rep.Status != StatusError {
		t.Errorf("status = %q, want %q", rep.Status, StatusError)
	}
	if rep.Reachable {
		t.Error("reachable must be false for a closed server")
	}
	f := requireFinding(t, rep, CodeUnreachable, StatusError)
	if !strings.Contains(f.Detail, url) {
		t.Errorf("detail should mention the probed address %q: %q", url, f.Detail)
	}
	if f.Fix == "" {
		t.Error("unreachable finding must include fix instructions")
	}
	if !strings.Contains(f.FixCommand, "llama-server") || !strings.Contains(f.FixCommand, "-m Cvetka-R1-27B-Q4_K_M.gguf") {
		t.Errorf("fix command should show how to start llama-server, got %q", f.FixCommand)
	}
	if !strings.Contains(f.FixCommand, "--mmproj") {
		t.Errorf("fix command should keep vision working when vision is enabled, got %q", f.FixCommand)
	}
	if rep.Summary == "" {
		t.Error("summary must not be empty")
	}
}

func TestCheckLlamaCpp_TimeoutIsReportedAsUnreachable(t *testing.T) {
	fake := &fakeLlama{healthDelay: 250 * time.Millisecond}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL: srv.URL,
		Client:  &http.Client{Timeout: 25 * time.Millisecond},
	})

	f := requireFinding(t, rep, CodeUnreachable, StatusError)
	if !strings.Contains(f.Detail, "čas odziva je potekel") {
		t.Errorf("expected timeout wording in detail, got %q", f.Detail)
	}
}

func TestCheckLlamaCpp_ModelStillLoading(t *testing.T) {
	fake := &fakeLlama{
		healthStatus:  http.StatusServiceUnavailable,
		healthContent: `{"error":{"code":503,"message":"Loading model","type":"unavailable_error"}}`,
	}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:       srv.URL,
		VisionEnabled: true,
	})

	if rep.Status != StatusWarn {
		t.Errorf("status = %q, want %q", rep.Status, StatusWarn)
	}
	if rep.Reachable {
		t.Error("a loading server must not be reported as reachable")
	}
	f := requireFinding(t, rep, CodeModelLoading, StatusWarn)
	if !strings.Contains(f.Detail, "Loading model") {
		t.Errorf("detail should quote the server message: %q", f.Detail)
	}
	if !strings.Contains(strings.ToLower(f.Fix), "počakaj") {
		t.Errorf("fix should tell the user to wait for the load, got %q", f.Fix)
	}
}

func TestCheckLlamaCpp_HealthyServerWithVision(t *testing.T) {
	fake := &fakeLlama{}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:       srv.URL,
		Model:         "Cvetka-R1-27B-Q4_K_M.gguf",
		VisionEnabled: true,
	})

	if rep.Status != StatusOK {
		t.Fatalf("status = %q, want %q (findings: %+v)", rep.Status, StatusOK, rep.Findings)
	}
	if !rep.Reachable {
		t.Error("reachable must be true for a healthy server")
	}
	if rep.ContextSize != 24576 {
		t.Errorf("context = %d, want 24576", rep.ContextSize)
	}
	if rep.TrainContext != 32768 {
		t.Errorf("train context = %d, want 32768", rep.TrainContext)
	}
	if rep.Model != "Cvetka-R1-27B-Q4_K_M.gguf" {
		t.Errorf("model = %q, want the served model id", rep.Model)
	}
	if !rep.Vision {
		t.Error("vision should report the server modality")
	}
	if rep.Summary == "" {
		t.Error("summary must not be empty")
	}
	f := requireFinding(t, rep, CodeHealthy, StatusOK)
	if f.Fix != "" {
		t.Errorf("healthy finding must not carry a fix, got %q", f.Fix)
	}
}

func TestCheckLlamaCpp_MissingMMProjForVision(t *testing.T) {
	fake := &fakeLlama{
		props: map[string]any{
			"n_ctx":                       24576,
			"modalities":                  map[string]bool{"vision": false},
			"default_generation_settings": map[string]any{"n_ctx": 24576},
		},
	}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:       srv.URL,
		Model:         "Cvetka-R1-27B-Q4_K_M.gguf",
		MMProjPath:    "mmproj-Cvetka-R1-27B-f16.gguf",
		VisionEnabled: true,
	})

	if rep.Status != StatusWarn {
		t.Errorf("status = %q, want %q", rep.Status, StatusWarn)
	}
	if rep.Vision {
		t.Error("vision must be false when the server has no projector")
	}
	f := requireFinding(t, rep, CodeMissingMMProj, StatusWarn)
	if !strings.Contains(f.FixCommand, "--mmproj mmproj-Cvetka-R1-27B-f16.gguf") {
		t.Errorf("fix command should pass --mmproj with the configured file, got %q", f.FixCommand)
	}
	if !strings.Contains(f.Detail, "mmproj") {
		t.Errorf("detail should explain the missing projector: %q", f.Detail)
	}
}

func TestCheckLlamaCpp_MissingMMProjFallsBackToDefaultFile(t *testing.T) {
	fake := &fakeLlama{
		props: map[string]any{
			"n_ctx":      24576,
			"modalities": map[string]bool{"vision": false},
		},
	}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:       srv.URL,
		VisionEnabled: true,
	})

	f := requireFinding(t, rep, CodeMissingMMProj, StatusWarn)
	if !strings.Contains(f.FixCommand, DefaultMMProjFile) {
		t.Errorf("fix command should use the default projector file, got %q", f.FixCommand)
	}
}

func TestCheckLlamaCpp_VisionDisabledSuppressesMMProjWarning(t *testing.T) {
	fake := &fakeLlama{
		props: map[string]any{
			"n_ctx":      24576,
			"modalities": map[string]bool{"vision": false},
		},
	}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:       srv.URL,
		VisionEnabled: false,
	})

	requireNoFinding(t, rep, CodeMissingMMProj)
	if rep.Status != StatusOK {
		t.Errorf("status = %q, want %q (findings: %+v)", rep.Status, StatusOK, rep.Findings)
	}
}

func TestCheckLlamaCpp_ContextTooSmall(t *testing.T) {
	fake := &fakeLlama{
		props: map[string]any{
			"n_ctx":      2048,
			"modalities": map[string]bool{"vision": true},
		},
	}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:       srv.URL,
		Model:         "Cvetka-R1-27B-Q4_K_M.gguf",
		VisionEnabled: true,
	})

	if rep.ContextSize != 2048 {
		t.Errorf("context = %d, want 2048", rep.ContextSize)
	}
	f := requireFinding(t, rep, CodeContextTooSmall, StatusWarn)
	if !strings.Contains(f.Detail, "2048") || !strings.Contains(f.Detail, "8192") {
		t.Errorf("detail should compare actual and minimum context: %q", f.Detail)
	}
	if !strings.Contains(f.FixCommand, "-c 16384") {
		t.Errorf("fix command should raise the context, got %q", f.FixCommand)
	}
}

func TestCheckLlamaCpp_ContextAboveTrain(t *testing.T) {
	fake := &fakeLlama{
		props: map[string]any{
			"n_ctx":      65536,
			"modalities": map[string]bool{"vision": true},
		},
		models: map[string]any{
			"data": []map[string]any{{
				"id":   "Cvetka-R1-27B-Q4_K_M.gguf",
				"meta": map[string]any{"n_ctx_train": 32768},
			}},
		},
	}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:       srv.URL,
		Model:         "Cvetka-R1-27B-Q4_K_M.gguf",
		VisionEnabled: true,
	})

	if rep.TrainContext != 32768 {
		t.Errorf("train context = %d, want 32768", rep.TrainContext)
	}
	f := requireFinding(t, rep, CodeContextAboveTrain, StatusWarn)
	if !strings.Contains(f.Detail, "65536") || !strings.Contains(f.Detail, "32768") {
		t.Errorf("detail should show both context sizes: %q", f.Detail)
	}
	if !strings.Contains(f.FixCommand, "-c 32768") {
		t.Errorf("fix command should lower the context to the trained size, got %q", f.FixCommand)
	}
}

func TestCheckLlamaCpp_ContextOverrideMismatch(t *testing.T) {
	fake := &fakeLlama{}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:         srv.URL,
		Model:           "Cvetka-R1-27B-Q4_K_M.gguf",
		VisionEnabled:   true,
		OverrideContext: 16384,
	})

	f := requireFinding(t, rep, CodeContextOverrideDiff, StatusWarn)
	if !strings.Contains(f.Detail, "16384") || !strings.Contains(f.Detail, "24576") {
		t.Errorf("detail should show override and live context: %q", f.Detail)
	}
	if !strings.Contains(f.Fix, "24576") {
		t.Errorf("fix should mention the real server context: %q", f.Fix)
	}
	requireNoFinding(t, rep, CodeContextTooSmall)
}

func TestCheckLlamaCpp_SlowResponse(t *testing.T) {
	original := SlowResponseThreshold
	SlowResponseThreshold = 10 * time.Millisecond
	t.Cleanup(func() { SlowResponseThreshold = original })

	fake := &fakeLlama{healthDelay: 30 * time.Millisecond}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:       srv.URL,
		VisionEnabled: true,
	})

	f := requireFinding(t, rep, CodeSlowResponse, StatusWarn)
	if !strings.Contains(f.Fix, "programe") {
		t.Errorf("fix should suggest closing heavy programs: %q", f.Fix)
	}
	if rep.Status != StatusWarn {
		t.Errorf("status = %q, want %q", rep.Status, StatusWarn)
	}
	if !rep.Reachable {
		t.Error("a slow but answering server is still reachable")
	}
}

func TestCheckLlamaCpp_ModelMismatch(t *testing.T) {
	fake := &fakeLlama{}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:       srv.URL,
		Model:         "DrugaCvetka-Q8.gguf",
		VisionEnabled: true,
	})

	f := requireFinding(t, rep, CodeModelMismatch, StatusWarn)
	if !strings.Contains(f.Detail, "DrugaCvetka-Q8.gguf") || !strings.Contains(f.Detail, "Cvetka-R1-27B-Q4_K_M.gguf") {
		t.Errorf("detail should name both models: %q", f.Detail)
	}
}

func TestCheckLlamaCpp_HTTPErrorIsDiagnosed(t *testing.T) {
	fake := &fakeLlama{
		healthStatus:  http.StatusInternalServerError,
		healthContent: `{"error":"failed to load model"}`,
	}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{BaseURL: srv.URL})

	if rep.Status != StatusError {
		t.Errorf("status = %q, want %q", rep.Status, StatusError)
	}
	f := requireFinding(t, rep, CodeHTTPError, StatusError)
	if !strings.Contains(f.Detail, "500") {
		t.Errorf("detail should include the HTTP status: %q", f.Detail)
	}
	if !strings.Contains(f.Detail, "failed to load model") {
		t.Errorf("detail should include the response snippet: %q", f.Detail)
	}
}

func TestCheckLlamaCpp_Health404FallsBackToModels(t *testing.T) {
	fake := &fakeLlama{healthStatus: http.StatusNotFound}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:       srv.URL,
		Model:         "Cvetka-R1-27B-Q4_K_M.gguf",
		VisionEnabled: true,
	})

	if !rep.Reachable {
		t.Fatalf("server without /health should still be reachable via /v1/models, findings: %+v", rep.Findings)
	}
	if rep.Status == StatusError {
		t.Errorf("status = %q, want ok/warn", rep.Status)
	}
	requireNoFinding(t, rep, CodeHTTPError)
	requireNoFinding(t, rep, CodeUnreachable)
}

func TestCheckLlamaCpp_SlotsFallbackForContext(t *testing.T) {
	fake := &fakeLlama{
		props: map[string]any{"modalities": map[string]bool{"vision": true}},
		slots: []map[string]any{{"n_ctx": 12288}},
	}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:       srv.URL,
		VisionEnabled: true,
	})

	if rep.ContextSize != 12288 {
		t.Errorf("context = %d, want 12288 from /slots", rep.ContextSize)
	}
	if rep.Status != StatusOK {
		t.Errorf("status = %q, want %q (findings: %+v)", rep.Status, StatusOK, rep.Findings)
	}
}

func TestCheckLlamaCpp_BaseURLWithV1SuffixProbesServerRoot(t *testing.T) {
	fake := &fakeLlama{}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:       srv.URL + "/v1/",
		Model:         "Cvetka-R1-27B-Q4_K_M.gguf",
		VisionEnabled: true,
	})

	if rep.BaseURL != srv.URL {
		t.Errorf("base_url = %q, want %q", rep.BaseURL, srv.URL)
	}
	if rep.Status != StatusOK {
		t.Fatalf("status = %q, want %q (findings: %+v)", rep.Status, StatusOK, rep.Findings)
	}
	for _, p := range fake.paths {
		if strings.HasPrefix(p, "/v1/health") || strings.HasPrefix(p, "/v1/props") {
			t.Errorf("probe hit %q; server-level endpoints must not be prefixed with /v1", p)
		}
	}
}

func TestCheckLlamaCpp_InvalidURLIsDiagnosed(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		wantIn  string
	}{
		{name: "unsupported scheme", baseURL: "ftp://127.0.0.1:8080", wantIn: "http://"},
		{name: "missing host", baseURL: "http://", wantIn: "strežnika"},
		{name: "control characters", baseURL: "http://127.0.0.1:8080/\x7f", wantIn: "razčleniti"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{BaseURL: tc.baseURL})
			if rep.Status != StatusError {
				t.Errorf("status = %q, want %q", rep.Status, StatusError)
			}
			if rep.Reachable {
				t.Error("an invalid URL can never be reachable")
			}
			f := requireFinding(t, rep, CodeInvalidURL, StatusError)
			if !strings.Contains(f.Detail, tc.wantIn) {
				t.Errorf("detail %q should contain %q", f.Detail, tc.wantIn)
			}
			if f.Fix == "" {
				t.Error("invalid URL finding must tell the user how to fix it")
			}
		})
	}
}

func TestCheckLlamaCpp_EmptyBaseURLUsesDefault(t *testing.T) {
	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL: "   ",
		Client:  &http.Client{Timeout: 50 * time.Millisecond},
	})
	if rep.BaseURL != DefaultBaseURL {
		t.Errorf("base_url = %q, want default %q", rep.BaseURL, DefaultBaseURL)
	}
	// Nothing is listening on the default port during tests, so we expect a
	// clean unreachable diagnosis rather than a panic or an invalid-URL finding.
	requireNoFinding(t, rep, CodeInvalidURL)
	if _, ok := findingByCode(rep, CodeUnreachable); !ok && rep.Status != StatusOK {
		t.Logf("default endpoint answered unexpectedly: %+v", rep.Findings)
	}
}

func TestCheckLlamaCpp_NilContextIsSafe(t *testing.T) {
	fake := &fakeLlama{}
	srv := fake.start(t)

	rep := CheckLlamaCpp(nil, LlamaCppOptions{BaseURL: srv.URL, VisionEnabled: true})
	if rep.Status != StatusOK {
		t.Errorf("status = %q, want %q (findings: %+v)", rep.Status, StatusOK, rep.Findings)
	}
}

func TestCheckLlamaCpp_MultipleProblemsAggregateSummary(t *testing.T) {
	fake := &fakeLlama{
		props: map[string]any{
			"n_ctx":      1024,
			"modalities": map[string]bool{"vision": false},
		},
	}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:         srv.URL,
		Model:           "Cvetka-R1-27B-Q4_K_M.gguf",
		VisionEnabled:   true,
		OverrideContext: 16384,
	})

	if got := len(rep.Findings); got < 3 {
		t.Fatalf("expected several findings, got %d: %+v", got, rep.Findings)
	}
	requireFinding(t, rep, CodeMissingMMProj, StatusWarn)
	requireFinding(t, rep, CodeContextTooSmall, StatusWarn)
	requireFinding(t, rep, CodeContextOverrideDiff, StatusWarn)
	if rep.Status != StatusWarn {
		t.Errorf("status = %q, want %q", rep.Status, StatusWarn)
	}
	if !strings.Contains(rep.Summary, "še ") {
		t.Errorf("summary should mention further findings, got %q", rep.Summary)
	}
}

func TestNormalizeBaseURL(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{in: "", want: DefaultBaseURL},
		{in: "   ", want: DefaultBaseURL},
		{in: "http://127.0.0.1:8080", want: "http://127.0.0.1:8080"},
		{in: "http://127.0.0.1:8080/", want: "http://127.0.0.1:8080"},
		{in: "http://127.0.0.1:8080/v1", want: "http://127.0.0.1:8080"},
		{in: "http://127.0.0.1:8080/v1/", want: "http://127.0.0.1:8080"},
		{in: "http://localhost:8080/v1", want: "http://localhost:8080"},
		{in: "https://sluzba.example/llama", want: "https://sluzba.example/llama"},
		{in: "127.0.0.1:8080", wantErr: true},
		{in: "ftp://127.0.0.1:8080", wantErr: true},
		{in: "http://", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			got, err := normalizeBaseURL(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("normalizeBaseURL(%q) = %q, want error", tc.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("normalizeBaseURL(%q) unexpected error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("normalizeBaseURL(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestModelsMatch(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{"Cvetka-R1-27B-Q4_K_M.gguf", "cvetka-r1-27b-q4_k_m.gguf", true},
		{"Cvetka-R1-27B-Q4_K_M.gguf", "Cvetka-R1-27B-Q4_K_M", true},
		{"Cvetka", "cvetka-r1-27b-q4_k_m.gguf", true},
		{"Cvetka-R1-27B-Q4_K_M.gguf", "Zofka-Q4.gguf", false},
		{"", "Cvetka", false},
		{"Cvetka", "", false},
	}
	for _, tc := range tests {
		if got := modelsMatch(tc.a, tc.b); got != tc.want {
			t.Errorf("modelsMatch(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestBuildCommand(t *testing.T) {
	tests := []struct {
		name   string
		model  string
		mmproj string
		ctx    int
		want   string
	}{
		{
			name:  "no mmproj",
			model: "Cvetka-R1-27B-Q4_K_M.gguf",
			ctx:   16384,
			want:  "llama-server -m Cvetka-R1-27B-Q4_K_M.gguf -c 16384",
		},
		{
			name:   "with mmproj",
			model:  "Cvetka-R1-27B-Q4_K_M.gguf",
			mmproj: "mmproj-Cvetka-R1-27B-f16.gguf",
			ctx:    16384,
			want:   "llama-server -m Cvetka-R1-27B-Q4_K_M.gguf -c 16384 --mmproj mmproj-Cvetka-R1-27B-f16.gguf",
		},
		{
			name:   "quotes paths with spaces",
			model:  "C:\\Moji modeli\\Cvetka R1.gguf",
			mmproj: "C:\\Moji modeli\\mmproj Cvetka.gguf",
			ctx:    32768,
			want:   `llama-server -m "C:\Moji modeli\Cvetka R1.gguf" -c 32768 --mmproj "C:\Moji modeli\mmproj Cvetka.gguf"`,
		},
		{
			name:  "defaults model when empty",
			model: "",
			ctx:   0,
			want:  "llama-server -m " + DefaultModelFile,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := buildCommand(tc.model, tc.mmproj, tc.ctx); got != tc.want {
				t.Errorf("buildCommand() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAggregate(t *testing.T) {
	tests := []struct {
		name       string
		findings   []Finding
		wantStatus string
		wantSum    string
	}{
		{
			name:       "healthy",
			findings:   []Finding{{Severity: StatusOK, Title: "Cvetka je pripravljena"}},
			wantStatus: StatusOK,
			wantSum:    "Cvetka je pripravljena",
		},
		{
			name: "warn beats ok",
			findings: []Finding{
				{Severity: StatusWarn, Title: "Strežnik se odziva počasi"},
				{Severity: StatusOK, Title: "Cvetka je pripravljena"},
			},
			wantStatus: StatusWarn,
			wantSum:    "Strežnik se odziva počasi",
		},
		{
			name: "error beats warn and counts the rest",
			findings: []Finding{
				{Severity: StatusWarn, Title: "Manjka projektor za slike (mmproj)"},
				{Severity: StatusError, Title: "Strežnik llama.cpp ni dosegljiv"},
				{Severity: StatusWarn, Title: "Kontekstno okno je premajhno"},
			},
			wantStatus: StatusError,
			wantSum:    "Manjka projektor za slike (mmproj) (še 2)",
		},
		{
			name:       "empty falls back to ready summary",
			findings:   nil,
			wantStatus: StatusOK,
			wantSum:    "Cvetka je pripravljena",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			status, summary := aggregate(tc.findings)
			if status != tc.wantStatus {
				t.Errorf("status = %q, want %q", status, tc.wantStatus)
			}
			if summary != tc.wantSum {
				t.Errorf("summary = %q, want %q", summary, tc.wantSum)
			}
		})
	}
}

func TestFindingJSONShape(t *testing.T) {
	fake := &fakeLlama{
		props: map[string]any{
			"n_ctx":      2048,
			"modalities": map[string]bool{"vision": false},
		},
	}
	srv := fake.start(t)

	rep := CheckLlamaCpp(context.Background(), LlamaCppOptions{
		BaseURL:       srv.URL,
		Model:         "Cvetka-R1-27B-Q4_K_M.gguf",
		VisionEnabled: true,
	})

	raw, err := json.Marshal(rep)
	if err != nil {
		t.Fatalf("report must marshal to JSON: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("report JSON must decode: %v", err)
	}
	for _, key := range []string{"status", "provider", "base_url", "reachable", "vision", "probe_ms", "checked_at", "summary", "findings"} {
		if _, ok := decoded[key]; !ok {
			t.Errorf("report JSON is missing key %q", key)
		}
	}
	findings, ok := decoded["findings"].([]any)
	if !ok || len(findings) == 0 {
		t.Fatalf("findings must be a non-empty array, got %#v", decoded["findings"])
	}
	first, _ := findings[0].(map[string]any)
	for _, key := range []string{"code", "severity", "title", "detail"} {
		if _, ok := first[key]; !ok {
			t.Errorf("finding JSON is missing key %q: %#v", key, first)
		}
	}
}
