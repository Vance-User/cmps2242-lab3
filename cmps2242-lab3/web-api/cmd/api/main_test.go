package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlers(t *testing.T) {
	tests := []struct {
		name           string
		handler        http.HandlerFunc
		path           string
		expectedStatus int
		expectedBody   string
	}{
		{"Home Handler", homeHandler, "/", http.StatusOK, "Welcome to the Shapes API"},
		{"Health Handler", healthHandler, "/health", http.StatusOK, "Server is running"},
		{"About Handler", aboutHandler, "/about", http.StatusOK, "Vance"},
		{"Time Handler", timeHandler, "/time", http.StatusOK, ""}, // check non-empty
		{"Greeting Handler", greetingHandler, "/greeting", http.StatusOK, "Hello from Vance!"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			rr := httptest.NewRecorder()

			tt.handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Fatalf("got status %v, want %v", rr.Code, tt.expectedStatus)
			}

			body := rr.Body.String()

			if tt.name == "Time Handler" {
				if strings.TrimSpace(body) == "" {
					t.Fatalf("expected non-empty time response, got empty")
				}
				return
			}

			if !strings.Contains(body, tt.expectedBody) {
				t.Fatalf("expected body to contain %q, got %q", tt.expectedBody, body)
			}
		})
	}
}
