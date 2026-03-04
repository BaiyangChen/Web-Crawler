package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/temoto/robotstxt"
	"golang.org/x/net/html"
)

type Result struct {
	URL   string
	Count int
	Err   error
}

var client = &http.Client{
	Timeout: 10 * time.Second,
}

func Crawl(urls []string) int {
	// Limit concurrency with a worker pool
	numWorkers := 2
	if len(urls) < numWorkers {
		numWorkers = len(urls)
	}

	urlCh := make(chan string, len(urls))
	resultCh := make(chan Result, len(urls))
	var wg sync.WaitGroup
	var mu sync.Mutex
	total := 0

	// start worker goroutines
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for url := range urlCh {
				// check robots.txt
				if err := checkRobots(url); err != nil {
					resultCh <- Result{URL: url, Count: 0, Err: err}
					return
				}

				// fetch HTML content
				html, err := fetch(url)
				if err != nil {
					resultCh <- Result{URL: url, Count: 0, Err: err}
					return
				}

				// extract text and words
				text := extractText(html)
				// count words
				count := countwords(text)
				// send result to channel
				resultCh <- Result{URL: url, Count: count, Err: nil}
			}
		}()
	}
	// send urls to channel
	go func() {
		for _, url := range urls {
			urlCh <- url
		}
		close(urlCh)
	}()

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// aggregate results
	for count := range resultCh {
		if count.Err == nil {
			mu.Lock()
			total += count.Count
			mu.Unlock()
		}
	}

	return total
}

func countwords(st string) int {
	words := strings.Fields(st)
	return len(words)
}

func fetch(url string) (string, error) {
	// create HTTP request
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("Failed to create request: %w", err)
	}

	// send request
	resp, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("Failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	// check status code
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Failed to fetch URL: status code %d", resp.StatusCode)
	}

	// read response body
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("Failed to read response body: %w", err)
	}

	return string(data), nil
}

var robotsCache = make(map[string]*robotstxt.RobotsData)
var robotsMu sync.Mutex

func checkRobots(rawUrl string) error {
	// parse url
	u, err := url.Parse(rawUrl)
	if err != nil {
		return fmt.Errorf("Invalid URL: %w", err)
	}

	// Get robots.txt url
	robotsURL := fmt.Sprintf("%s://%s/robots.txt", u.Scheme, u.Host)

	// fetch robots.txt
	resp, err := http.Get(robotsURL)
	if err != nil {
		return fmt.Errorf("Failed to fetch robots.txt: %w", err)
	}
	defer resp.Body.Close()

	// check status code
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Failed to fetch robots.txt: status code %d", resp.StatusCode)
	}

	// read robots.txt content
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("Failed to read robots.txt: %w", err)
	}

	// parse robots.txt
	robots, err := robotstxt.FromBytes(data)
	if err != nil {
		return fmt.Errorf("Failed to parse robots.txt: %w", err)
	}

	// check if crawling is allowed
	g := robots.FindGroup("*")
	if !g.Test(u.Path) {
		return fmt.Errorf("Crawling disallowed by robots.txt")
	}

	return nil
}

func extractText(content string) string {
	// parse HTML
	doc, err := html.Parse(strings.NewReader(content))
	if err != nil {
		return ""
	}

	var sb strings.Builder

	// recursive function to traverse HTML nodes
	var walker func(*html.Node)
	walker = func(n *html.Node) {
		if n.Type == html.ElementNode && (n.Data == "script" || n.Data == "style") {
			return
		}
		if n.Type == html.TextNode {
			sb.WriteString(n.Data)
			sb.WriteRune(' ')
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walker(c)
		}
	}

	walker(doc)
	return strings.Join(strings.Fields(sb.String()), " ")
}

func main() {
	urls := []string{"https://www.google.com", "https://golang.org", "https://www.github.com"}

	fmt.Println("Starting crawler...")
	total := Crawl(urls)

	fmt.Printf("Total words found: %d\n", total)
}
