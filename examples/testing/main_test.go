// Package main demonstrates testing with the httpc mock package.
package main

import (
	"net/http"
	"testing"

	"github.com/jnaneshd/httpc"
	"github.com/jnaneshd/httpc/mock"
)

// User represents a user for testing.
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// TestBasicMockServer demonstrates basic mock server usage.
func TestBasicMockServer(t *testing.T) {
	// Create a mock server
	server := mock.NewServer()
	defer server.Close()

	// Set up mock response
	server.OnGet("/users/1").
		Status(200).
		JSON(User{ID: 1, Name: "John Doe", Email: "john@example.com"}).
		Reply()

	// Create client using mock server
	client := httpc.New().WithBaseURL(server.URL())

	// Make request
	var user User
	err := client.Get("/users/1").DecodeJSON(&user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Assert response
	if user.Name != "John Doe" {
		t.Errorf("expected name 'John Doe', got '%s'", user.Name)
	}

	// Verify request was made
	if server.RequestCount() != 1 {
		t.Errorf("expected 1 request, got %d", server.RequestCount())
	}

	lastReq := server.LastRequest()
	if lastReq.Method != "GET" {
		t.Errorf("expected GET method, got %s", lastReq.Method)
	}
}

// TestMockServerWithHeaders demonstrates header verification.
func TestMockServerWithHeaders(t *testing.T) {
	server := mock.NewServer()
	defer server.Close()

	// Custom handler to verify headers
	server.OnGet("/protected").
		Handler(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if auth != "Bearer test-token" {
				w.WriteHeader(401)
				w.Write([]byte(`{"error": "unauthorized"}`))
				return
			}
			w.WriteHeader(200)
			w.Write([]byte(`{"message": "success"}`))
		}).
		Reply()

	client := httpc.New().WithBaseURL(server.URL())

	// Request without auth should fail
	resp, err := client.Get("/protected").Do()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Close()

	if resp.StatusCode() != 401 {
		t.Errorf("expected 401, got %d", resp.StatusCode())
	}

	// Request with auth should succeed
	resp2, err := client.Get("/protected").
		Bearer("test-token").
		Do()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp2.Close()

	if resp2.StatusCode() != 200 {
		t.Errorf("expected 200, got %d", resp2.StatusCode())
	}
}

// TestMockServerErrorResponses demonstrates error testing.
func TestMockServerErrorResponses(t *testing.T) {
	server := mock.NewServer()
	defer server.Close()

	tests := []struct {
		name           string
		statusCode     int
		expectedStatus int
	}{
		{"bad_request", 400, 400},
		{"not_found", 404, 404},
		{"server_error", 500, 500},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := "/" + tc.name
			server.OnGet(path).
				Status(tc.statusCode).
				BodyString(`{"error": "` + tc.name + `"}`).
				Reply()

			resp, err := httpc.New().
				WithBaseURL(server.URL()).
				Get(path).
				Do()

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			defer resp.Close()

			if resp.StatusCode() != tc.expectedStatus {
				t.Errorf("expected %d, got %d", tc.expectedStatus, resp.StatusCode())
			}
		})
	}
}

// TestMockServerRequestRecording demonstrates request recording.
func TestMockServerRequestRecording(t *testing.T) {
	server := mock.NewServer()
	defer server.Close()

	server.OnPost("/users").
		Status(201).
		JSON(User{ID: 1, Name: "New User", Email: "new@example.com"}).
		Reply()

	client := httpc.New().WithBaseURL(server.URL())

	newUser := User{Name: "New User", Email: "new@example.com"}
	var createdUser User
	err := client.Post("/users").
		JSON(newUser).
		DecodeJSON(&createdUser)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify request was recorded
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(requests))
	}

	req := requests[0]
	if req.Method != "POST" {
		t.Errorf("expected POST, got %s", req.Method)
	}
	if req.Path != "/users" {
		t.Errorf("expected /users, got %s", req.Path)
	}
}
