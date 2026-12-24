package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sarvieka/changelog-writer-from-git/backend/internal/service"
	"github.com/sarvieka/changelog-writer-from-git/backend/internal/validation"
)

type testGenerator struct {
	content string
	err     error
	called  bool
}

func (g *testGenerator) Generate(_ context.Context, _ validation.Request) (string, error) {
	g.called = true
	return g.content, g.err
}

func TestHealthAndSuccessfulRequest(t *testing.T) {
	generator := &testGenerator{content: "# Changelog\n"}
	handler := NewHandler("http://localhost:5173", generator)

	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if health.Code != http.StatusOK || !strings.Contains(health.Body.String(), `"status":"ok"`) {
		t.Fatalf("health response = %d %s", health.Code, health.Body.String())
	}

	request := httptest.NewRequest(http.MethodPost, "/api/changelog", strings.NewReader(`{"repository_url":"https://github.com/example/repo","from":"v1","to":"HEAD","format":"markdown"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://localhost:5173")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatalf("successful response = %d headers=%v body=%s", response.Code, response.Header(), response.Body.String())
	}
	var payload responseBody
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil || payload.Format != "markdown" || payload.Content != generator.content {
		t.Fatalf("unexpected response payload %#v, error %v", payload, err)
	}
}

func TestRequestValidationAndBodyLimit(t *testing.T) {
	generator := &testGenerator{content: "ok"}
	handler := NewHandler("http://localhost:5173", generator)
	cases := []struct {
		name        string
		contentType string
		body        string
		status      int
	}{
		{name: "invalid JSON", contentType: "application/json", body: "{", status: http.StatusBadRequest},
		{name: "unknown property", contentType: "application/json", body: `{"repository_url":"https://github.com/a/b","from":"x","extra":true}`, status: http.StatusBadRequest},
		{name: "unsupported format", contentType: "application/json", body: `{"repository_url":"https://github.com/a/b","from":"x","format":"yaml"}`, status: http.StatusBadRequest},
		{name: "wrong content type", contentType: "text/plain", body: "{}", status: http.StatusUnsupportedMediaType},
		{name: "body too large", contentType: "application/json", body: `{"repository_url":"https://github.com/a/b","from":"x"}` + strings.Repeat(" ", maxRequestBytes), status: http.StatusRequestEntityTooLarge},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/changelog", strings.NewReader(tt.body))
			request.Header.Set("Content-Type", tt.contentType)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != tt.status {
				t.Fatalf("status = %d, want %d; body=%s", response.Code, tt.status, response.Body.String())
			}
		})
	}
	if generator.called {
		t.Fatal("generator called for invalid requests")
	}
}

func TestErrorStatusesAndCORS(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
	}{
		{name: "clone failure", err: service.ErrCloneFailed, status: http.StatusBadGateway},
		{name: "invalid range", err: service.ErrInvalidRange, status: http.StatusUnprocessableEntity},
		{name: "timeout", err: context.DeadlineExceeded, status: http.StatusGatewayTimeout},
		{name: "pipeline", err: errors.New("internal details"), status: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generator := &testGenerator{err: tt.err}
			handler := NewHandler("http://localhost:5173", generator)
			request := httptest.NewRequest(http.MethodPost, "/api/changelog", strings.NewReader(`{"repository_url":"https://github.com/a/b","from":"x"}`))
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != tt.status {
				t.Fatalf("status = %d, want %d; body=%s", response.Code, tt.status, response.Body.String())
			}
		})
	}

	request := httptest.NewRequest(http.MethodOptions, "/api/changelog", nil)
	request.Header.Set("Origin", "http://localhost:5173")
	response := httptest.NewRecorder()
	NewHandler("http://localhost:5173", &testGenerator{}).ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || response.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Fatalf("preflight response = %d headers=%v", response.Code, response.Header())
	}

	request = httptest.NewRequest(http.MethodGet, "/api/health", nil)
	request.Header.Set("Origin", "https://attacker.example")
	response = httptest.NewRecorder()
	NewHandler("http://localhost:5173", &testGenerator{}).ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("disallowed origin status = %d, want 403", response.Code)
	}
}

func TestValidateOrigin(t *testing.T) {
	for _, origin := range []string{"", "example.com", "https://example.com/path", "javascript:alert(1)", "http://localhost:5173,"} {
		if err := ValidateOrigin(origin); err == nil {
			t.Errorf("ValidateOrigin(%q) error = nil", origin)
		}
	}
	if err := ValidateOrigin("http://localhost:5173"); err != nil {
		t.Fatalf("ValidateOrigin() error = %v", err)
	}
	if err := ValidateOrigin("http://localhost:5173,http://127.0.0.1:5174"); err != nil {
		t.Fatalf("ValidateOrigin(list) error = %v", err)
	}
}
