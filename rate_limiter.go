package httpc

import (
	"context"
	"net/http"
	"time"

	"golang.org/x/time/rate"
)

// RateLimiterConfig configures the rate limiter behavior.
type RateLimiterConfig struct {
	// RequestsPerSecond is the maximum sustained rate of requests per second.
	RequestsPerSecond float64

	// Burst is the maximum burst size (tokens available at any moment).
	// If 0, defaults to RequestsPerSecond.
	Burst int
}

// DefaultRateLimiterConfig returns the default rate limiter configuration.
func DefaultRateLimiterConfig() *RateLimiterConfig {
	return &RateLimiterConfig{
		RequestsPerSecond: 10,
		Burst:             10,
	}
}

// NewRateLimiter creates a new rate.Limiter from the configuration.
func (c *RateLimiterConfig) NewRateLimiter() *rate.Limiter {
	burst := c.Burst
	if burst <= 0 {
		burst = int(c.RequestsPerSecond)
	}
	return rate.NewLimiter(rate.Limit(c.RequestsPerSecond), burst)
}

// RateLimiterOption is a function that modifies RateLimiterConfig.
type RateLimiterOption func(*RateLimiterConfig)

// WithRequestsPerSecond sets the maximum requests per second.
func WithRequestsPerSecond(rps float64) RateLimiterOption {
	return func(c *RateLimiterConfig) {
		c.RequestsPerSecond = rps
	}
}

// WithBurst sets the maximum burst size.
func WithBurst(burst int) RateLimiterOption {
	return func(c *RateLimiterConfig) {
		c.Burst = burst
	}
}

// NewRateLimiterConfig creates a new RateLimiterConfig with the given options.
func NewRateLimiterConfig(opts ...RateLimiterOption) *RateLimiterConfig {
	config := DefaultRateLimiterConfig()
	for _, opt := range opts {
		opt(config)
	}
	return config
}

// RateLimiterMiddleware creates a middleware that applies rate limiting.
// This can be used as an alternative to the client-level rate limiter.
func RateLimiterMiddleware(limiter *rate.Limiter) Middleware {
	return func(req *http.Request, next HTTPHandler) (*Response, error) {
		ctx := req.Context()
		if ctx == nil {
			ctx = context.Background()
		}

		if err := limiter.Wait(ctx); err != nil {
			return nil, &Error{
				Op:  "rate_limit",
				URL: req.URL.String(),
				Err: err,
			}
		}

		return next(req)
	}
}

// AdaptiveRateLimiter adjusts the rate limit based on server responses.
type AdaptiveRateLimiter struct {
	limiter     *rate.Limiter
	minRate     float64
	maxRate     float64
	currentRate float64
	lastUpdate  time.Time
}

// NewAdaptiveRateLimiter creates a new adaptive rate limiter.
func NewAdaptiveRateLimiter(minRate, maxRate float64) *AdaptiveRateLimiter {
	return &AdaptiveRateLimiter{
		limiter:     rate.NewLimiter(rate.Limit(maxRate), int(maxRate)),
		minRate:     minRate,
		maxRate:     maxRate,
		currentRate: maxRate,
		lastUpdate:  time.Now(),
	}
}

// Wait blocks until the rate limiter allows an event.
func (a *AdaptiveRateLimiter) Wait(ctx context.Context) error {
	return a.limiter.Wait(ctx)
}

// RecordSuccess records a successful request and potentially increases the rate.
func (a *AdaptiveRateLimiter) RecordSuccess() {
	if time.Since(a.lastUpdate) < time.Second {
		return
	}

	// Gradually increase rate on success
	newRate := a.currentRate * 1.1
	if newRate > a.maxRate {
		newRate = a.maxRate
	}

	a.currentRate = newRate
	a.limiter.SetLimit(rate.Limit(newRate))
	a.limiter.SetBurst(int(newRate))
	a.lastUpdate = time.Now()
}

// RecordFailure records a failed request (e.g., 429) and reduces the rate.
func (a *AdaptiveRateLimiter) RecordFailure() {
	// Immediately reduce rate on failure
	newRate := a.currentRate * 0.5
	if newRate < a.minRate {
		newRate = a.minRate
	}

	a.currentRate = newRate
	a.limiter.SetLimit(rate.Limit(newRate))
	a.limiter.SetBurst(int(newRate))
	a.lastUpdate = time.Now()
}

// CurrentRate returns the current rate limit.
func (a *AdaptiveRateLimiter) CurrentRate() float64 {
	return a.currentRate
}
