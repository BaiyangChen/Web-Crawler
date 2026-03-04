package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCountWords(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"", 0},
		{"hello world", 2},
		{"   spaced   out   words   ", 3},
		{"Bonjour le monde", 3},
		{"hello\nworld\ttest", 3},
	}

	for _, tt := range tests {
		result := countwords(tt.input)
		if result != tt.expected {
			t.Errorf("countWords(%q) = %d; want %d",
				tt.input, result, tt.expected)
		}
	}
}

// helper function to check if a string contains a substring
func contains(s, sub string) bool {
	return strings.Contains(s, sub)
}

func TestExtractText(t *testing.T) {
	// test HTML content
	html := `
		<html>
			<head><title>Hello</title></head>
			<body>
				<h1>Title</h1>
				<p>This is <b>bold</b> text.</p>
				<script>console.log("ignore")</script>
			</body>
		</html>
		`
	text := extractText(html)

	// check extracted text
	if !contains(text, "Title") {
		t.Errorf("Expected 'Title' in extracted text, got: %q", text)
	}
	if !contains(text, "This is bold text.") {
		t.Errorf("Expected 'This is bold text.' in extracted text, got: %q", text)
	}
	if contains(text, "console.log") {
		t.Errorf("Expected 'console.log' to be ignored in extracted text, got: %q", text)
	}
}

func TestFetchSuccess(t *testing.T) {
	// create a test server that returns a fixed response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello World"))
	}))
	defer server.Close()

	data, err := fetch(server.URL)

	// check for errors
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	// check response data
	if !contains(data, "Hello") {
		t.Errorf("Expected 'Hello' in fetched data, got: %q", data)
	}
}

func TestFetchBadURL(t *testing.T) {
	// test fetching an invalid URL
	_, err := fetch("http://bad^url")
	if err == nil {
		t.Errorf("Expected error for invalid URL")
	}
}

func TestFetchStatusError(t *testing.T) {
	// create a test server that returns a non-200 status code
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad", http.StatusForbidden)
	}))

	defer server.Close()
	// test fetching the URL
	_, err := fetch(server.URL)
	if err == nil {
		t.Errorf("Expected error for non-200 status code")
	}
}

func TestCheckRobotsAllow(t *testing.T) {
	robots := "User-agent: *\nAllow: /"
	// create a test server that serves the robots.txt content
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.Write([]byte(robots))
		}
	}))

	defer server.Close()
	// test checking robots.txt for an allowed path
	err := checkRobots(server.URL + "/index.html")
	if err != nil {
		t.Errorf("Expected no error for allowed path, got: %v", err)
	}
}

func TestCheckRobotsDisallow(t *testing.T) {
	robots := "User-agent: *\nDisallow: /private"
	// create a test server that serves the robots.txt content
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.Write([]byte(robots))
		}
	}))

	defer server.Close()
	// test checking robots.txt for a disallowed path
	err := checkRobots(server.URL + "/private/index.html")
	if err == nil {
		t.Errorf("Expected error for disallowed path")
	}
}

func TestWorker(t *testing.T) {
	html := "<html><body>Hello worker</body></html>"
	robots := "User-agent: *\nAllow: /"

	// create a test server that serves the HTML content and robots.txt
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.Write([]byte(robots))
			return
		}
		w.Write([]byte(html))
	}))
	defer server.Close()

	// check worker result
	urls := []string{server.URL}
	total := Crawl(urls)
	if total != 2 {
		t.Errorf("Expected total words = 2, got %d", total)
	}
}

func TestCrawl(t *testing.T) {
	// create test servers with different HTML content and robots.txt
	html1 := "<html><body>Hello world</body></html>"
	html2 := "<html><body>Goodbye world</body></html>"
	robots := "User-agent: *\nAllow: /"

	// create two test servers that serve the HTML content and robots.txt
	server1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.Write([]byte(robots))
			return
		}
		w.Write([]byte(html1))
	}))
	defer server1.Close()

	server2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.Write([]byte(robots))
			return
		}
		w.Write([]byte(html2))
	}))
	defer server2.Close()

	urls := []string{server1.URL, server2.URL}

	// run crawl function
	total := Crawl(urls)

	if total != 4 {
		t.Errorf("Expected total words = 4, got %d", total)
	}
}
