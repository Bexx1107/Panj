package api

import (
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func panjUIFS() fs.FS {
	if uiDir := findPanjUIDir(); uiDir != "" {
		return os.DirFS(uiDir)
	}
	return nil
}

func findPanjUIDir() string {
	candidates := []string{
		"ui",
		"../ui",
		"../../ui",
		"../../../ui",
	}

	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "ui"),
			filepath.Join(exeDir, "..", "ui"),
		)
	}

	for _, p := range candidates {
		idx := filepath.Join(p, "app", "index.html")
		if fi, err := os.Stat(idx); err == nil && !fi.IsDir() {
			if abs, err := filepath.Abs(p); err == nil {
				return abs
			}
			return p
		}
	}
	return ""
}

func (s *Server) serveStaticPrefix(prefix, defaultRel string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if defaultRel != "" && (clean == strings.TrimSuffix(prefix, "/") || clean == prefix) {
			clean = defaultRel
		}
		if !strings.HasPrefix(clean, prefix) || strings.Contains(clean, "..") {
			http.NotFound(w, r)
			return
		}
		uiFS := panjUIFS()
		if uiFS == nil {
			http.Error(w, "Panj UI statične datoteke niso najdene.", http.StatusNotFound)
			return
		}
		data, err := fs.ReadFile(uiFS, clean)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", getMimeType(clean, data))
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	})
}

func (s *Server) handlePanjUI() http.Handler {
	return s.serveStaticPrefix("app/", "app/index.html")
}

func (s *Server) handleMatteMaterial() http.Handler {
	return s.serveStaticPrefix("matte-material/", "")
}

func getMimeType(filePath string, data []byte) string {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".js", ".mjs":
		return "application/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".md", ".txt":
		return "text/plain; charset=utf-8"
	}
	if t := mime.TypeByExtension(ext); t != "" {
		return t
	}
	if len(data) > 0 {
		return http.DetectContentType(data)
	}
	return "application/octet-stream"
}
