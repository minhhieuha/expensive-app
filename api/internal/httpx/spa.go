package httpx

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// RegisterSPA serves static files from staticDir and falls back to index.html
// for client-side Angular routes. Requests starting with /api/ always return 404 JSON.
func RegisterSPA(mux *http.ServeMux, staticDir string) {
	if staticDir == "" {
		return
	}
	info, err := os.Stat(staticDir)
	if err != nil || !info.IsDir() {
		return
	}

	absDir, err := filepath.Abs(staticDir)
	if err != nil {
		return
	}
	indexFile := filepath.Join(absDir, "index.html")

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api" {
			WriteError(w, http.StatusNotFound, "not_found", "Không tìm thấy endpoint", nil)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Phương thức không được hỗ trợ", nil)
			return
		}

		cleanPath := path.Clean("/" + r.URL.Path)
		relPath := strings.TrimPrefix(cleanPath, "/")
		targetPath := filepath.Join(absDir, filepath.FromSlash(relPath))

		// Đảm bảo không thoát khỏi absDir
		if !strings.HasPrefix(targetPath, absDir) {
			WriteError(w, http.StatusNotFound, "not_found", "Không tìm thấy tệp", nil)
			return
		}

		if stat, err := os.Stat(targetPath); err == nil && !stat.IsDir() {
			http.ServeFile(w, r, targetPath)
			return
		}

		if _, err := os.Stat(indexFile); err == nil {
			http.ServeFile(w, r, indexFile)
			return
		}

		WriteError(w, http.StatusNotFound, "not_found", "Không tìm thấy trang", nil)
	})
}