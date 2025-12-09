package scraper

import (
	"context"
	"sync"
	"time"

	"github.com/bhargav59/concurrent-web-scrapper/internal/config"
	"github.com/bhargav59/concurrent-web-scrapper/internal/parser"
	"github.com/bhargav59/concurrent-web-scrapper/internal/robots"
	"github.com/bhargav59/concurrent-web-scrapper/pkg/logger"
)

// Scraper orchestrates the concurrent web scraping
type Scraper struct {
	config       *config.Config
	client       *HTTPClient
	parser       *parser.Parser
	robotChecker *robots.Checker
	log          *logger.Logger
}

// New creates a new Scraper instance
func New(cfg *config.Config, log *logger.Logger) *Scraper {
	client := NewHTTPClient(cfg.Timeout, cfg.MaxRetries, cfg.UserAgents)
	p := parser.NewParser(cfg.Extractors)

	var robotChecker *robots.Checker
	if cfg.RespectRobots {
		robotChecker = robots.NewChecker(client.GetUserAgent(), cfg.Timeout)
	}

	return &Scraper{
		config:       cfg,
		client:       client,
		parser:       p,
		robotChecker: robotChecker,
		log:          log,
	}
}

// Run executes the scraping process for all URLs
func (s *Scraper) Run(ctx context.Context, urls []string) ([]*parser.Result, error) {
	s.log.SetTotal(len(urls))
	s.log.Info("Starting scrape of %d URLs with %d workers", len(urls), s.config.Workers)

	// Create check function for robots.txt
	var checkRobot func(string) bool
	if s.robotChecker != nil {
		checkRobot = func(url string) bool {
			allowed, _ := s.robotChecker.IsAllowed(url)
			return allowed
		}
	}

	// Create worker pool
	pool := NewWorkerPool(s.config.Workers, s.client, s.parser, s.log, checkRobot)

	// Start workers
	pool.Start(ctx)

	// Collect results in a separate goroutine
	var results []*parser.Result
	var resultsMu sync.Mutex
	done := make(chan struct{})

	go func() {
		for result := range pool.Results() {
			resultsMu.Lock()
			results = append(results, result)
			resultsMu.Unlock()
		}
		close(done)
	}()

	// Submit all jobs with rate limiting
	go func() {
		ticker := time.NewTicker(s.config.RateLimit)
		defer ticker.Stop()

		for i, url := range urls {
			select {
			case <-ctx.Done():
				pool.Close()
				return
			default:
				pool.Submit(Job{URL: url})
				s.log.Debug("Submitted job %d/%d: %s", i+1, len(urls), url)

				// Rate limiting
				if s.config.RateLimit > 0 && i < len(urls)-1 {
					<-ticker.C
				}
			}
		}
		pool.Close()
	}()

	// Wait for all results
	<-done

	s.log.Info("Scraping complete")
	s.log.PrintFinalSummary()

	return results, nil
}

// ScrapeOne scrapes a single URL
func (s *Scraper) ScrapeOne(ctx context.Context, url string) (*parser.Result, error) {
	// Check robots.txt if enabled
	if s.robotChecker != nil {
		allowed, err := s.robotChecker.IsAllowed(url)
		if err != nil {
			s.log.Warn("Failed to check robots.txt for %s: %v", url, err)
		} else if !allowed {
			return &parser.Result{
				URL:   url,
				Error: "blocked by robots.txt",
			}, nil
		}
	}

	// Fetch the page
	resp, err := s.client.Get(ctx, url)
	if err != nil {
		return &parser.Result{
			URL:   url,
			Error: err.Error(),
		}, err
	}

	// Parse the content
	result, err := s.parser.Parse(resp.Body, url)
	if err != nil {
		return &parser.Result{
			URL:        url,
			StatusCode: resp.StatusCode,
			Error:      err.Error(),
		}, err
	}

	result.StatusCode = resp.StatusCode
	result.ContentType = resp.ContentType

	return result, nil
}
