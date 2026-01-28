package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

func main() {
	fmt.Println("=== HTTP Package Examples ===\n")

	// Register routes
	http.HandleFunc("/", loggingMiddleware(homeHandler))
	http.HandleFunc("/about", loggingMiddleware(aboutHandler))
	http.HandleFunc("/api/users", loggingMiddleware(apiHandler))
	http.HandleFunc("/health", healthHandler)

	// Start server in goroutine
	go func() {
		log.Println("🚀 Server starting on http://localhost:8080")
		log.Println("Available endpoints:")
		log.Println("  - GET  http://localhost:8080/")
		log.Println("  - GET  http://localhost:8080/about")
		log.Println("  - GET  http://localhost:8080/api/users")
		log.Println("  - GET  http://localhost:8080/health")
		log.Println("\nPress Ctrl+C to stop the server")

		if err := http.ListenAndServe(":8080", nil); err != nil {
			log.Fatal(err)
		}
	}()

	// Wait for server to start
	time.Sleep(time.Second)

	// Make HTTP client requests to test
	fmt.Println("\n--- Making Test Requests ---")
	makeHTTPRequest("http://localhost:8080/")
	makeHTTPRequest("http://localhost:8080/api/users")
	makeHTTPRequest("http://localhost:8080/health")

	fmt.Println("\n✓ Server is running. Test the endpoints in your browser!")
	fmt.Println("Press Ctrl+C to stop")

	// Keep server running
	select {}
}

// Handler functions
func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	html := `
		<html>
			<head><title>Home Page</title></head>
			<body>
				<h1>Welcome to Go HTTP Server!</h1>
				<p>This is a demo server showcasing net/http package</p>
				<ul>
					<li><a href="/about">About Page</a></li>
					<li><a href="/api/users">API Users</a></li>
					<li><a href="/health">Health Check</a></li>
				</ul>
			</body>
		</html>
	`
	fmt.Fprint(w, html)
}

func aboutHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "About Page\n\n")
	fmt.Fprintf(w, "Method: %s\n", r.Method)
	fmt.Fprintf(w, "URL: %s\n", r.URL.Path)
	fmt.Fprintf(w, "Host: %s\n", r.Host)
	fmt.Fprintf(w, "User-Agent: %s\n", r.UserAgent())
}

func apiHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json := fmt.Sprintf(`{
  "success": true,
  "data": {
    "users": [
      {"id": 1, "name": "Alice", "email": "alice@example.com"},
      {"id": 2, "name": "Bob", "email": "bob@example.com"}
    ]
  },
  "timestamp": %d
}`, time.Now().Unix())
	fmt.Fprint(w, json)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, `{"status": "healthy", "uptime": "running"}`)
}

// Middleware for logging
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("→ %s %s", r.Method, r.URL.Path)
		next(w, r)
		log.Printf("← %s %s completed in %v", r.Method, r.URL.Path, time.Since(start))
	}
}

// HTTP client request helper
func makeHTTPRequest(url string) {
	resp, err := http.Get(url)
	if err != nil {
		log.Printf("❌ Error making request to %s: %v", url, err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	log.Printf("✓ Response from %s (Status: %d):\n%s\n", url, resp.StatusCode, string(body))
}
