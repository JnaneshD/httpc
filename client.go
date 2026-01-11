// Package httpc provides a fluent, batteries-included HTTP client wrapper
// that makes common patterns trivial while staying close to Go's standard library philosophy.
package httpc

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/sony/gobreaker"
	"golang.org/x/time/rate"
)

// Client is the main HTTP client with fluent configuration.
// Use New() to create a new client with sensible defaults.
type Client struct {
	httpClient     *http.Client
	baseURL        string
	defaultHeaders map[string]string
	timeout        time.Duration

	// Resilience
	retryConfig    *RetryConfig
	circuitBreaker *gobreaker.CircuitBreaker
	rateLimiter    *rate.Limiter

	// Extensibility
	middlewares []Middleware
	logger      Logger
}

// New creates a new HTTP client with sensible defaults.
//
// Example:
//
//	client := httpc.New()
//	resp, err := client.Get("https://api.example.com/users").Do()
func New() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		defaultHeaders: make(map[string]string),
		timeout:        30 * time.Second,
		logger:         NewDefaultLogger(slog.LevelInfo),
	}
}

// WithHTTPClient sets a custom http.Client.
// Use this if you need custom transport settings like TLS configuration.
func (c *Client) WithHTTPClient(client *http.Client) *Client {
	c.httpClient = client
	return c
}

// WithBaseURL sets the base URL for all requests.
// The path in request methods will be appended to this URL.
//
// Example:
//
//	client := httpc.New().WithBaseURL("https://api.example.com")
//	resp, err := client.Get("/users").Do() // GET https://api.example.com/users
func (c *Client) WithBaseURL(url string) *Client {
	c.baseURL = url
	return c
}

// WithHeader sets a default header that will be included in all requests.
//
// Example:
//
//	client := httpc.New().WithHeader("User-Agent", "MyApp/1.0")
func (c *Client) WithHeader(key, value string) *Client {
	c.defaultHeaders[key] = value
	return c
}

// WithHeaders sets multiple default headers at once.
func (c *Client) WithHeaders(headers map[string]string) *Client {
	for k, v := range headers {
		c.defaultHeaders[k] = v
	}
	return c
}

// WithTimeout sets the default timeout for all requests.
// This can be overridden per-request using Request.Timeout().
func (c *Client) WithTimeout(timeout time.Duration) *Client {
	c.timeout = timeout
	c.httpClient.Timeout = timeout
	return c
}

// WithRetry configures automatic retry with exponential backoff.
//
// Parameters:
//   - maxAttempts: Maximum number of attempts (including the initial request)
//   - initialDelay: Initial delay between retries (will be exponentially increased)
//
// Example:
//
//	client := httpc.New().WithRetry(3, time.Second)
func (c *Client) WithRetry(maxAttempts int, initialDelay time.Duration) *Client {
	c.retryConfig = &RetryConfig{
		MaxAttempts:  maxAttempts,
		InitialDelay: initialDelay,
		MaxDelay:     30 * time.Second,
		Multiplier:   2.0,
		Jitter:       true,
	}
	return c
}

// WithRetryConfig configures automatic retry with custom settings.
func (c *Client) WithRetryConfig(config *RetryConfig) *Client {
	c.retryConfig = config
	return c
}

// WithCircuitBreaker configures a circuit breaker pattern.
//
// Parameters:
//   - maxFailures: Number of failures before opening the circuit
//   - timeout: Duration to wait before attempting to close the circuit
//
// Example:
//
//	client := httpc.New().WithCircuitBreaker(5, time.Minute)
func (c *Client) WithCircuitBreaker(maxFailures int, timeout time.Duration) *Client {
	settings := gobreaker.Settings{
		Name:        "httpc",
		MaxRequests: 1,
		Interval:    0,
		Timeout:     timeout,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= uint32(maxFailures)
		},
	}
	c.circuitBreaker = gobreaker.NewCircuitBreaker(settings)
	return c
}

// WithCircuitBreakerConfig configures a circuit breaker with custom settings.
func (c *Client) WithCircuitBreakerConfig(config *CircuitBreakerConfig) *Client {
	settings := gobreaker.Settings{
		Name:        config.Name,
		MaxRequests: uint32(config.MaxRequests),
		Interval:    config.Interval,
		Timeout:     config.Timeout,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= uint32(config.MaxFailures)
		},
		OnStateChange: config.OnStateChange,
	}
	c.circuitBreaker = gobreaker.NewCircuitBreaker(settings)
	return c
}

// WithRateLimiter configures rate limiting.
//
// Parameters:
//   - requestsPerSecond: Maximum number of requests per second
//
// Example:
//
//	client := httpc.New().WithRateLimiter(10) // 10 requests per second
func (c *Client) WithRateLimiter(requestsPerSecond float64) *Client {
	c.rateLimiter = rate.NewLimiter(rate.Limit(requestsPerSecond), int(requestsPerSecond))
	return c
}

// WithRateLimiterConfig configures rate limiting with burst capacity.
//
// Parameters:
//   - requestsPerSecond: Maximum sustained rate of requests per second
//   - burst: Maximum burst size (tokens available at any moment)
func (c *Client) WithRateLimiterConfig(requestsPerSecond float64, burst int) *Client {
	c.rateLimiter = rate.NewLimiter(rate.Limit(requestsPerSecond), burst)
	return c
}

