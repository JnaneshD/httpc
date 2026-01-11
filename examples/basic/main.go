// Package main demonstrates basic usage of the httpc library.
package main

import (
	"fmt"
	"log"

	"github.com/jnaneshd/httpc"
)

// User represents a user from JSONPlaceholder API.
type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

// Post represents a post from JSONPlaceholder API.
type Post struct {
	ID     int    `json:"id"`
	UserID int    `json:"userId"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

func main() {
	// Example 1: Simple GET request
	fmt.Println("=== Example 1: Simple GET ===")
	simpleGet()

	// Example 2: GET with query parameters
	fmt.Println("\n=== Example 2: GET with Query Params ===")
	getWithQueryParams()

	// Example 3: POST with JSON body
	fmt.Println("\n=== Example 3: POST with JSON ===")
	postWithJSON()

	// Example 4: Using a configured client
	fmt.Println("\n=== Example 4: Configured Client ===")
	configuredClient()

	// Example 5: Decode JSON directly
	fmt.Println("\n=== Example 5: Decode JSON ===")
	decodeJSON()
}

func simpleGet() {
	resp, err := httpc.New().
		Get("https://jsonplaceholder.typicode.com/users/1").
		Do()
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	defer resp.Close()

	fmt.Printf("Status: %s\n", resp.Status())
	fmt.Printf("Content-Type: %s\n", resp.ContentType())

	body, _ := resp.String()
	fmt.Printf("Body: %.100s...\n", body)
}

func getWithQueryParams() {
	resp, err := httpc.New().
		Get("https://jsonplaceholder.typicode.com/posts").
		Query("userId", "1").
		Query("_limit", "2").
		Do()
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	defer resp.Close()

	var posts []Post
	if err := resp.JSON(&posts); err != nil {
		log.Printf("Error decoding JSON: %v", err)
		return
	}

	fmt.Printf("Found %d posts\n", len(posts))
	for _, post := range posts {
		fmt.Printf("  - [%d] %s\n", post.ID, post.Title)
	}
}

func postWithJSON() {
	newPost := Post{
		UserID: 1,
		Title:  "My New Post",
		Body:   "This is the content of my new post.",
	}

	resp, err := httpc.New().
		Post("https://jsonplaceholder.typicode.com/posts").
		JSON(newPost).
		Do()
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	defer resp.Close()

	fmt.Printf("Status: %s\n", resp.Status())

	var createdPost Post
	if err := resp.JSON(&createdPost); err != nil {
		log.Printf("Error decoding JSON: %v", err)
		return
	}

	fmt.Printf("Created post with ID: %d\n", createdPost.ID)
}

func configuredClient() {
	// Create a reusable client with configuration
	client := httpc.New().
		WithBaseURL("https://jsonplaceholder.typicode.com").
		WithHeader("User-Agent", "httpc-example/1.0").
		WithHeader("Accept", "application/json")

	// Make requests using the configured client
	resp, err := client.Get("/users/1").Do()
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	defer resp.Close()

	var user User
	if err := resp.JSON(&user); err != nil {
		log.Printf("Error decoding JSON: %v", err)
		return
	}

	fmt.Printf("User: %s (%s)\n", user.Name, user.Email)
}

func decodeJSON() {
	// Use DecodeJSON for a cleaner API when you just need the data
	var users []User
	err := httpc.New().
		Get("https://jsonplaceholder.typicode.com/users").
		Query("_limit", "3").
		DecodeJSON(&users)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}

	fmt.Printf("Found %d users:\n", len(users))
	for _, user := range users {
		fmt.Printf("  - %s (%s)\n", user.Name, user.Email)
	}
}
