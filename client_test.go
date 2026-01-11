package httpc

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	client := New()
	if client == nil {
		t.Fatal("New() returned nil")
	}
	if client.httpClient == nil {
		t.Error("httpClient is nil")
	}
	if client.defaultHeaders == nil {
		t.Error("defaultHeaders is nil")
	}
}

func TestClientWithBaseURL(t *testing.T) {
	client := New().WithBaseURL("https://api.example.com")
	if client.baseURL != "https://api.example.com" {
		t.Errorf("expected baseURL 'https://api.example.com', got '%s'", client.baseURL)
	}
}

func TestClientWithHeader(t *testing.T) {
	client := New().WithHeader("X-Custom", "test-value")
	if client.defaultHeaders["X-Custom"] != "test-value" {
		t.Errorf("expected header 'test-value', got '%s'", client.defaultHeaders["X-Custom"])
	}
}

func TestClientWithTimeout(t *testing.T) {
	client := New().WithTimeout(5 * time.Second)
	if client.timeout != 5*time.Second {
		t.Errorf("expected timeout 5s, got %v", client.timeout)
	}
}

func TestSimpleGet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"message": "hello"}`))
	}))
	defer server.Close()

	resp, err := New().Get(server.URL).Do()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Close()

	if resp.StatusCode() != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode())
	}

	if !resp.IsSuccess() {
		t.Error("expected IsSuccess to be true")
	}
}

func TestPostWithJSON(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}

		var p payload
		json.NewDecoder(r.Body).Decode(&p)
		if p.Name != "test" {
			t.Errorf("expected name 'test', got '%s'", p.Name)
		}

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id": 1}`))
	}))
	defer server.Close()

	resp, err := New().
		Post(server.URL).
		JSON(payload{Name: "test"}).
		Do()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Close()

	if resp.StatusCode() != 201 {
		t.Errorf("expected status 201, got %d", resp.StatusCode())
	}
}

func TestQueryParams(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		limit := r.URL.Query().Get("limit")

		if page != "1" {
			t.Errorf("expected page '1', got '%s'", page)
		}
		if limit != "10" {
			t.Errorf("expected limit '10', got '%s'", limit)
		}

		w.Write([]byte(`{"ok": true}`))
	}))
	defer server.Close()

	resp, err := New().
		Get(server.URL).
		Query("page", "1").
		Query("limit", "10").
		Do()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Close()

	if resp.StatusCode() != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode())
	}
}

func TestHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		userAgent := r.Header.Get("User-Agent")

		if auth != "Bearer test-token" {
			t.Errorf("expected Authorization 'Bearer test-token', got '%s'", auth)
		}
		if userAgent != "test-agent" {
			t.Errorf("expected User-Agent 'test-agent', got '%s'", userAgent)
		}

		w.Write([]byte(`{"ok": true}`))
	}))
	defer server.Close()

	resp, err := New().
		Get(server.URL).
		Bearer("test-token").
		Header("User-Agent", "test-agent").
		Do()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Close()
}

func TestDecodeJSON(t *testing.T) {
	type response struct {
		Message string `json:"message"`
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"message": "hello world"}`))
	}))
	defer server.Close()

	var resp response
	err := New().Get(server.URL).DecodeJSON(&resp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Message != "hello world" {
		t.Errorf("expected message 'hello world', got '%s'", resp.Message)
	}
}

func TestContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.Write([]byte(`{"ok": true}`))
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := New().
		Get(server.URL).
		Context(ctx).
		Do()

	if err == nil {
		t.Error("expected error due to context cancellation")
	}
}

func TestBaseURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/users" {
			t.Errorf("expected path '/api/users', got '%s'", r.URL.Path)
		}
		w.Write([]byte(`{"ok": true}`))
	}))
	defer server.Close()

	client := New().WithBaseURL(server.URL)
	resp, err := client.Get("/api/users").Do()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Close()
}

func TestExpectStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id": 1}`))
	}))
	defer server.Close()

	// Should succeed with correct expected status
	resp, err := New().
		Post(server.URL).
		ExpectStatus(201).
		Do()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	resp.Close()

	// Should fail with incorrect expected status
	_, err = New().
		Post(server.URL).
		ExpectStatus(200).
		Do()
	if err == nil {
		t.Error("expected error for unexpected status")
	}
}

func TestResponseHelpers(t *testing.T) {
	tests := []struct {
		name          string
		statusCode    int
		isSuccess     bool
		isError       bool
		isClientError bool
		isServerError bool
	}{
		{"success", 200, true, false, false, false},
		{"created", 201, true, false, false, false},
		{"bad_request", 400, false, true, true, false},
		{"not_found", 404, false, true, true, false},
		{"server_error", 500, false, true, false, true},
		{"service_unavailable", 503, false, true, false, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.statusCode)
			}))
			defer server.Close()

			resp, err := New().Get(server.URL).Do()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			defer resp.Close()

			if resp.IsSuccess() != tc.isSuccess {
				t.Errorf("IsSuccess: expected %v, got %v", tc.isSuccess, resp.IsSuccess())
			}
			if resp.IsError() != tc.isError {
				t.Errorf("IsError: expected %v, got %v", tc.isError, resp.IsError())
			}
			if resp.IsClientError() != tc.isClientError {
				t.Errorf("IsClientError: expected %v, got %v", tc.isClientError, resp.IsClientError())
			}
			if resp.IsServerError() != tc.isServerError {
				t.Errorf("IsServerError: expected %v, got %v", tc.isServerError, resp.IsServerError())
			}
		})
	}
}

func TestHTTPMethods(t *testing.T) {
	methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != method {
					t.Errorf("expected %s, got %s", method, r.Method)
				}
				w.Write([]byte(`{}`))
			}))
			defer server.Close()

			client := New()
			var req *Request

			switch method {
			case "GET":
				req = client.Get(server.URL)
			case "POST":
				req = client.Post(server.URL)
			case "PUT":
				req = client.Put(server.URL)
			case "PATCH":
				req = client.Patch(server.URL)
			case "DELETE":
				req = client.Delete(server.URL)
			case "HEAD":
				req = client.Head(server.URL)
			case "OPTIONS":
				req = client.Options(server.URL)
			}

			resp, err := req.Do()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			resp.Close()
		})
	}
}
