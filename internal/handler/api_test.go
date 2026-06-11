package handler

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/furu04/openthewindow/internal/db"
	"github.com/furu04/openthewindow/internal/repository/sqlite"
	"github.com/furu04/openthewindow/internal/service"
)

func newDiscardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func newAPITestEngine(t *testing.T) (*gin.Engine, *sqlite.SettingsRepository) {
	t.Helper()

	conn, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := db.Migrate(conn); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	settingsRepo := sqlite.NewSettingsRepository(conn)
	dashboard := service.NewDashboardService(
		settingsRepo,
		sqlite.NewCategoryRepository(conn),
		sqlite.NewStudyRecordRepository(conn),
		sqlite.NewDailyNoteRepository(conn),
		time.UTC,
	)
	apiHandler := NewAPIHandler(dashboard, settingsRepo, newDiscardLogger())

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	api := engine.Group("/api/v1", apiHandler.Gate())
	api.GET("/profile", apiHandler.Profile)
	api.GET("/stats", apiHandler.Stats)
	api.GET("/timeline", apiHandler.Timeline)
	api.OPTIONS("/profile", func(*gin.Context) {})

	return engine, settingsRepo
}

func TestAPIProfileEnabled(t *testing.T) {
	engine, _ := newAPITestEngine(t)

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/profile", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	var got apiProfileResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v; body=%s", err, rec.Body.String())
	}
	if got.GeneratedAt == "" {
		t.Errorf("generated_at empty")
	}
	if got.Today.Date == "" {
		t.Errorf("today.date empty")
	}
}

func TestAPIDisabledReturns404(t *testing.T) {
	engine, settingsRepo := newAPITestEngine(t)

	s, err := settingsRepo.Get(context.Background())
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	s.APIEnabled = false
	if err := settingsRepo.Update(context.Background(), s); err != nil {
		t.Fatalf("update settings: %v", err)
	}

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/profile", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestAPICORS(t *testing.T) {
	cases := []struct {
		name     string
		allowed  string
		origin   string
		wantACAO string
	}{
		{"wildcard echoes star", "*", "https://a.example.com", "*"},
		{"exact match echoes origin", "https://a.example.com,https://b.example.com", "https://b.example.com", "https://b.example.com"},
		{"unlisted origin gets no header", "https://a.example.com", "https://evil.example.com", ""},
		{"empty allowlist gets no header", "", "https://a.example.com", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			engine, settingsRepo := newAPITestEngine(t)
			s, _ := settingsRepo.Get(context.Background())
			s.APIAllowedOrigins = tc.allowed
			if err := settingsRepo.Update(context.Background(), s); err != nil {
				t.Fatalf("update: %v", err)
			}

			req := httptest.NewRequest(http.MethodGet, "/api/v1/profile", nil)
			req.Header.Set("Origin", tc.origin)
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)

			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tc.wantACAO {
				t.Errorf("ACAO = %q, want %q", got, tc.wantACAO)
			}
		})
	}
}

func TestParseAllowedOrigins(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"empty is same-origin", "", "", false},
		{"wildcard alone", "*", "*", false},
		{"normalizes and joins", " https://a.example.com , http://b.example.com:3000 ", "https://a.example.com,http://b.example.com:3000", false},
		{"newline separated", "https://a.example.com\nhttps://b.example.com", "https://a.example.com,https://b.example.com", false},
		{"strips path", "https://a.example.com/foo", "", true},
		{"missing scheme", "a.example.com", "", true},
		{"wildcard mixed with origin rejected", "*,https://a.example.com", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseAllowedOrigins(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAPIPreflight(t *testing.T) {
	engine, settingsRepo := newAPITestEngine(t)
	s, _ := settingsRepo.Get(context.Background())
	s.APIAllowedOrigins = "*"
	_ = settingsRepo.Update(context.Background(), s)

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/profile", nil)
	req.Header.Set("Origin", "https://a.example.com")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("preflight ACAO = %q, want *", got)
	}
}
