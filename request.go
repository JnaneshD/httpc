package httpc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Request represents an HTTP request being built.
// Use the fluent methods to configure the request, then call Do() or DecodeJSON() to execute.
type Request struct {
	client       *Client
	method       string
	url          string
	headers      map[string]string
	queryParams  url.Values
	body         io.Reader
	bodyBytes    []byte
	ctx          context.Context
	timeout      time.Duration
	expectStatus []int
}

// newRequest creates a new request builder.
func newRequest(c *Client, method, requestURL string) *Request {
	// Build full URL
	fullURL := requestURL
	if c.baseURL != "" && !strings.HasPrefix(requestURL, "http://") && !strings.HasPrefix(requestURL, "https://") {
		fullURL = strings.TrimRight(c.baseURL, "/") + "/" + strings.TrimLeft(requestURL, "/")
	}

	r := &Request{
		client:      c,
		method:      method,
		url:         fullURL,
		headers:     make(map[string]string),
		queryParams: make(url.Values),
		ctx:         context.Background(),
		timeout:     c.timeout,
	}

	// Copy default headers from client
	for k, v := range c.defaultHeaders {
		r.headers[k] = v
	}

	return r
}

// Header sets a header for this request.
//
// Example:
//
//	resp, err := client.Get("/users").Header("Authorization", "Bearer token").Do()
func (r *Request) Header(key, value string) *Request {
	r.headers[key] = value
	return r
}

// Headers sets multiple headers at once.
func (r *Request) Headers(headers map[string]string) *Request {
	for k, v := range headers {
		r.headers[k] = v
	}
	return r
}

// Bearer sets the Authorization header with a Bearer token.
//
// Example:
//
//	resp, err := client.Get("/users").Bearer("your-token").Do()
func (r *Request) Bearer(token string) *Request {
	return r.Header("Authorization", "Bearer "+token)
}

// BasicAuth sets the Authorization header for Basic Authentication.
func (r *Request) BasicAuth(username, password string) *Request {
	// Note: We'll set this on the actual request during build
	r.headers["_basic_auth"] = username + ":" + password
	return r
}

// Query adds a query parameter to the request URL.
//
// Example:
//
//	resp, err := client.Get("/users").Query("page", "1").Query("limit", "10").Do()
func (r *Request) Query(key, value string) *Request {
	r.queryParams.Add(key, value)
	return r
}

// QueryParams adds multiple query parameters at once.
func (r *Request) QueryParams(params map[string]string) *Request {
	for k, v := range params {
		r.queryParams.Add(k, v)
	}
	return r
}

// QueryValues adds url.Values as query parameters.
func (r *Request) QueryValues(params url.Values) *Request {
	for k, values := range params {
		for _, v := range values {
			r.queryParams.Add(k, v)
		}
	}
	return r
}

// Body sets the request body from an io.Reader.
func (r *Request) Body(body io.Reader) *Request {
	r.body = body
	return r
}

// BodyBytes sets the request body from a byte slice.
func (r *Request) BodyBytes(body []byte) *Request {
	r.bodyBytes = body
	r.body = bytes.NewReader(body)
	return r
}

// BodyString sets the request body from a string.
func (r *Request) BodyString(body string) *Request {
	return r.BodyBytes([]byte(body))
}

// JSON sets the request body as JSON and sets the Content-Type header.
//
// Example:
//
//	user := User{Name: "John", Email: "john@example.com"}
//	resp, err := client.Post("/users").JSON(user).Do()
func (r *Request) JSON(v interface{}) *Request {
	data, err := json.Marshal(v)
	if err != nil {
		// Store error to return later
		r.body = &errorReader{err: fmt.Errorf("failed to marshal JSON: %w", err)}
		return r
	}
	r.bodyBytes = data
	r.body = bytes.NewReader(data)
	r.headers["Content-Type"] = "application/json"
	return r
}

// Form sets the request body as form-urlencoded data.
//
// Example:
//
//	resp, err := client.Post("/login").Form(map[string]string{"user": "john", "pass": "secret"}).Do()
func (r *Request) Form(data map[string]string) *Request {
	form := url.Values{}
	for k, v := range data {
		form.Set(k, v)
	}
	r.body = strings.NewReader(form.Encode())
	r.headers["Content-Type"] = "application/x-www-form-urlencoded"
	return r
}

// FormValues sets the request body from url.Values.
func (r *Request) FormValues(data url.Values) *Request {
	r.body = strings.NewReader(data.Encode())
	r.headers["Content-Type"] = "application/x-www-form-urlencoded"
	return r
}

// Context sets the context for this request.
func (r *Request) Context(ctx context.Context) *Request {
	r.ctx = ctx
	return r
}

