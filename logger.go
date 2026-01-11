package httpc

import (
	"log/slog"
	"net/http"
	"os"
	"time"
)

// Logger defines the interface for httpc logging.
type Logger interface {
	// LogRequest logs an outgoing request.
	LogRequest(req *http.Request)

	// LogResponse logs a received response.
	LogResponse(req *http.Request, resp *http.Response, duration time.Duration)

	// LogError logs a request error.
	LogError(req *http.Request, err error, duration time.Duration)

	// LogRetry logs a retry attempt.
	LogRetry(req *http.Request, attempt int, delay time.Duration)
}

// DefaultLogger implements Logger using slog.
type DefaultLogger struct {
	logger *slog.Logger
	level  slog.Level
}

// NewDefaultLogger creates a new DefaultLogger with the specified level.
func NewDefaultLogger(level slog.Level) *DefaultLogger {
	return &DefaultLogger{
		logger: slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: level,
		})),
		level: level,
	}
}

// NewDefaultLoggerWithHandler creates a new DefaultLogger with a custom slog handler.
func NewDefaultLoggerWithHandler(handler slog.Handler) *DefaultLogger {
	return &DefaultLogger{
		logger: slog.New(handler),
	}
}

// LogRequest logs an outgoing request.
func (l *DefaultLogger) LogRequest(req *http.Request) {
	l.logger.Debug("http request",
		"method", req.Method,
		"url", req.URL.String(),
		"host", req.Host,
	)
}

// LogResponse logs a received response.
func (l *DefaultLogger) LogResponse(req *http.Request, resp *http.Response, duration time.Duration) {
	level := slog.LevelDebug
	if resp.StatusCode >= 400 {
		level = slog.LevelWarn
	}
	if resp.StatusCode >= 500 {
		level = slog.LevelError
	}

	l.logger.Log(req.Context(), level, "http response",
		"method", req.Method,
		"url", req.URL.String(),
		"status", resp.StatusCode,
		"duration_ms", duration.Milliseconds(),
		"content_length", resp.ContentLength,
	)
}

// LogError logs a request error.
func (l *DefaultLogger) LogError(req *http.Request, err error, duration time.Duration) {
	l.logger.Error("http error",
		"method", req.Method,
		"url", req.URL.String(),
		"error", err.Error(),
		"duration_ms", duration.Milliseconds(),
	)
}

// LogRetry logs a retry attempt.
func (l *DefaultLogger) LogRetry(req *http.Request, attempt int, delay time.Duration) {
	l.logger.Info("http retry",
		"method", req.Method,
		"url", req.URL.String(),
		"attempt", attempt,
		"delay_ms", delay.Milliseconds(),
	)
}

// NopLogger is a logger that does nothing.
type NopLogger struct{}

// LogRequest does nothing.
func (l NopLogger) LogRequest(req *http.Request) {}

// LogResponse does nothing.
func (l NopLogger) LogResponse(req *http.Request, resp *http.Response, duration time.Duration) {}

// LogError does nothing.
func (l NopLogger) LogError(req *http.Request, err error, duration time.Duration) {}

// LogRetry does nothing.
func (l NopLogger) LogRetry(req *http.Request, attempt int, delay time.Duration) {}

// LoggingMiddleware creates a middleware that logs requests and responses.
// This can be used as an alternative to the client-level logger.
func LoggingMiddleware(logger Logger) Middleware {
	return func(req *http.Request, next HTTPHandler) (*Response, error) {
		start := time.Now()
		logger.LogRequest(req)

		resp, err := next(req)
		duration := time.Since(start)

		if err != nil {
			logger.LogError(req, err, duration)
			return nil, err
		}

		logger.LogResponse(req, resp.Raw(), duration)
		return resp, nil
	}
}
