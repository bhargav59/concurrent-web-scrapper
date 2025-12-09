package scraper

import (
	"context"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"
)

// HTTPClient handles HTTP requests with retry logic and user-agent rotation
type HTTPClient struct {
	client     *http.Client
	userAgents []string
	maxRetries int
	rng        *rand.Rand
}

// Response represents an HTTP response
type Response struct {
	StatusCode  int
	Body        string
	ContentType string
	Headers     http.Header
}

// NewHTTPClient creates a new HTTP client with retry capabilities
func NewHTTPClient(timeout time.Duration, maxRetries int, userAgents []string) *HTTPClient {
	return &HTTPClient{
		client: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
		userAgents: userAgents,
		maxRetries: maxRetries,
		rng:        rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Get performs an HTTP GET request with retries and exponential backoff
func (c *HTTPClient) Get(ctx context.Context, url string) (*Response, error) {
	var lastErr error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff: 1s, 2s, 4s...
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			// Add jitter
			jitter := time.Duration(c.rng.Int63n(int64(backoff / 2)))
			sleepTime := backoff + jitter

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(sleepTime):
			}
		}

		resp, err := c.doRequest(ctx, url)
		if err == nil {
			return resp, nil
		}

		lastErr = err

		// Don't retry on context cancellation
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		// Don't retry on 4xx errors (except 429)
		if resp != nil && resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != 429 {
			return resp, fmt.Errorf("client error: %d", resp.StatusCode)
		}
	}

	return nil, fmt.Errorf("max retries exceeded: %w", lastErr)
}

// doRequest performs a single HTTP request
func (c *HTTPClient) doRequest(ctx context.Context, url string) (*Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set random user agent
	if len(c.userAgents) > 0 {
		ua := c.userAgents[c.rng.Intn(len(c.userAgents))]
		req.Header.Set("User-Agent", ua)
	}

	// Set common headers
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")
	req.Header.Set("Connection", "keep-alive")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	response := &Response{
		StatusCode:  resp.StatusCode,
		Body:        string(body),
		ContentType: resp.Header.Get("Content-Type"),
		Headers:     resp.Header,
	}

	// Check for error status codes
	if resp.StatusCode >= 400 {
		return response, fmt.Errorf("HTTP error: %d", resp.StatusCode)
	}

	return response, nil
}

// GetUserAgent returns a random user agent from the list
func (c *HTTPClient) GetUserAgent() string {
	if len(c.userAgents) == 0 {
		return "WebScraper/1.0"
	}
	return c.userAgents[c.rng.Intn(len(c.userAgents))]
}
