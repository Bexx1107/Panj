package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestPanjUIAndAllAssets(t *testing.T) {
	srv := NewServer(0, "127.0.0.1", nil, nil)
	handler := srv.Routes()

	req := httptest.NewRequest(http.MethodGet, "/app/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /app/ returned %d, expected 200", rec.Code)
	}
	ct := rec.Header().Get("Content-Type")
	if !strings.Contains(ct, "text/html") {
		t.Fatalf("GET /app/ returned Content-Type %q, expected text/html", ct)
	}
	indexHTML := rec.Body.String()
	if !strings.Contains(indexHTML, "<title>Panj") {
		t.Fatalf("GET /app/ missing Panj HTML title")
	}

	extRefRe := regexp.MustCompile(`(?i)<(?:script[^>]+src|link[^>]+href)="https?://[^"]+"`)
	if ext := extRefRe.FindAllString(indexHTML, -1); len(ext) > 0 {
		t.Fatalf("expected 0 external CDN script/link tags in index.html, found: %v", ext)
	}

	assetRe := regexp.MustCompile(`(?:href|src)="((?:\./css|\./js|\.\./matte-material)/[^"]+)"`)
	matches := assetRe.FindAllStringSubmatch(indexHTML, -1)
	if len(matches) < 15 {
		t.Fatalf("expected >= 15 local CSS/JS links in index.html, got %d", len(matches))
	}

	seen := map[string]bool{}
	for _, m := range matches {
		rel := m[1]
		assetURL := "/app/" + strings.TrimPrefix(rel, "./")
		if strings.HasPrefix(rel, "../matte-material/") {
			assetURL = "/" + strings.TrimPrefix(rel, "../")
		}
		if seen[assetURL] {
			continue
		}
		seen[assetURL] = true

		req := httptest.NewRequest(http.MethodGet, assetURL, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d, expected 200", assetURL, rec.Code)
		}
		b, _ := io.ReadAll(rec.Result().Body)
		if len(b) == 0 {
			t.Fatalf("GET %s returned empty body", assetURL)
		}
		ct := rec.Header().Get("Content-Type")
		if strings.HasSuffix(assetURL, ".css") && !strings.Contains(ct, "text/css") {
			t.Fatalf("GET %s expected text/css Content-Type, got %q", assetURL, ct)
		}
		if strings.HasSuffix(assetURL, ".js") && !strings.Contains(ct, "javascript") {
			t.Fatalf("GET %s expected javascript Content-Type, got %q", assetURL, ct)
		}
	}
}
