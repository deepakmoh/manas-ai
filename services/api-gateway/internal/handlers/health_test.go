package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {

	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w := httptest.NewRecorder()
	HealthHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("HealthHandler() status = %v, want %v", w.Code, http.StatusOK)
	}

	var response HealthResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.Status != "ok" {
		t.Fatalf("HealthHandler() status field = %q, want %q", response.Status, "ok")
	}

	if response.Service != "manas-api-gateway" {
		t.Fatalf("HealthHandler() service field = %q, want %q", response.Service, "manas-api-gateway")
	}

}

func TestHealthHandlerMethodNotAllowed(t *testing.T) {

	req, err := http.NewRequest(http.MethodPost, "/health", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w := httptest.NewRecorder()
	HealthHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("HealthHandler() status = %v, want %v", w.Code, http.StatusMethodNotAllowed)
	}

}

func TestHealthHandlerHTTPMethods(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		wantStatus int
	}{
		{
			name:       "GET returns 200 OK",
			method:     http.MethodGet,
			wantStatus: http.StatusOK,
		},
		{
			name:       "POST returns 405 Method Not Allowed",
			method:     http.MethodPost,
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:       "PUT returns 405 Method Not Allowed",
			method:     http.MethodPut,
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:       "DELETE returns 405 Method Not Allowed",
			method:     http.MethodDelete,
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:       "PATCH returns 405 Method Not Allowed",
			method:     http.MethodPatch,
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, "/health", nil)
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}

			w := httptest.NewRecorder()
			HealthHandler(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("HealthHandler(%s) status = %v, want %v", tt.method, w.Code, tt.wantStatus)
			}
		})
	}
}
