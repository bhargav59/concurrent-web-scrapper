package robots

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/temoto/robotstxt"
)

// Checker handles robots.txt parsing and URL checking
type Checker struct {
	mu        sync.RWMutex
	cache     map[string]*robotstxt.RobotsData
	client    *http.Client
	userAgent string
}

// NewChecker creates a new robots.txt checker
func NewChecker(userAgent string, timeout time.Duration) *Checker {
	return &Checker{
		cache:     make(map[string]*robotstxt.RobotsData),
		userAgent: userAgent,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// IsAllowed checks if the given URL is allowed by robots.txt
func (c *Checker) IsAllowed(targetURL string) (bool, error) {
	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return false, fmt.Errorf("failed to parse URL: %w", err)
	}

	robotsData, err := c.getRobotsData(parsedURL)
	if err != nil {
		// If we can't fetch robots.txt, assume allowed
		return true, nil
	}

	return robotsData.TestAgent(parsedURL.Path, c.userAgent), nil
}

// getRobotsData fetches and caches robots.txt for a domain
func (c *Checker) getRobotsData(parsedURL *url.URL) (*robotstxt.RobotsData, error) {
	domain := fmt.Sprintf("%s://%s", parsedURL.Scheme, parsedURL.Host)

	// Check cache first
	c.mu.RLock()
	if data, ok := c.cache[domain]; ok {
		c.mu.RUnlock()
		return data, nil
	}
	c.mu.RUnlock()

	// Fetch robots.txt
	robotsURL := fmt.Sprintf("%s/robots.txt", domain)
	resp, err := c.client.Get(robotsURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch robots.txt: %w", err)
	}
	defer resp.Body.Close()

	// If robots.txt doesn't exist, allow everything
	if resp.StatusCode == http.StatusNotFound {
		data := &robotstxt.RobotsData{}
		c.mu.Lock()
		c.cache[domain] = data
		c.mu.Unlock()
		return data, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("robots.txt returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read robots.txt: %w", err)
	}

	data, err := robotstxt.FromBytes(body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse robots.txt: %w", err)
	}

	// Cache the result
	c.mu.Lock()
	c.cache[domain] = data
	c.mu.Unlock()

	return data, nil
}

// ClearCache clears the robots.txt cache
func (c *Checker) ClearCache() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache = make(map[string]*robotstxt.RobotsData)
}