// Timeout sets the timeout for this specific request.
// This overrides the client's default timeout.
func (r *Request) Timeout(timeout time.Duration) *Request {
	r.timeout = timeout
	return r
}

// ExpectStatus specifies expected status codes.
// If the response status doesn't match any of these, Do() will return an error.
//
// Example:
//
//	resp, err := client.Post("/users").JSON(user).ExpectStatus(201).Do()
func (r *Request) ExpectStatus(codes ...int) *Request {
	r.expectStatus = codes
	return r
}

// build creates the http.Request from the builder.
func (r *Request) build() (*http.Request, error) {
	// Check for body errors
	if er, ok := r.body.(*errorReader); ok {
		return nil, er.err
	}

	// Build URL with query parameters
	reqURL := r.url
	if len(r.queryParams) > 0 {
		parsedURL, err := url.Parse(r.url)
		if err != nil {
			return nil, fmt.Errorf("failed to parse URL: %w", err)
		}
		// Merge with existing query params
		existingParams := parsedURL.Query()
		for k, values := range r.queryParams {
			for _, v := range values {
				existingParams.Add(k, v)
			}
		}
		parsedURL.RawQuery = existingParams.Encode()
		reqURL = parsedURL.String()
	}

	// Create context with timeout if needed
	ctx := r.ctx
	if r.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(r.ctx, r.timeout)
		_ = cancel // Will be called when request completes
	}

	// Create the request
	var body io.Reader
	if r.body != nil {
		// For retries, we need to be able to re-read the body
		if r.bodyBytes != nil {
			body = bytes.NewReader(r.bodyBytes)
		} else {
			body = r.body
		}
	}

	req, err := http.NewRequestWithContext(ctx, r.method, reqURL, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	for k, v := range r.headers {
		if k == "_basic_auth" {
			parts := strings.SplitN(v, ":", 2)
			if len(parts) == 2 {
				req.SetBasicAuth(parts[0], parts[1])
			}
		} else {
			req.Header.Set(k, v)
		}
	}

	return req, nil
}

// Do executes the request and returns the response.
//
// Example:
//
//	resp, err := client.Get("/users").Do()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer resp.Close()
func (r *Request) Do() (*Response, error) {
	req, err := r.build()
	if err != nil {
		return nil, err
	}

	// Apply middlewares
	handler := HTTPHandler(func(httpReq *http.Request) (*Response, error) {
		return r.client.doWithContext(r.ctx, httpReq)
	})

	for i := len(r.client.middlewares) - 1; i >= 0; i-- {
		mw := r.client.middlewares[i]
		next := handler
		handler = func(httpReq *http.Request) (*Response, error) {
			return mw(httpReq, next)
		}
	}

	resp, err := handler(req)
	if err != nil {
		return nil, err
	}

	// Check expected status
	if len(r.expectStatus) > 0 {
		statusOK := false
		for _, code := range r.expectStatus {
			if resp.StatusCode() == code {
				statusOK = true
				break
			}
		}
		if !statusOK {
			return resp, &Error{
				Op:         "unexpected_status",
				URL:        r.url,
				StatusCode: resp.StatusCode(),
				Err:        fmt.Errorf("expected status %v, got %d", r.expectStatus, resp.StatusCode()),
			}
		}
	}

	return resp, nil
}

// DecodeJSON executes the request and decodes the JSON response into v.
// This is a convenience method that combines Do() and Response.JSON().
//
// Example:
//
//	var users []User
//	err := client.Get("/users").DecodeJSON(&users)
func (r *Request) DecodeJSON(v interface{}) error {
	resp, err := r.Do()
	if err != nil {
		return err
	}
	defer resp.Close()

	return resp.JSON(v)
}

// DecodeJSONResponse executes the request and decodes the JSON response into v,
// also returning the Response for further inspection.
func (r *Request) DecodeJSONResponse(v interface{}) (*Response, error) {
	resp, err := r.Do()
	if err != nil {
		return nil, err
	}

	if err := resp.JSON(v); err != nil {
		resp.Close()
		return nil, err
	}

	return resp, nil
}

// String executes the request and returns the response body as a string.
func (r *Request) String() (string, error) {
	resp, err := r.Do()
	if err != nil {
		return "", err
	}
	defer resp.Close()

	return resp.String()
}

// Bytes executes the request and returns the response body as bytes.
func (r *Request) Bytes() ([]byte, error) {
	resp, err := r.Do()
	if err != nil {
		return nil, err
	}
	defer resp.Close()

	return resp.Bytes()
}

// errorReader is an io.Reader that always returns an error.
type errorReader struct {
	err error
}

func (e *errorReader) Read(p []byte) (n int, err error) {
	return 0, e.err
}
