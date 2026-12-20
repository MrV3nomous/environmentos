package httpapi

import (
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/MrV3nomous/environment-os/internal/app"
)

func TestHealthRequiresLoopbackHost(t *testing.T) {
	e, err := app.Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	h := (Server{Engine: e}).Handler()
	req := httptest.NewRequest("GET", "http://127.0.0.1/health", nil)
	req.Host = "127.0.0.1:47832"
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	bad := httptest.NewRequest("GET", "http://example.com/health", nil)
	bad.Host = "example.com:47832"
	badrr := httptest.NewRecorder()
	h.ServeHTTP(badrr, bad)
	if badrr.Code != 403 {
		t.Fatalf("expected 403, got %d", badrr.Code)
	}
}
