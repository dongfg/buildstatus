package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlerRejectsGETRefresh(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/projects?refresh=true", nil)
	rec := httptest.NewRecorder()
	Handler(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandlerRequiresRefreshToken(t *testing.T) {
	t.Setenv("REFRESH_API_TOKEN", "expected-token")

	req := httptest.NewRequest(http.MethodPost, "/api/projects?platform=unknown", nil)
	rec := httptest.NewRecorder()
	Handler(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/projects?platform=unknown", nil)
	req.Header.Set("X-Refresh-Token", "wrong-token")
	rec = httptest.NewRecorder()
	Handler(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with wrong token, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/projects?platform=unknown", nil)
	req.Header.Set("X-Refresh-Token", "expected-token")
	rec = httptest.NewRecorder()
	Handler(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid token, got %d", rec.Code)
	}
}
