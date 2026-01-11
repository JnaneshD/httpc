package httpc

import (
	"time"

	"github.com/sony/gobreaker"
)

// CircuitState represents the state of the circuit breaker.
type CircuitState int

const (
	// CircuitClosed allows requests to pass through.
	CircuitClosed CircuitState = iota
	// CircuitHalfOpen allows a limited number of requests to test the service.
	CircuitHalfOpen
	// CircuitOpen blocks all requests.
	CircuitOpen
)

// String returns the string representation of the circuit state.
func (s CircuitState) String() string {
	switch s {
	case CircuitClosed:
		return "closed"
	case CircuitHalfOpen:
		return "half-open"
	case CircuitOpen:
		return "open"
	default:
		return "unknown"
	}
}

// CircuitBreakerConfig configures the circuit breaker behavior.
type CircuitBreakerConfig struct {
	// Name is the name of the circuit breaker (for logging/metrics).
	Name string

	// MaxFailures is the number of consecutive failures before opening the circuit.
	// Default: 5
	MaxFailures int

	// MaxRequests is the maximum number of requests allowed in half-open state.
	// Default: 1
	MaxRequests int

	// Interval is the cyclical period of the closed state.
	// If 0, the circuit breaker doesn't clear counts in closed state.
	Interval time.Duration

	// Timeout is the duration to wait before transitioning from open to half-open.
	// Default: 60 seconds
	Timeout time.Duration

	// OnStateChange is called when the circuit breaker state changes.
	OnStateChange func(name string, from, to gobreaker.State)
}

// DefaultCircuitBreakerConfig returns the default circuit breaker configuration.
func DefaultCircuitBreakerConfig() *CircuitBreakerConfig {
	return &CircuitBreakerConfig{
		Name:        "httpc",
		MaxFailures: 5,
		MaxRequests: 1,
		Timeout:     60 * time.Second,
	}
}

// CircuitBreakerOption is a function that modifies CircuitBreakerConfig.
type CircuitBreakerOption func(*CircuitBreakerConfig)

// WithCircuitBreakerName sets the name of the circuit breaker.
func WithCircuitBreakerName(name string) CircuitBreakerOption {
	return func(c *CircuitBreakerConfig) {
		c.Name = name
	}
}

// WithMaxFailures sets the maximum number of failures before opening the circuit.
func WithMaxFailures(n int) CircuitBreakerOption {
	return func(c *CircuitBreakerConfig) {
		c.MaxFailures = n
	}
}

// WithMaxRequests sets the maximum number of requests in half-open state.
func WithCircuitBreakerMaxRequests(n int) CircuitBreakerOption {
	return func(c *CircuitBreakerConfig) {
		c.MaxRequests = n
	}
}

// WithCircuitBreakerInterval sets the cyclical period of the closed state.
func WithCircuitBreakerInterval(d time.Duration) CircuitBreakerOption {
	return func(c *CircuitBreakerConfig) {
		c.Interval = d
	}
}

// WithCircuitBreakerTimeout sets the duration before transitioning from open to half-open.
func WithCircuitBreakerTimeout(d time.Duration) CircuitBreakerOption {
	return func(c *CircuitBreakerConfig) {
		c.Timeout = d
	}
}

// WithCircuitBreakerStateChange sets a callback for state changes.
func WithCircuitBreakerStateChange(fn func(name string, from, to gobreaker.State)) CircuitBreakerOption {
	return func(c *CircuitBreakerConfig) {
		c.OnStateChange = fn
	}
}

// NewCircuitBreakerConfig creates a new CircuitBreakerConfig with the given options.
func NewCircuitBreakerConfig(opts ...CircuitBreakerOption) *CircuitBreakerConfig {
	config := DefaultCircuitBreakerConfig()
	for _, opt := range opts {
		opt(config)
	}
	return config
}
