package httpc

import (
	"testing"
	"time"
)

func TestRetryConfigDefaults(t *testing.T) {
	config := DefaultRetryConfig()

	if config.MaxAttempts != 3 {
		t.Errorf("expected MaxAttempts 3, got %d", config.MaxAttempts)
	}
	if config.InitialDelay != time.Second {
		t.Errorf("expected InitialDelay 1s, got %v", config.InitialDelay)
	}
	if config.MaxDelay != 30*time.Second {
		t.Errorf("expected MaxDelay 30s, got %v", config.MaxDelay)
	}
	if config.Multiplier != 2.0 {
		t.Errorf("expected Multiplier 2.0, got %f", config.Multiplier)
	}
	if !config.Jitter {
		t.Error("expected Jitter to be true")
	}
}

func TestRetryConfigGetDelay(t *testing.T) {
	config := &RetryConfig{
		InitialDelay: time.Second,
		MaxDelay:     30 * time.Second,
		Multiplier:   2.0,
		Jitter:       false, // Disable jitter for predictable tests
	}

	tests := []struct {
		attempt       int
		expectedDelay time.Duration
	}{
		{0, 0},
		{1, time.Second},
		{2, 2 * time.Second},
		{3, 4 * time.Second},
		{4, 8 * time.Second},
	}

	for _, tc := range tests {
		delay := config.GetDelay(tc.attempt)
		if delay != tc.expectedDelay {
			t.Errorf("attempt %d: expected delay %v, got %v", tc.attempt, tc.expectedDelay, delay)
		}
	}
}

func TestRetryConfigGetDelayMaxCap(t *testing.T) {
	config := &RetryConfig{
		InitialDelay: time.Second,
		MaxDelay:     5 * time.Second,
		Multiplier:   2.0,
		Jitter:       false,
	}

	// Attempt 4 would normally be 8s, but should be capped at 5s
	delay := config.GetDelay(4)
	if delay != 5*time.Second {
		t.Errorf("expected delay 5s (capped), got %v", delay)
	}
}

func TestRetryConfigShouldRetry(t *testing.T) {
	config := DefaultRetryConfig()
	config.Jitter = false

	tests := []struct {
		name        string
		statusCode  int
		shouldRetry bool
	}{
		{"ok", 200, false},
		{"created", 201, false},
		{"bad_request", 400, false},
		{"not_found", 404, false},
		{"request_timeout", 408, true},
		{"too_many_requests", 429, true},
		{"server_error", 500, true},
		{"bad_gateway", 502, true},
		{"service_unavailable", 503, true},
		{"gateway_timeout", 504, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := config.ShouldRetry(tc.statusCode, nil)
			if result != tc.shouldRetry {
				t.Errorf("expected shouldRetry %v for status %d, got %v", tc.shouldRetry, tc.statusCode, result)
			}
		})
	}
}

func TestNewRetryConfigWithOptions(t *testing.T) {
	config := NewRetryConfig(
		WithMaxAttempts(5),
		WithInitialDelay(500*time.Millisecond),
		WithMaxDelay(10*time.Second),
		WithMultiplier(1.5),
		WithJitter(false),
	)

	if config.MaxAttempts != 5 {
		t.Errorf("expected MaxAttempts 5, got %d", config.MaxAttempts)
	}
	if config.InitialDelay != 500*time.Millisecond {
		t.Errorf("expected InitialDelay 500ms, got %v", config.InitialDelay)
	}
	if config.MaxDelay != 10*time.Second {
		t.Errorf("expected MaxDelay 10s, got %v", config.MaxDelay)
	}
	if config.Multiplier != 1.5 {
		t.Errorf("expected Multiplier 1.5, got %f", config.Multiplier)
	}
	if config.Jitter {
		t.Error("expected Jitter to be false")
	}
}

func TestRetryConfigCustomRetryIf(t *testing.T) {
	config := NewRetryConfig(
		WithRetryIf(func(statusCode int, err error) bool {
			// Only retry on 503
			return statusCode == 503
		}),
	)

	if config.ShouldRetry(500, nil) {
		t.Error("expected ShouldRetry false for 500")
	}
	if !config.ShouldRetry(503, nil) {
		t.Error("expected ShouldRetry true for 503")
	}
}
