package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServer_HandleHealth(t *testing.T) {
	server := &Server{mux: http.NewServeMux()}
	server.registerRoutes()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}

	var response map[string]string
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response["status"] != "ok" {
		t.Errorf("status = %s, want ok", response["status"])
	}
}

func TestServer_HandleReady(t *testing.T) {
	server := &Server{mux: http.NewServeMux()}
	server.registerRoutes()

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}

	var response map[string]string
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response["status"] != "ready" {
		t.Errorf("status = %s, want ready", response["status"])
	}
}

func TestServer_HandleLoginInvalidMethod(t *testing.T) {
	server := &Server{mux: http.NewServeMux()}
	server.registerRoutes()

	req := httptest.NewRequest(http.MethodGet, "/api/auth/login", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", w.Code, http.StatusMethodNotAllowed)
	}
}

func TestServer_HandleLoginInvalidJSON(t *testing.T) {
	t.Skip("Requires auth service mock")
}

func TestServer_HandleLoginSuccess(t *testing.T) {
	t.Skip("Requires auth service mock")
}

func TestServer_HandleLoginFailure(t *testing.T) {
	t.Skip("Requires auth service mock")
}

func TestServer_HandleLogoutWithoutAuth(t *testing.T) {
	t.Skip("Requires auth service mock")
}

func TestServer_HandleLogoutSuccess(t *testing.T) {
	t.Skip("Requires auth service mock")
}

func TestServer_RespondJSON(t *testing.T) {
	data := map[string]string{"key": "value"}
	w := httptest.NewRecorder()

	respondJSON(w, data, http.StatusOK)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %s, want application/json", contentType)
	}

	var response map[string]string
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response["key"] != "value" {
		t.Errorf("key = %s, want value", response["key"])
	}
}

func TestServer_RespondError(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()

	respondError(w, "test error", http.StatusBadRequest, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %s, want application/json", contentType)
	}

	var response struct {
		Error struct {
			Message   string `json:"message"`
			RequestID string `json:"request_id"`
		} `json:"error"`
	}
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Error.Message != "test error" {
		t.Errorf("message = %s, want test error", response.Error.Message)
	}
}
