package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"panj-daemon/internal/health"
)

// fakeLlamaCpp is a minimal stand-in for the local llama.cpp server.
type fakeLlamaCpp struct {
	healthStatus int
	healthBody   string
	props        string
}

func (f *fakeLlamaCpp) start(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		status := f.healthStatus
		body := f.healthBody
		if status == 0 {
			status = http.StatusOK
		}
		if body == "" {
			body = `{"status":"ok"}`
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})
	mux.HandleFunc("/props", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if f.props == "" {
			_, _ = w.Write([]byte(`{"model_path":"/models/Cvetka-R1-27B-Q4_K_M.gguf","n_ctx":24576,"modalities":{"vision":true,"audio":false},"default_generation_settings":{"n_ctx":24576}}`))
			return
		}
		_, _ = w.Write([]byte(f.props))
	})
	mux.HandleFunc("/slots", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":0,"n_ctx":24576}]`))
	})
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"Cvetka-R1-27B-Q4_K_M.gguf","meta":{"n_ctx_train":32768}}]}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func decodeHealthReport(t *testing.T, rec *httptest.ResponseRecorder) health.Report {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d (body: %s)", rec.Code, rec.Body.String())
	}
	var report health.Report
	if err := json.Unmarshal(rec.Body.Bytes(), &report); err != nil {
		t.Fatalf("failed decoding health report %q: %v", rec.Body.String(), err)
	}
	if report.CheckedAt == "" {
		t.Errorf("expected checked_at to be populated, body: %s", rec.Body.String())
	}
	return report
}

func findFinding(report health.Report, code string) *health.Finding {
	for i := range report.Findings {
		if report.Findings[i].Code == code {
			return &report.Findings[i]
		}
	}
	return nil
}

