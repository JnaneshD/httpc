// Package mock provides utilities for mocking HTTP responses in tests.
package mock

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
)

// Server is a mock HTTP server for testing.
type Server struct {
	server   *httptest.Server
	handlers map[string]map[string]http.HandlerFunc // method -> path -> handler
	mutex    sync.RWMutex

	// Recorded requests for assertions
	requests []*RecordedRequest

	// Default handler for unmatched requests
	defaultHandler http.HandlerFunc
}

// RecordedRequest stores information about a received request.
type RecordedRequest struct {
	Method  string
	Path    string
	Headers http.Header
	Body    []byte
	Query   map[string][]string
}

// NewServer creates a new mock server.
func NewServer() *Server {
	s := &Server{
		handlers: make(map[string]map[string]http.HandlerFunc),
		requests: make([]*RecordedRequest, 0),
		defaultHandler: func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error": "not found"}`))
		},
	}

	s.server = httptest.NewServer(http.HandlerFunc(s.handle))
	return s
}

// NewTLSServer creates a new mock TLS server.
func NewTLSServer() *Server {
	s := &Server{
		handlers: make(map[string]map[string]http.HandlerFunc),
		requests: make([]*RecordedRequest, 0),
		defaultHandler: func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error": "not found"}`))
		},
	}

	s.server = httptest.NewTLSServer(http.HandlerFunc(s.handle))
	return s
}

// URL returns the URL of the mock server.
func (s *Server) URL() string {
	return s.server.URL
}

// Close shuts down the mock server.
func (s *Server) Close() {
	s.server.Close()
}

// Client returns an http.Client configured to use the mock server.
// This is useful for TLS servers.
func (s *Server) Client() *http.Client {
	return s.server.Client()
}

// handle processes incoming requests.
func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	// Record the request
	s.recordRequest(r)

	s.mutex.RLock()
	methodHandlers, methodExists := s.handlers[r.Method]
	if methodExists {
		handler, pathExists := methodHandlers[r.URL.Path]
		if pathExists {
			s.mutex.RUnlock()
			handler(w, r)
			return
		}
	}
	s.mutex.RUnlock()

	// Use default handler
	s.defaultHandler(w, r)
}

// recordRequest stores information about the request.
func (s *Server) recordRequest(r *http.Request) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	recorded := &RecordedRequest{
		Method:  r.Method,
		Path:    r.URL.Path,
		Headers: r.Header.Clone(),
		Query:   r.URL.Query(),
	}

	// Read body if present
	if r.Body != nil {
		body := make([]byte, 0)
		r.Body.Read(body)
		recorded.Body = body
	}

	s.requests = append(s.requests, recorded)
}

// On registers a handler for a specific method and path.
func (s *Server) On(method, path string) *MockBuilder {
	return &MockBuilder{
		server: s,
		method: method,
		path:   path,
	}
}

// OnGet registers a handler for GET requests.
func (s *Server) OnGet(path string) *MockBuilder {
	return s.On(http.MethodGet, path)
}

// OnPost registers a handler for POST requests.
func (s *Server) OnPost(path string) *MockBuilder {
	return s.On(http.MethodPost, path)
}

// OnPut registers a handler for PUT requests.
func (s *Server) OnPut(path string) *MockBuilder {
	return s.On(http.MethodPut, path)
}

// OnPatch registers a handler for PATCH requests.
func (s *Server) OnPatch(path string) *MockBuilder {
	return s.On(http.MethodPatch, path)
}

// OnDelete registers a handler for DELETE requests.
func (s *Server) OnDelete(path string) *MockBuilder {
	return s.On(http.MethodDelete, path)
}

// SetDefaultHandler sets the handler for unmatched requests.
func (s *Server) SetDefaultHandler(handler http.HandlerFunc) {
	s.defaultHandler = handler
}

// Requests returns all recorded requests.
func (s *Server) Requests() []*RecordedRequest {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	result := make([]*RecordedRequest, len(s.requests))
	copy(result, s.requests)
	return result
}

// RequestCount returns the number of recorded requests.
func (s *Server) RequestCount() int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return len(s.requests)
}

// LastRequest returns the last recorded request.
func (s *Server) LastRequest() *RecordedRequest {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if len(s.requests) == 0 {
		return nil
	}
	return s.requests[len(s.requests)-1]
}

// ClearRequests clears all recorded requests.
func (s *Server) ClearRequests() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.requests = make([]*RecordedRequest, 0)
}

// Reset clears all handlers and recorded requests.
func (s *Server) Reset() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.handlers = make(map[string]map[string]http.HandlerFunc)
	s.requests = make([]*RecordedRequest, 0)
}

// MockBuilder builds mock handlers with a fluent API.
type MockBuilder struct {
	server      *Server
	method      string
	path        string
	statusCode  int
	headers     map[string]string
	body        []byte
	handlerFunc http.HandlerFunc
}

// Status sets the response status code.
func (b *MockBuilder) Status(code int) *MockBuilder {
	b.statusCode = code
	return b
}

// Header adds a response header.
func (b *MockBuilder) Header(key, value string) *MockBuilder {
	if b.headers == nil {
		b.headers = make(map[string]string)
	}
	b.headers[key] = value
	return b
}

// Body sets the response body.
func (b *MockBuilder) Body(body []byte) *MockBuilder {
	b.body = body
	return b
}

// BodyString sets the response body as a string.
func (b *MockBuilder) BodyString(body string) *MockBuilder {
	b.body = []byte(body)
	return b
}

// JSON sets the response body as JSON.
func (b *MockBuilder) JSON(v interface{}) *MockBuilder {
	data, err := json.Marshal(v)
	if err != nil {
		// Store error for later
		b.body = []byte(`{"error": "failed to marshal JSON"}`)
	} else {
		b.body = data
	}
	b.Header("Content-Type", "application/json")
	return b
}

// Handler sets a custom handler function.
func (b *MockBuilder) Handler(handler http.HandlerFunc) *MockBuilder {
	b.handlerFunc = handler
	return b
}

// Reply registers the mock response.
func (b *MockBuilder) Reply() {
	b.server.mutex.Lock()
	defer b.server.mutex.Unlock()

	if _, exists := b.server.handlers[b.method]; !exists {
		b.server.handlers[b.method] = make(map[string]http.HandlerFunc)
	}

	if b.handlerFunc != nil {
		b.server.handlers[b.method][b.path] = b.handlerFunc
		return
	}

	// Create handler from configuration
	statusCode := b.statusCode
	if statusCode == 0 {
		statusCode = http.StatusOK
	}

	headers := b.headers
	body := b.body

	b.server.handlers[b.method][b.path] = func(w http.ResponseWriter, r *http.Request) {
		for k, v := range headers {
			w.Header().Set(k, v)
		}
		w.WriteHeader(statusCode)
		if body != nil {
			w.Write(body)
		}
	}
}
