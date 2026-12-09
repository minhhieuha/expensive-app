package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"expense-app/api/internal/httpx"
)

func TestRegisterSPA(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>SPA_INDEX</html>"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.js"), []byte("console.log('ok');"), 0644); err != nil {
		t.Fatal(err)
	}

	mux := httpx.SetupRoutes()
	httpx.RegisterSPA(mux, dir)

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
		wantAllow  string
	}{
		{
			name:       "serves_existing_static_file",
			method:     http.MethodGet,
			path:       "/app.js",
			wantStatus: http.StatusOK,
			wantBody:   "console.log('ok');",
		},
		{
			name:       "spa_fallback_for_angular_route",
			method:     http.MethodGet,
			path:       "/transactions/new",
			wantStatus: http.StatusOK,
			wantBody:   "SPA_INDEX",
		},
		{
			name:       "api_unknown_returns_404_json_not_index",
			method:     http.MethodGet,
			path:       "/api/unknown",
			wantStatus: http.StatusNotFound,
			wantBody:   `"code":"not_found"`,
		},
		{
			name:       "health_endpoint_still_works",
			method:     http.MethodGet,
			path:       "/api/health",
			wantStatus: http.StatusOK,
			wantBody:   `"status":"ok"`,
		},
		{
			name:       "health_method_mismatch_uses_api_response_instead_of_spa_fallback",
			method:     http.MethodPost,
			path:       "/api/health",
			wantStatus: http.StatusMethodNotAllowed,
			wantBody:   `"code":"method_not_allowed"`,
			wantAllow:  "GET, HEAD",
		},
		{
			name:       "unknown_api_post_remains_404",
			method:     http.MethodPost,
			path:       "/api/unknown",
			wantStatus: http.StatusNotFound,
			wantBody:   `"code":"not_found"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d (%s)", tc.wantStatus, rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Errorf("expected body to contain %q, got %q", tc.wantBody, rec.Body.String())
			}
			if tc.wantAllow != "" && rec.Header().Get("Allow") != tc.wantAllow {
				t.Errorf("expected Allow %q, got %q", tc.wantAllow, rec.Header().Get("Allow"))
			}
		})
	}
}