// WithMiddleware adds a middleware function to the client.
// Middlewares are executed in the order they are added.
func (c *Client) WithMiddleware(mw Middleware) *Client {
	c.middlewares = append(c.middlewares, mw)
	return c
}

// WithLogger sets a custom logger for the client.
func (c *Client) WithLogger(logger Logger) *Client {
	c.logger = logger
	return c
}

// Get creates a new GET request.
//
// Example:
//
//	resp, err := client.Get("https://api.example.com/users").Do()
func (c *Client) Get(url string) *Request {
	return newRequest(c, http.MethodGet, url)
}

// Post creates a new POST request.
//
// Example:
//
//	resp, err := client.Post("https://api.example.com/users").JSON(user).Do()
func (c *Client) Post(url string) *Request {
	return newRequest(c, http.MethodPost, url)
}

// Put creates a new PUT request.
func (c *Client) Put(url string) *Request {
	return newRequest(c, http.MethodPut, url)
}

// Patch creates a new PATCH request.
func (c *Client) Patch(url string) *Request {
	return newRequest(c, http.MethodPatch, url)
}

// Delete creates a new DELETE request.
func (c *Client) Delete(url string) *Request {
	return newRequest(c, http.MethodDelete, url)
}

// Head creates a new HEAD request.
func (c *Client) Head(url string) *Request {
	return newRequest(c, http.MethodHead, url)
}

// Options creates a new OPTIONS request.
func (c *Client) Options(url string) *Request {
	return newRequest(c, http.MethodOptions, url)
}

// Request creates a new request with a custom HTTP method.
func (c *Client) Request(method, url string) *Request {
	return newRequest(c, method, url)
}

// Do executes a pre-built http.Request with all client configurations.
// This is useful when you need to work with existing http.Request objects.
func (c *Client) Do(req *http.Request) (*Response, error) {
	return c.doWithContext(req.Context(), req)
}

// doWithContext executes the request with all client configurations.
func (c *Client) doWithContext(ctx context.Context, req *http.Request) (*Response, error) {
	// Apply rate limiting
	if c.rateLimiter != nil {
		if err := c.rateLimiter.Wait(ctx); err != nil {
			return nil, &Error{
				Op:  "rate_limit",
				Err: err,
			}
		}
	}

	// Create the execution function
	executeRequest := func() (*Response, error) {
		start := time.Now()

		// Log request
		if c.logger != nil {
			c.logger.LogRequest(req)
		}

		resp, err := c.httpClient.Do(req)
		duration := time.Since(start)

		if err != nil {
			if c.logger != nil {
				c.logger.LogError(req, err, duration)
			}
			return nil, &Error{
				Op:  "do",
				URL: req.URL.String(),
				Err: err,
			}
		}

		response := newResponse(resp)

		// Log response
		if c.logger != nil {
			c.logger.LogResponse(req, resp, duration)
		}

		return response, nil
	}

	// Apply circuit breaker if configured
	if c.circuitBreaker != nil {
		result, err := c.circuitBreaker.Execute(func() (interface{}, error) {
			resp, err := executeRequest()
			if err != nil {
				return nil, err
			}
			// Treat 5xx as circuit breaker failures
			if resp.StatusCode() >= 500 {
				return resp, &Error{
					Op:         "server_error",
					URL:        req.URL.String(),
					StatusCode: resp.StatusCode(),
					Err:        ErrServerError,
				}
			}
			return resp, nil
		})

		if err != nil {
			// Check if it's a circuit breaker error
			if err == gobreaker.ErrOpenState || err == gobreaker.ErrTooManyRequests {
				return nil, &Error{
					Op:  "circuit_breaker",
					URL: req.URL.String(),
					Err: err,
				}
			}
			// Return the original error or response with error
			if result != nil {
				return result.(*Response), nil
			}
			return nil, err
		}
		return result.(*Response), nil
	}

	// Apply retry if configured
	if c.retryConfig != nil {
		return c.doWithRetry(ctx, req, executeRequest)
	}

	return executeRequest()
}

// doWithRetry executes the request with retry logic.
func (c *Client) doWithRetry(ctx context.Context, req *http.Request, execute func() (*Response, error)) (*Response, error) {
	var lastErr error
	var lastResp *Response

	for attempt := 0; attempt < c.retryConfig.MaxAttempts; attempt++ {
		if attempt > 0 {
			delay := c.retryConfig.GetDelay(attempt)
			if c.logger != nil {
				c.logger.LogRetry(req, attempt, delay)
			}

			select {
			case <-ctx.Done():
				return nil, &Error{
					Op:  "retry",
					URL: req.URL.String(),
					Err: ctx.Err(),
				}
			case <-time.After(delay):
			}
		}

		resp, err := execute()
		if err == nil && (resp.StatusCode() < 500 || !c.retryConfig.ShouldRetry(resp.StatusCode(), err)) {
			return resp, nil
		}

		lastErr = err
		lastResp = resp

		if err != nil && !c.retryConfig.ShouldRetry(0, err) {
			return nil, err
		}
	}

	if lastErr != nil {
		return nil, &Error{
			Op:  "retry_exhausted",
			URL: req.URL.String(),
			Err: lastErr,
		}
	}

	return lastResp, nil
}
