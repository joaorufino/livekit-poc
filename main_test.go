package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHomePage(t *testing.T) {
	// Create a request to pass to our handler
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Create a ResponseRecorder to record the response
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleHome)

	// Our handlers satisfy http.Handler, so we can call their ServeHTTP method
	// directly and pass in our Request and ResponseRecorder
	handler.ServeHTTP(rr, req)

	// Check the status code is what we expect
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	// Check the response body is not empty
	if rr.Body.String() == "" {
		t.Error("handler returned empty body")
	}
}

func TestRoomJoinEndpoint(t *testing.T) {
	// Test the room join endpoint
	req, err := http.NewRequest("POST", "/room/join", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleRoom)

	handler.ServeHTTP(rr, req)

	// Should return 404 for invalid room path
	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusNotFound)
	}
}

func TestTokenEndpoint(t *testing.T) {
	// Test the token endpoint
	req, err := http.NewRequest("GET", "/api/token", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleToken)

	handler.ServeHTTP(rr, req)

	// Should return 405 Method Not Allowed for GET
	if status := rr.Code; status != http.StatusMethodNotAllowed {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusMethodNotAllowed)
	}
}

func TestWebSocketEndpoints(t *testing.T) {
	// Test WebSocket endpoints
	endpoints := []string{"/ws/room", "/ws/chat"}

	for _, endpoint := range endpoints {
		req, err := http.NewRequest("GET", endpoint, nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handleWebSocket)

		handler.ServeHTTP(rr, req)

		// WebSocket endpoints should return 400 Bad Request when accessed via HTTP
		// because they expect a WebSocket upgrade
		if status := rr.Code; status != http.StatusBadRequest && status != http.StatusInternalServerError {
			t.Errorf("handler for %s returned wrong status code: got %v want 400 or 500",
				endpoint, status)
		}
	}
}
