// Package main demonstrates advanced usage of the httpc library.
package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"time"

	"github.com/jnaneshd/httpc"
)

// Post represents a post from JSONPlaceholder API.
type Post struct {
	ID     int    `json:"id"`
	UserID int    `json:"userId"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

func main() {
	// Example 1: Retries with exponential backoff
	fmt.Println("=== Example 1: Retry Configuration ===")
	retryExample()

	// Example 2: Circuit breaker
	fmt.Println("\n=== Example 2: Circuit Breaker ===")
	circuitBreakerExample()

	// Example 3: Rate limiting
	fmt.Println("\n=== Example 3: Rate Limiting ===")
	rateLimitExample()

	// Example 4: Custom middleware
	fmt.Println("\n=== Example 4: Middleware ===")
	middlewareExample()

	// Example 5: Context with timeout
	fmt.Println("\n=== Example 5: Context with Timeout ===")
	contextExample()

	// Example 6: Custom logging
	fmt.Println("\n=== Example 6: Custom Logging ===")
	loggingExample()
}

func retryExample() {
	// Configure client with retry
	client := httpc.New().
		WithBaseURL("https://jsonplaceholder.typicode.com").
		WithRetry(3, 500*time.Millisecond)

	var posts []Post
	err := client.
		Get("/posts").
		Query("_limit", "2").
		DecodeJSON(&posts)

	if err != nil {
		log.Printf("Error after retries: %v", err)
		return
	}

	fmt.Printf("Successfully fetched %d posts\n", len(posts))
}

func circuitBreakerExample() {
	// Configure client with circuit breaker
	// Opens after 5 consecutive failures, waits 30 seconds before half-open
	client := httpc.New().
		WithBaseURL("https://jsonplaceholder.typicode.com").
		WithCircuitBreaker(5, 30*time.Second)

	// Make a few requests
	for i := 0; i < 3; i++ {
		var post Post
		err := client.Get(fmt.Sprintf("/posts/%d", i+1)).DecodeJSON(&post)
		if err != nil {
			log.Printf("Request %d failed: %v", i+1, err)
			continue
		}
		fmt.Printf("Request %d: Got post '%s'\n", i+1, post.Title[:min(30, len(post.Title))])
	}
}

func rateLimitExample() {
	// Configure client with rate limiting (5 requests per second)
	client := httpc.New().
		WithBaseURL("https://jsonplaceholder.typicode.com").
		WithRateLimiter(5)

	// Make several requests - they will be rate limited
	start := time.Now()
	for i := 0; i < 3; i++ {
		var post Post
		err := client.Get(fmt.Sprintf("/posts/%d", i+1)).DecodeJSON(&post)
		if err != nil {
			log.Printf("Request %d failed: %v", i+1, err)
			continue
		}
		fmt.Printf("Request %d completed at %v\n", i+1, time.Since(start).Round(time.Millisecond))
	}
}

func middlewareExample() {
	// Create a custom logging middleware
	loggingMiddleware := func(req *http.Request, next httpc.HTTPHandler) (*httpc.Response, error) {
		fmt.Println("  → Making request...")
		start := time.Now()
		resp, err := next(req)
		duration := time.Since(start)
		if err != nil {
			fmt.Printf("  ← Request failed after %v: %v\n", duration, err)
			return nil, err
		}
		fmt.Printf("  ← Response received in %v (status: %d)\n", duration, resp.StatusCode())
		return resp, nil
	}

	// Create client with middleware
	client := httpc.New().
		WithBaseURL("https://jsonplaceholder.typicode.com").
		WithMiddleware(loggingMiddleware).
		WithMiddleware(httpc.UserAgentMiddleware("httpc-advanced/1.0"))

	var post Post
	err := client.Get("/posts/1").DecodeJSON(&post)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	fmt.Printf("Got post: %s\n", post.Title)
}

func contextExample() {
	// Create a context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client := httpc.New().
		WithBaseURL("https://jsonplaceholder.typicode.com")

	var posts []Post
	err := client.Get("/posts").
		Context(ctx).
		Query("_limit", "5").
		DecodeJSON(&posts)

	if err != nil {
		log.Printf("Error: %v", err)
		return
	}

	fmt.Printf("Fetched %d posts within timeout\n", len(posts))
}

func loggingExample() {
	// Create a custom logger with debug level
	logger := httpc.NewDefaultLogger(slog.LevelDebug)

	client := httpc.New().
		WithBaseURL("https://jsonplaceholder.typicode.com").
		WithLogger(logger)

	var post Post
	err := client.Get("/posts/1").DecodeJSON(&post)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	fmt.Printf("Got post: %s\n", post.Title)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