func TestLlamaHealth_GETHealthyServer(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	fake := (&fakeLlamaCpp{}).start(t)
	handler := srv.Routes()

	req := httptest.NewRequest(http.MethodGet, "/api/panj/llama-health?base_url="+fake.URL, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	report := decodeHealthReport(t, rec)
	if report.Status != health.StatusOK {
		t.Errorf("expected status %q, got %q (findings: %+v)", health.StatusOK, report.Status, report.Findings)
	}
	if !report.Reachable {
		t.Errorf("expected reachable server, got %+v", report)
	}
	if report.ContextSize != 24576 {
		t.Errorf("expected context_size 24576, got %d", report.ContextSize)
	}
	if !report.Vision {
		t.Errorf("expected vision true from /props modalities, got %+v", report)
	}
	if report.BaseURL != fake.URL {
		t.Errorf("expected base_url %q, got %q", fake.URL, report.BaseURL)
	}
	if f := findFinding(report, health.CodeHealthy); f == nil {
		t.Errorf("expected %s finding, got %+v", health.CodeHealthy, report.Findings)
	}
}

func TestLlamaHealth_GETUnreachableServerStillReturnsReport(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	dead := httptest.NewServer(http.NewServeMux())
	deadURL := dead.URL
	dead.Close()

	req := httptest.NewRequest(http.MethodGet, "/api/panj/llama-health?base_url="+deadURL+"&vision=false", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)

	report := decodeHealthReport(t, rec)
	if report.Status != health.StatusError {
		t.Errorf("expected status %q, got %q", health.StatusError, report.Status)
	}
	if report.Reachable {
		t.Errorf("expected reachable false for a closed port, got %+v", report)
	}
	f := findFinding(report, health.CodeUnreachable)
	if f == nil {
		t.Fatalf("expected %s finding, got %+v", health.CodeUnreachable, report.Findings)
	}
	if strings.TrimSpace(f.Fix) == "" {
		t.Errorf("expected a Slovenian fix instruction, got %+v", f)
	}
	if !strings.Contains(f.FixCommand, "llama-server") {
		t.Errorf("expected fix_command to mention llama-server, got %q", f.FixCommand)
	}
}

func TestLlamaHealth_PostBodyDrivesDiagnosis(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	// Vision enabled by the client, but the server reports no vision projector.
	fake := (&fakeLlamaCpp{
		props: `{"model_path":"/models/Cvetka-R1-27B-Q4_K_M.gguf","n_ctx":4096,"modalities":{"vision":false},"default_generation_settings":{"n_ctx":4096}}`,
	}).start(t)

	body := `{"base_url":"` + fake.URL + `","model":"Cvetka-R1-27B-Q4_K_M.gguf","mmproj":"mmproj-Cvetka-R1-27B-f16.gguf","vision":true,"context_window_override":16384}`
	req := httptest.NewRequest(http.MethodPost, "/api/panj/llama-health", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)

	report := decodeHealthReport(t, rec)

	f := findFinding(report, health.CodeMissingMMProj)
	if f == nil {
		t.Fatalf("expected %s finding, got %+v", health.CodeMissingMMProj, report.Findings)
	}
	if f.Severity != health.StatusWarn {
		t.Errorf("expected warn severity for missing mmproj, got %q", f.Severity)
	}
	if !strings.Contains(f.FixCommand, "mmproj-Cvetka-R1-27B-f16.gguf") {
		t.Errorf("expected requested mmproj file in fix_command, got %q", f.FixCommand)
	}
	if findFinding(report, health.CodeContextTooSmall) == nil {
		t.Errorf("expected %s finding for n_ctx 4096, got %+v", health.CodeContextTooSmall, report.Findings)
	}
	if findFinding(report, health.CodeContextOverrideDiff) == nil {
		t.Errorf("expected %s finding for override 16384 vs n_ctx 4096, got %+v", health.CodeContextOverrideDiff, report.Findings)
	}
	if report.Status != health.StatusWarn {
		t.Errorf("expected overall warn status, got %q (%+v)", report.Status, report.Findings)
	}
}

func TestLlamaHealth_PostEmptyBodyFallsBackToSettingsAndSkipsPinAuth(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	fake := (&fakeLlamaCpp{}).start(t)
	srv.Settings.LlamaCppBaseURL = fake.URL
	srv.Settings.Provider = "llamacpp"
	srv.Settings.Model = "Cvetka-R1-27B-Q4_K_M.gguf"
	srv.Settings.EnablePinAuth = true
	srv.Settings.MobilePin = "1234"

	req := httptest.NewRequest(http.MethodPost, "/api/panj/llama-health", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	srv.corsMiddleware(srv.authMiddleware(srv.Routes())).ServeHTTP(rec, req)

	report := decodeHealthReport(t, rec)
	if rec.Code == http.StatusUnauthorized {
		t.Fatalf("expected llama-health to be exempt from PIN auth, got 401")
	}
	if report.BaseURL != fake.URL {
		t.Errorf("expected base_url from settings %q, got %q", fake.URL, report.BaseURL)
	}
	if report.Model != "Cvetka-R1-27B-Q4_K_M.gguf" {
		t.Errorf("expected model from settings, got %q", report.Model)
	}
	// Cvetka reads images by default, so an omitted vision flag enables the mmproj check.
	if !report.Vision {
		t.Errorf("expected vision default to be true, got %+v", report)
	}
}

func TestLlamaHealth_GETNonPositiveOverrideFallsBackToSettings(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	fake := (&fakeLlamaCpp{}).start(t)
	srv.Settings.ContextWindowOverride = 24576

	req := httptest.NewRequest(http.MethodGet, "/api/panj/llama-health?base_url="+fake.URL, nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)

	report := decodeHealthReport(t, rec)
	if findFinding(report, health.CodeContextOverrideDiff) != nil {
		t.Errorf("expected settings override 24576 to match n_ctx 24576, got %+v", report.Findings)
	}
	if report.Status != health.StatusOK {
		t.Errorf("expected ok status, got %q (%+v)", report.Status, report.Findings)
	}
}

func TestLlamaHealth_PostMalformedBodyReturnsStructuredError(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	req := httptest.NewRequest(http.MethodPost, "/api/panj/llama-health", strings.NewReader(`{"base_url":`))
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)

	assertStructuredError(t, rec, http.StatusBadRequest, ErrCodeInvalidJSON)
}

func TestLlamaHealth_LoadingModelIsReported(t *testing.T) {
	srv, tempDir := setupTestServer(t)
	defer os.RemoveAll(tempDir)

	fake := (&fakeLlamaCpp{
		healthStatus: http.StatusServiceUnavailable,
		healthBody:   `{"error":{"message":"Loading model","type":"unavailable_error","code":503}}`,
	}).start(t)

	req := httptest.NewRequest(http.MethodGet, "/api/panj/llama-health?base_url="+fake.URL, nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)

	report := decodeHealthReport(t, rec)
	if report.Status != health.StatusWarn {
		t.Errorf("expected warn status while loading, got %q (%+v)", report.Status, report.Findings)
	}
	if report.Reachable {
		t.Errorf("expected reachable false while the model is still loading, got %+v", report)
	}
	f := findFinding(report, health.CodeModelLoading)
	if f == nil {
		t.Fatalf("expected %s finding, got %+v", health.CodeModelLoading, report.Findings)
	}
	if strings.TrimSpace(f.Fix) == "" {
		t.Errorf("expected a Slovenian fix instruction, got %+v", f)
	}
}
