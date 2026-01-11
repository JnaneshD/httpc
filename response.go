package httpc

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Response wraps an http.Response with convenient helper methods.
type Response struct {
	raw       *http.Response
	bodyBytes []byte
	bodyRead  bool
}

// newResponse creates a new Response wrapper.
func newResponse(resp *http.Response) *Response {
	return &Response{
		raw: resp,
	}
}

// Raw returns the underlying *http.Response.
// Use this when you need access to the full standard library response.
func (r *Response) Raw() *http.Response {
	return r.raw
}

// StatusCode returns the HTTP status code.
func (r *Response) StatusCode() int {
	return r.raw.StatusCode
}

// Status returns the HTTP status string (e.g., "200 OK").
func (r *Response) Status() string {
	return r.raw.Status
}

// Header returns the value of the specified response header.
func (r *Response) Header(key string) string {
	return r.raw.Header.Get(key)
}

// Headers returns all response headers.
func (r *Response) Headers() http.Header {
	return r.raw.Header
}

// ContentType returns the Content-Type header value.
func (r *Response) ContentType() string {
	return r.raw.Header.Get("Content-Type")
}

// ContentLength returns the Content-Length header value.
func (r *Response) ContentLength() int64 {
	return r.raw.ContentLength
}

// IsSuccess returns true if the status code is in the 2xx range.
func (r *Response) IsSuccess() bool {
	return r.raw.StatusCode >= 200 && r.raw.StatusCode < 300
}

// IsError returns true if the status code is 4xx or 5xx.
func (r *Response) IsError() bool {
	return r.raw.StatusCode >= 400
}

// IsClientError returns true if the status code is in the 4xx range.
func (r *Response) IsClientError() bool {
	return r.raw.StatusCode >= 400 && r.raw.StatusCode < 500
}

// IsServerError returns true if the status code is in the 5xx range.
func (r *Response) IsServerError() bool {
	return r.raw.StatusCode >= 500
}

// Body returns the response body as an io.ReadCloser.
// Remember to close it when done.
func (r *Response) Body() io.ReadCloser {
	return r.raw.Body
}

// Bytes reads and returns the entire response body as bytes.
// The body is cached, so subsequent calls return the same data.
func (r *Response) Bytes() ([]byte, error) {
	if r.bodyRead {
		return r.bodyBytes, nil
	}

	defer r.raw.Body.Close()
	data, err := io.ReadAll(r.raw.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	r.bodyBytes = data
	r.bodyRead = true
	return data, nil
}

// String reads and returns the response body as a string.
func (r *Response) String() (string, error) {
	data, err := r.Bytes()
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// JSON decodes the response body as JSON into v.
//
// Example:
//
//	var user User
//	if err := resp.JSON(&user); err != nil {
//	    log.Fatal(err)
//	}
func (r *Response) JSON(v interface{}) error {
	data, err := r.Bytes()
	if err != nil {
		return err
	}

	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("failed to decode JSON: %w", err)
	}
	return nil
}

// Close closes the response body.
// It's safe to call Close multiple times.
func (r *Response) Close() error {
	if r.raw != nil && r.raw.Body != nil && !r.bodyRead {
		// Drain the body to allow connection reuse
		io.Copy(io.Discard, r.raw.Body)
		return r.raw.Body.Close()
	}
	return nil
}

// Cookies returns the cookies set in the response.
func (r *Response) Cookies() []*http.Cookie {
	return r.raw.Cookies()
}

// Location returns the Location header value, typically used in redirects.
func (r *Response) Location() (string, error) {
	loc, err := r.raw.Location()
	if err != nil {
		return "", err
	}
	return loc.String(), nil
}
