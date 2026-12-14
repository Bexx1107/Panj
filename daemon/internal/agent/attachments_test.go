package agent

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestProcessImages_AcceptsDataURLAndSkipsEmpty(t *testing.T) {
	ws := t.TempDir()
	// 1x1 JPEG-like payload bytes for round-trip verification
	rawBytes := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46, 0x00, 0x01}
	b64 := base64.StdEncoding.EncodeToString(rawBytes)

	prompt, llmImgs, previews := processImages(ws, []map[string]any{
		{
			"name":     "photo.jpg",
			"data_url": "data:image/jpeg;base64," + b64,
		},
		{
			"name":     "broken.png",
			"data_url": "",
		},
	})

	if len(llmImgs) != 1 || len(previews) != 1 {
		t.Fatalf("expected 1 valid image and empty skipped, got llm=%d previews=%d", len(llmImgs), len(previews))
	}
	if llmImgs[0].MimeType != "image/jpeg" {
		t.Errorf("expected MimeType image/jpeg from data_url header, got %q", llmImgs[0].MimeType)
	}
	if llmImgs[0].Data != b64 {
		t.Errorf("expected raw base64 data without data: prefix, got %q", llmImgs[0].Data)
	}
	if !strings.Contains(prompt, "photo.jpg") {
		t.Errorf("expected saved image summary in prompt, got %q", prompt)
	}
}
