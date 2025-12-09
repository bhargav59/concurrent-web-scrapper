package scraper

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/bhargav59/concurrent-web-scrapper/internal/config"
	"github.com/bhargav59/concurrent-web-scrapper/internal/parser"
	"github.com/bhargav59/concurrent-web-scrapper/pkg/logger"
)

// Crawler handles recursive website crawling
type Crawler struct {
	config       *config.Config
	client       *HTTPClient
	parser       *parser.Parser
	log          *logger.Logger
	visited      map[string]bool
	visitedMu    sync.RWMutex
	results      []*parser.Result
	resultsMu    sync.Mutex
	downloadDir  string
	maxDepth     int
	maxPages     int
	downloadPDFs bool
	sameDomain   bool
	seedDomain   string
	urlFilter    string // Filter URLs containing this string
	pageCount    int
	pdfCount     int
}

// CrawlOptions configures the crawler behavior
type CrawlOptions struct {
	MaxDepth     int
	MaxPages     int
	DownloadPDFs bool
	DownloadDir  string
	SameDomain   bool
	URLFilter    string // Only crawl URLs containing this string
}

// NewCrawler creates a new crawler instance
func NewCrawler(cfg *config.Config, log *logger.Logger, opts CrawlOptions) *Crawler {
	client := NewHTTPClient(cfg.Timeout, cfg.MaxRetries, cfg.UserAgents)
	p := parser.NewParser(cfg.Extractors)

	if opts.MaxDepth == 0 {
		opts.MaxDepth = 3
	}
	if opts.MaxPages == 0 {
		opts.MaxPages = 500
	}
	if opts.DownloadDir == "" {
		opts.DownloadDir = "downloads"
	}

	return &Crawler{
		config:       cfg,
		client:       client,
		parser:       p,
		log:          log,
		visited:      make(map[string]bool),
		maxDepth:     opts.MaxDepth,
		maxPages:     opts.MaxPages,
		downloadPDFs: opts.DownloadPDFs,
		downloadDir:  opts.DownloadDir,
		sameDomain:   opts.SameDomain,
		urlFilter:    opts.URLFilter,
	}
}

// Crawl starts crawling from the seed URL
func (c *Crawler) Crawl(ctx context.Context, seedURL string) ([]*parser.Result, error) {
	parsedSeed, err := url.Parse(seedURL)
	if err != nil {
		return nil, fmt.Errorf("invalid seed URL: %w", err)
	}
	c.seedDomain = parsedSeed.Host

	// Create download directory
	if c.downloadPDFs {
		if err := os.MkdirAll(filepath.Join(c.downloadDir, "pdfs"), 0755); err != nil {
			return nil, fmt.Errorf("failed to create download directory: %w", err)
		}
		if err := os.MkdirAll(filepath.Join(c.downloadDir, "html"), 0755); err != nil {
			return nil, fmt.Errorf("failed to create html directory: %w", err)
		}
	}

	c.log.Info("Starting crawl from %s (max depth: %d, max pages: %d)", seedURL, c.maxDepth, c.maxPages)
	if c.urlFilter != "" {
		c.log.Info("Filtering URLs containing: %s", c.urlFilter)
	}

	// Start crawling
	c.crawlPage(ctx, seedURL, 0)

	c.log.Info("Crawl complete. Pages: %d, PDFs downloaded: %d", c.pageCount, c.pdfCount)

	return c.results, nil
}

// crawlPage recursively crawls a single page
func (c *Crawler) crawlPage(ctx context.Context, pageURL string, depth int) {
	// Check context cancellation
	select {
	case <-ctx.Done():
		return
	default:
	}

	// Check limits
	if depth > c.maxDepth {
		return
	}

	c.visitedMu.Lock()
	if c.pageCount >= c.maxPages {
		c.visitedMu.Unlock()
		return
	}

	// Normalize URL
	normalizedURL := c.normalizeURL(pageURL)
	if c.visited[normalizedURL] {
		c.visitedMu.Unlock()
		return
	}
	c.visited[normalizedURL] = true
	c.pageCount++
	c.visitedMu.Unlock()

	// Check if it's a PDF
	if strings.HasSuffix(strings.ToLower(pageURL), ".pdf") {
		if c.downloadPDFs {
			c.downloadPDF(ctx, pageURL)
		}
		return
	}

	c.log.Debug("[Depth %d] Crawling: %s", depth, pageURL)

	// Fetch the page
	resp, err := c.client.Get(ctx, pageURL)
	if err != nil {
		c.log.Error("Failed to fetch %s: %v", pageURL, err)
		return
	}

	// Check content type
	contentType := strings.ToLower(resp.ContentType)
	if strings.Contains(contentType, "application/pdf") {
		if c.downloadPDFs {
			c.downloadPDF(ctx, pageURL)
		}
		return
	}

	// Parse HTML
	result, err := c.parser.Parse(resp.Body, pageURL)
	if err != nil {
		c.log.Error("Failed to parse %s: %v", pageURL, err)
		return
	}
	result.StatusCode = resp.StatusCode
	result.ContentType = resp.ContentType

	// Save result
	c.resultsMu.Lock()
	c.results = append(c.results, result)
	c.resultsMu.Unlock()

	// Save HTML content
	if c.downloadPDFs {
		c.saveHTML(pageURL, resp.Body, result.Title)
	}

	c.log.IncrementSuccess()

	// Extract and queue links
	links, _ := c.parser.ExtractLinks(resp.Body, pageURL)
	
	// Also check for PDF links in the page
	for _, link := range links {
		absoluteURL := c.resolveURL(pageURL, link)
		if absoluteURL == "" {
			continue
		}

		// Download PDFs immediately
		if strings.HasSuffix(strings.ToLower(absoluteURL), ".pdf") {
			if c.downloadPDFs && !c.isVisited(absoluteURL) {
				c.markVisited(absoluteURL)
				c.downloadPDF(ctx, absoluteURL)
			}
			continue
		}

		// Check if we should follow this link
		if c.shouldFollow(absoluteURL) {
			// Add small delay to be respectful
			time.Sleep(c.config.RateLimit)
			c.crawlPage(ctx, absoluteURL, depth+1)
		}
	}
}

