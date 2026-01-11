package httpc

import (
	"net/http"
)

// HTTPHandler is a function that processes an http.Request and returns a Response.
type HTTPHandler func(req *http.Request) (*Response, error)

// Middleware is a function that wraps an HTTPHandler.
// Middlewares can inspect or modify requests and responses.
//
// Example:
//
//	authMiddleware := func(req *http.Request, next httpc.HTTPHandler) (*httpc.Response, error) {
//	    req.Header.Set("Authorization", "Bearer " + getToken())
//	    return next(req)
//	}
//
//	client := httpc.New().WithMiddleware(authMiddleware)
type Middleware func(req *http.Request, next HTTPHandler) (*Response, error)

// Chain combines multiple middlewares into a single middleware.
// Middlewares are executed in the order provided.
func Chain(middlewares ...Middleware) Middleware {
	return func(req *http.Request, next HTTPHandler) (*Response, error) {
		for i := len(middlewares) - 1; i >= 0; i-- {
			mw := middlewares[i]
			currentNext := next
			next = func(req *http.Request) (*Response, error) {
				return mw(req, currentNext)
			}
		}
		return next(req)
	}
}

// AuthMiddleware creates a middleware that adds an Authorization header.
func AuthMiddleware(scheme, credentials string) Middleware {
	return func(req *http.Request, next HTTPHandler) (*Response, error) {
		req.Header.Set("Authorization", scheme+" "+credentials)
		return next(req)
	}
}

// BearerTokenMiddleware creates a middleware that adds a Bearer token.
func BearerTokenMiddleware(token string) Middleware {
	return AuthMiddleware("Bearer", token)
}

// BearerTokenFunc is a function that returns a bearer token.
// This is useful for tokens that expire and need to be refreshed.
type BearerTokenFunc func() (string, error)

// DynamicBearerTokenMiddleware creates a middleware that fetches a Bearer token dynamically.
// This is useful for tokens that expire and need to be refreshed.
func DynamicBearerTokenMiddleware(tokenFunc BearerTokenFunc) Middleware {
	return func(req *http.Request, next HTTPHandler) (*Response, error) {
		token, err := tokenFunc()
		if err != nil {
			return nil, &Error{
				Op:  "auth",
				URL: req.URL.String(),
				Err: err,
			}
		}
		req.Header.Set("Authorization", "Bearer "+token)
		return next(req)
	}
}

// HeadersMiddleware creates a middleware that adds default headers.
func HeadersMiddleware(headers map[string]string) Middleware {
	return func(req *http.Request, next HTTPHandler) (*Response, error) {
		for k, v := range headers {
			// Only set if not already set
			if req.Header.Get(k) == "" {
				req.Header.Set(k, v)
			}
		}
		return next(req)
	}
}

// UserAgentMiddleware creates a middleware that sets the User-Agent header.
func UserAgentMiddleware(userAgent string) Middleware {
	return func(req *http.Request, next HTTPHandler) (*Response, error) {
		req.Header.Set("User-Agent", userAgent)
		return next(req)
	}
}

// RequestIDMiddleware creates a middleware that adds a request ID header.
// The idFunc generates a new ID for each request.
func RequestIDMiddleware(headerName string, idFunc func() string) Middleware {
	return func(req *http.Request, next HTTPHandler) (*Response, error) {
		req.Header.Set(headerName, idFunc())
		return next(req)
	}
}

// ErrorHandler is a function that inspects a response and returns an error if appropriate.
type ErrorHandler func(resp *Response) error

// ErrorHandlerMiddleware creates a middleware that converts specific status codes to errors.
func ErrorHandlerMiddleware(handler ErrorHandler) Middleware {
	return func(req *http.Request, next HTTPHandler) (*Response, error) {
		resp, err := next(req)
		if err != nil {
			return nil, err
		}

		if customErr := handler(resp); customErr != nil {
			return resp, customErr
		}

		return resp, nil
	}
}

// ResponseHook is a function called for every response.
type ResponseHook func(req *http.Request, resp *Response)

// ResponseHookMiddleware creates a middleware that calls a hook for every response.
func ResponseHookMiddleware(hook ResponseHook) Middleware {
	return func(req *http.Request, next HTTPHandler) (*Response, error) {
		resp, err := next(req)
		if err != nil {
			return nil, err
		}

		hook(req, resp)
		return resp, nil
	}
}

// Handler is an alias for HTTPHandler for backward compatibility.
// Deprecated: Use HTTPHandler instead.
type Handler = HTTPHandler
