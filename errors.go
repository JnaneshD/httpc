package httpc

import (
	"errors"
	"fmt"
)

// Common errors that can be checked with errors.Is().
var (
	// ErrServerError indicates a 5xx server error response.
	ErrServerError = errors.New("server error")

	// ErrClientError indicates a 4xx client error response.
	ErrClientError = errors.New("client error")

	// ErrTimeout indicates a request timeout.
	ErrTimeout = errors.New("request timeout")

	// ErrCircuitOpen indicates the circuit breaker is open.
	ErrCircuitOpen = errors.New("circuit breaker is open")

	// ErrRateLimited indicates rate limit exceeded.
	ErrRateLimited = errors.New("rate limit exceeded")

	// ErrRetryExhausted indicates all retry attempts failed.
	ErrRetryExhausted = errors.New("retry attempts exhausted")
)

// Error represents an HTTP client error with additional context.
type Error struct {
	// Op is the operation that failed (e.g., "do", "retry", "circuit_breaker")
	Op string

	// URL is the URL of the request that failed
	URL string

	// StatusCode is the HTTP status code (if available)
	StatusCode int

	// Err is the underlying error
	Err error
}

// Error returns the error message.
func (e *Error) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("httpc %s: %s (status %d): %v", e.Op, e.URL, e.StatusCode, e.Err)
	}
	if e.URL != "" {
		return fmt.Sprintf("httpc %s: %s: %v", e.Op, e.URL, e.Err)
	}
	return fmt.Sprintf("httpc %s: %v", e.Op, e.Err)
}

// Unwrap returns the underlying error.
func (e *Error) Unwrap() error {
	return e.Err
}

// IsServerError returns true if this is a 5xx server error.
func (e *Error) IsServerError() bool {
	return e.StatusCode >= 500 && e.StatusCode < 600
}

// IsClientError returns true if this is a 4xx client error.
func (e *Error) IsClientError() bool {
	return e.StatusCode >= 400 && e.StatusCode < 500
}

// IsTimeout returns true if this is a timeout error.
func (e *Error) IsTimeout() bool {
	return errors.Is(e.Err, ErrTimeout)
}

// IsRetryable returns true if the error is potentially retryable.
func (e *Error) IsRetryable() bool {
	// 5xx errors are generally retryable
	if e.IsServerError() {
		return true
	}
	// 429 Too Many Requests is retryable
	if e.StatusCode == 429 {
		return true
	}
	// Network timeouts are retryable
	if e.IsTimeout() {
		return true
	}
	return false
}
