package mock

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

// RecordedInteraction stores a request-response pair.
type RecordedInteraction struct {
	Request  RecordedHTTPRequest  `json:"request"`
	Response RecordedHTTPResponse `json:"response"`
	Duration time.Duration        `json:"duration_ns"`
}

// RecordedHTTPRequest stores request details.
type RecordedHTTPRequest struct {
	Method  string              `json:"method"`
	URL     string              `json:"url"`
	Headers map[string][]string `json:"headers"`
	Body    string              `json:"body,omitempty"`
}

// RecordedHTTPResponse stores response details.
type RecordedHTTPResponse struct {
	StatusCode int                 `json:"status_code"`
	Headers    map[string][]string `json:"headers"`
	Body       string              `json:"body,omitempty"`
}

// Recorder records HTTP interactions for testing.
type Recorder struct {
	interactions []*RecordedInteraction
	mutex        sync.RWMutex
}

// NewRecorder creates a new Recorder.
func NewRecorder() *Recorder {
	return &Recorder{
		interactions: make([]*RecordedInteraction, 0),
	}
}

// Record records an HTTP interaction.
func (r *Recorder) Record(req *http.Request, resp *http.Response, duration time.Duration) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	interaction := &RecordedInteraction{
		Duration: duration,
	}

	// Record request
	interaction.Request = RecordedHTTPRequest{
		Method:  req.Method,
		URL:     req.URL.String(),
		Headers: req.Header,
	}

	if req.Body != nil {
		bodyBytes, err := io.ReadAll(req.Body)
		if err == nil {
			interaction.Request.Body = string(bodyBytes)
			// Restore the body for further use
			req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}
	}

	// Record response
	interaction.Response = RecordedHTTPResponse{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
	}

	if resp.Body != nil {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err == nil {
			interaction.Response.Body = string(bodyBytes)
			// Restore the body for further use
			resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}
	}

	r.interactions = append(r.interactions, interaction)
	return nil
}

// Interactions returns all recorded interactions.
func (r *Recorder) Interactions() []*RecordedInteraction {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	result := make([]*RecordedInteraction, len(r.interactions))
	copy(result, r.interactions)
	return result
}

// Count returns the number of recorded interactions.
func (r *Recorder) Count() int {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	return len(r.interactions)
}

// Last returns the last recorded interaction.
func (r *Recorder) Last() *RecordedInteraction {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	if len(r.interactions) == 0 {
		return nil
	}
	return r.interactions[len(r.interactions)-1]
}

// Clear clears all recorded interactions.
func (r *Recorder) Clear() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.interactions = make([]*RecordedInteraction, 0)
}

// SaveToFile saves recorded interactions to a JSON file.
func (r *Recorder) SaveToFile(filename string) error {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	data, err := json.MarshalIndent(r.interactions, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// LoadFromFile loads recorded interactions from a JSON file.
func (r *Recorder) LoadFromFile(filename string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, &r.interactions)
}

// Cassette represents a collection of recordings that can be replayed.
type Cassette struct {
	Name         string                 `json:"name"`
	Interactions []*RecordedInteraction `json:"interactions"`
	index        int
	mutex        sync.Mutex
}

// LoadCassette loads a cassette from a file.
func LoadCassette(filename string) (*Cassette, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var cassette Cassette
	if err := json.Unmarshal(data, &cassette); err != nil {
		return nil, err
	}

	return &cassette, nil
}

// Next returns the next recorded interaction.
func (c *Cassette) Next() *RecordedInteraction {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.index >= len(c.Interactions) {
		return nil
	}

	interaction := c.Interactions[c.index]
	c.index++
	return interaction
}

// Reset resets the cassette to the beginning.
func (c *Cassette) Reset() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.index = 0
}

// SetupServer configures a mock server to replay the cassette.
func (c *Cassette) SetupServer(server *Server) {
	c.Reset()

	server.SetDefaultHandler(func(w http.ResponseWriter, r *http.Request) {
		interaction := c.Next()
		if interaction == nil {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error": "no more recorded interactions"}`))
			return
		}

		// Write response from recording
		for k, values := range interaction.Response.Headers {
			for _, v := range values {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(interaction.Response.StatusCode)
		w.Write([]byte(interaction.Response.Body))
	})
}