// shouldFollow checks if we should follow a URL
func (c *Crawler) shouldFollow(urlStr string) bool {
	parsed, err := url.Parse(urlStr)
	if err != nil {
		return false
	}

	// Same domain check
	if c.sameDomain && parsed.Host != c.seedDomain {
		return false
	}

	// URL filter check
	if c.urlFilter != "" && !strings.Contains(urlStr, c.urlFilter) {
		return false
	}

	// Skip common non-content URLs
	skip := []string{
		"/wp-admin", "/wp-login", "/feed", "/comments",
		"#", "javascript:", "mailto:", "tel:",
		".jpg", ".jpeg", ".png", ".gif", ".svg", ".ico",
		".css", ".js", ".woff", ".woff2", ".ttf",
	}
	for _, s := range skip {
		if strings.Contains(strings.ToLower(urlStr), s) {
			return false
		}
	}

	return true
}

// resolveURL converts a relative URL to absolute
func (c *Crawler) resolveURL(baseURL, href string) string {
	if href == "" || href == "#" {
		return ""
	}

	base, err := url.Parse(baseURL)
	if err != nil {
		return ""
	}

	ref, err := url.Parse(href)
	if err != nil {
		return ""
	}

	resolved := base.ResolveReference(ref)
	return resolved.String()
}

// normalizeURL normalizes a URL for deduplication
func (c *Crawler) normalizeURL(urlStr string) string {
	parsed, err := url.Parse(urlStr)
	if err != nil {
		return urlStr
	}
	// Remove fragment and trailing slash
	parsed.Fragment = ""
	path := strings.TrimSuffix(parsed.Path, "/")
	parsed.Path = path
	return parsed.String()
}

// isVisited checks if a URL has been visited
func (c *Crawler) isVisited(urlStr string) bool {
	c.visitedMu.RLock()
	defer c.visitedMu.RUnlock()
	return c.visited[c.normalizeURL(urlStr)]
}

// markVisited marks a URL as visited
func (c *Crawler) markVisited(urlStr string) {
	c.visitedMu.Lock()
	defer c.visitedMu.Unlock()
	c.visited[c.normalizeURL(urlStr)] = true
}

// downloadPDF downloads a PDF file
func (c *Crawler) downloadPDF(ctx context.Context, pdfURL string) {
	c.log.Info("Downloading PDF: %s", pdfURL)

	req, err := http.NewRequestWithContext(ctx, "GET", pdfURL, nil)
	if err != nil {
		c.log.Error("Failed to create request for PDF: %v", err)
		return
	}
	req.Header.Set("User-Agent", c.client.GetUserAgent())

	httpClient := &http.Client{Timeout: 60 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		c.log.Error("Failed to download PDF %s: %v", pdfURL, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.log.Error("PDF download failed with status %d: %s", resp.StatusCode, pdfURL)
		return
	}

	// Generate filename from URL
	parsed, _ := url.Parse(pdfURL)
	filename := filepath.Base(parsed.Path)
	if filename == "" || filename == "/" {
		filename = "document.pdf"
	}
	if !strings.HasSuffix(strings.ToLower(filename), ".pdf") {
		filename += ".pdf"
	}

	// Save file
	filePath := filepath.Join(c.downloadDir, "pdfs", filename)
	file, err := os.Create(filePath)
	if err != nil {
		c.log.Error("Failed to create file %s: %v", filePath, err)
		return
	}
	defer file.Close()

	written, err := io.Copy(file, resp.Body)
	if err != nil {
		c.log.Error("Failed to write PDF %s: %v", filePath, err)
		return
	}

	c.pdfCount++
	c.log.Info("Saved PDF: %s (%d bytes)", filename, written)
}

// saveHTML saves the HTML content to a file
func (c *Crawler) saveHTML(pageURL, content, title string) {
	parsed, _ := url.Parse(pageURL)
	
	// Create filename from URL path
	path := strings.TrimPrefix(parsed.Path, "/")
	path = strings.TrimSuffix(path, "/")
	if path == "" {
		path = "index"
	}
	
	// Sanitize filename
	path = strings.ReplaceAll(path, "/", "_")
	filename := path + ".html"

	filePath := filepath.Join(c.downloadDir, "html", filename)
	
	// Add title as comment at top
	htmlContent := fmt.Sprintf("<!-- Title: %s -->\n<!-- URL: %s -->\n%s", title, pageURL, content)
	
	if err := os.WriteFile(filePath, []byte(htmlContent), 0644); err != nil {
		c.log.Error("Failed to save HTML %s: %v", filePath, err)
		return
	}

	c.log.Debug("Saved HTML: %s", filename)
}
