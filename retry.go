package httpc

import (
	"math"
	"math/rand"
	"net"
	"net/url"
	"time"
)

// RetryConfig configures the retry behavior.
type RetryConfig struct {
	// MaxAttempts is the maximum number of attempts (including the initial request).
	// Default: 3
	MaxAttempts int

	// InitialDelay is the initial delay between retries.
	// Default: 1 second
	InitialDelay time.Duration

	// MaxDelay is the maximum delay between retries.
	// Default: 30 seconds
	MaxDelay time.Duration

	// Multiplier is the factor by which the delay increases after each retry.
	// Default: 2.0 (exponential backoff)
	Multiplier float64

	// Jitter adds randomness to the delay to prevent thundering herd.
	// Default: true
	Jitter bool

	// RetryIf is a custom function to determine if a request should be retried.
	// If nil, the default retry logic is used.
	RetryIf func(statusCode int, err error) bool
}

// DefaultRetryConfig returns the default retry configuration.
func DefaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxAttempts:  3,
		InitialDelay: time.Second,
		MaxDelay:     30 * time.Second,
		Multiplier:   2.0,
		Jitter:       true,
	}
}

// GetDelay calculates the delay for the given attempt number (0-indexed).
func (c *RetryConfig) GetDelay(attempt int) time.Duration {
	if attempt <= 0 {
		return 0
	}

	delay := float64(c.InitialDelay) * math.Pow(c.Multiplier, float64(attempt-1))
	if delay > float64(c.MaxDelay) {
		delay = float64(c.MaxDelay)
	}

	if c.Jitter {
		// Add up to 25% jitter
		jitter := delay * 0.25 * rand.Float64()
		delay += jitter
	}

	return time.Duration(delay)
}

// ShouldRetry determines if the request should be retried based on status code and error.
func (c *RetryConfig) ShouldRetry(statusCode int, err error) bool {
	// Use custom retry function if provided
	if c.RetryIf != nil {
		return c.RetryIf(statusCode, err)
	}

	// Default retry logic
	return isRetryableError(err) || isRetryableStatus(statusCode)
}

// isRetryableError checks if the error is retryable.
func isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// Network errors are retryable
	if _, ok := err.(net.Error); ok {
		return true
	}

	// URL errors might be retryable
	if urlErr, ok := err.(*url.Error); ok {
		if urlErr.Timeout() {
			return true
		}
		if _, ok := urlErr.Err.(net.Error); ok {
			return true
		}
	}

	return false
}

// isRetryableStatus checks if the HTTP status code is retryable.
func isRetryableStatus(statusCode int) bool {
	switch statusCode {
	case 408, // Request Timeout
		429, // Too Many Requests
		500, // Internal Server Error
		502, // Bad Gateway
		503, // Service Unavailable
		504: // Gateway Timeout
		return true
	default:
		return false
	}
}

// RetryOption is a function that modifies RetryConfig.
type RetryOption func(*RetryConfig)

// WithMaxAttempts sets the maximum number of retry attempts.
func WithMaxAttempts(n int) RetryOption {
	return func(c *RetryConfig) {
		c.MaxAttempts = n
	}
}

// WithInitialDelay sets the initial delay between retries.
func WithInitialDelay(d time.Duration) RetryOption {
	return func(c *RetryConfig) {
		c.InitialDelay = d
	}
}

// WithMaxDelay sets the maximum delay between retries.
func WithMaxDelay(d time.Duration) RetryOption {
	return func(c *RetryConfig) {
		c.MaxDelay = d
	}
}

// WithMultiplier sets the delay multiplier for exponential backoff.
func WithMultiplier(m float64) RetryOption {
	return func(c *RetryConfig) {
		c.Multiplier = m
	}
}

// WithJitter enables or disables jitter in retry delays.
func WithJitter(enabled bool) RetryOption {
	return func(c *RetryConfig) {
		c.Jitter = enabled
	}
}

// WithRetryIf sets a custom retry condition function.
func WithRetryIf(fn func(statusCode int, err error) bool) RetryOption {
	return func(c *RetryConfig) {
		c.RetryIf = fn
	}
}

// NewRetryConfig creates a new RetryConfig with the given options.
func NewRetryConfig(opts ...RetryOption) *RetryConfig {
	config := DefaultRetryConfig()
	for _, opt := range opts {
		opt(config)
	}
	return config
}
