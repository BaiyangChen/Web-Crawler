package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func makeBenchServer() *httptest.Server {
	// test HTML content and robots.txt
	html := "<html><body>Hello benchmark performance testing page</body></html>"
	robots := "User-agent: *\nAllow: /"
	// create a test server that serves the HTML content and robots.txt
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.Write([]byte(robots))
			return
		}
		w.Write([]byte(html))
	}))

	return server
}

func BenchmarkCrawl1(b *testing.B) {
	// create a test server that serves the HTML content and robots.txt
	server := makeBenchServer()
	defer server.Close()
	// test URL
	url := []string{server.URL + "/index.html"}
	// run benchmark
	for i := 0; i < b.N; i++ {
		Crawl(url)
	}
}

func BenchmarkCrawl2(b *testing.B) {
	// create a test server that serves the HTML content and robots.txt
	server := makeBenchServer()
	defer server.Close()
	// test 2 URLs
	url := []string{server.URL + "/index.html", server.URL + "/public/index.html"}
	// run benchmark
	for i := 0; i < b.N; i++ {
		Crawl(url)
	}
}

func BenchmarkCrawl4(b *testing.B) {
	// create a test server that serves the HTML content and robots.txt
	server := makeBenchServer()
	defer server.Close()
	// test 4 URLs
	url := []string{server.URL + "/a.html", server.URL + "/b.html", server.URL + "/c.html", server.URL + "/d.html"}
	// run benchmark
	for i := 0; i < b.N; i++ {
		Crawl(url)
	}
}

func BenchmarkCrawl8(b *testing.B) {
	// create a test server that serves the HTML content and robots.txt
	server := makeBenchServer()
	defer server.Close()
	// test 8 URLs
	url := []string{server.URL + "/a.html", server.URL + "/b.html", server.URL + "/c.html", server.URL + "/d.html", server.URL + "/e.html", server.URL + "/f.html", server.URL + "/g.html", server.URL + "/h.html"}
	// run benchmark
	for i := 0; i < b.N; i++ {
		Crawl(url)
	}
}
