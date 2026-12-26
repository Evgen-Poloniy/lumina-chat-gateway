package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewRouterServesSwaggerJSON(t *testing.T) {
	t.Parallel()

	router := NewRouter()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/swagger.json", nil)
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
	}

	var doc struct {
		Paths map[string]any `json:"paths"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode swagger document: %v", err)
	}

	if _, ok := doc.Paths["/api/v1/chats"]; !ok {
		t.Errorf("swagger document has no /api/v1/chats path: %v", doc.Paths)
	}
}

func TestNewRouterRedirectsDocsToSwaggerUI(t *testing.T) {
	t.Parallel()

	router := NewRouter()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/docs", nil)
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusFound)
	}

	if location := rec.Header().Get("Location"); location != "/swagger/index.html" {
		t.Errorf("got location %q, want %q", location, "/swagger/index.html")
	}
}
