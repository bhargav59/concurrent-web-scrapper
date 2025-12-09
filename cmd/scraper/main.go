package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/bhargav59/concurrent-web-scrapper/internal/config"
	"github.com/bhargav59/concurrent-web-scrapper/internal/export"
	"github.com/bhargav59/concurrent-web-scrapper/internal/scraper"
	"github.com/bhargav59/concurrent-web-scrapper/pkg/logger"
)

var (
	// CLI flags
	urlsFile      string
	singleURL     string
	concurrency   int
	outputFile    string
	outputFormat  string
	configFile    string
	respectRobots bool
	verbose       bool
	timeout       int
	maxRetries    int
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "webscraper",
		Short: "A concurrent web scraper built in Go",
		Long: `A high-performance, concurrent web scraper that fetches and extracts data 
from multiple websites in parallel using goroutines and channels.

Features:
  - Parallel HTTP requests with configurable concurrency
  - Configurable data extraction using CSS selectors
  - Error handling with exponential backoff retry
  - Optional robots.txt compliance
  - JSON and CSV export formats
  - Detailed progress logging`,
		RunE: run,
	}

	// Define flags
	rootCmd.Flags().StringVarP(&urlsFile, "urls", "f", "", "Path to file containing URLs (one per line)")
	rootCmd.Flags().StringVarP(&singleURL, "url", "u", "", "Single URL to scrape")
	rootCmd.Flags().IntVarP(&concurrency, "concurrency", "c", 10, "Number of concurrent workers")
	rootCmd.Flags().StringVarP(&outputFile, "output", "o", "results.json", "Output file path")
	rootCmd.Flags().StringVar(&outputFormat, "format", "json", "Output format: json or csv")
	rootCmd.Flags().StringVar(&configFile, "config", "", "Path to config file (YAML)")
	rootCmd.Flags().BoolVar(&respectRobots, "respect-robots", false, "Respect robots.txt rules")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose logging")
	rootCmd.Flags().IntVar(&timeout, "timeout", 30, "HTTP request timeout in seconds")
	rootCmd.Flags().IntVar(&maxRetries, "retries", 3, "Maximum number of retries per URL")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) error {
	// Initialize logger
	logLevel := logger.INFO
	if verbose {
		logLevel = logger.DEBUG
	}
	log := logger.New(logLevel)

	// Load or create configuration
	var cfg *config.Config
	var err error

	if configFile != "" {
		cfg, err = config.LoadFromFile(configFile)
		if err != nil {
			return fmt.Errorf("failed to load config file: %w", err)
		}
	} else {
		cfg = config.DefaultConfig()
	}

	// Override with CLI flags
	if concurrency > 0 {
		cfg.Workers = concurrency
	}
	if outputFile != "" {
		cfg.OutputFile = outputFile
	}
	if outputFormat != "" {
		cfg.OutputFormat = outputFormat
	}
	cfg.RespectRobots = respectRobots
	cfg.Verbose = verbose
	if timeout > 0 {
		cfg.Timeout = cfg.Timeout // Keep as Duration
	}
	if maxRetries >= 0 {
		cfg.MaxRetries = maxRetries
	}

	// Collect URLs
	var urls []string

	if singleURL != "" {
		urls = append(urls, singleURL)
	}

	if urlsFile != "" {
		fileURLs, err := config.LoadURLsFromFile(urlsFile)
		if err != nil {
			return fmt.Errorf("failed to load URLs from file: %w", err)
		}
		urls = append(urls, fileURLs...)
	}

	// Add URLs from args
	urls = append(urls, args...)

	if len(urls) == 0 {
		return fmt.Errorf("no URLs provided. Use -u for single URL or -f for URL file")
	}

	log.Info("Loaded %d URLs to scrape", len(urls))

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		log.Warn("Received interrupt signal, shutting down...")
		cancel()
	}()

	// Create and run scraper
	s := scraper.New(cfg, log)
	results, err := s.Run(ctx, urls)
	if err != nil {
		return fmt.Errorf("scraping failed: %w", err)
	}

	// Export results
	log.Info("Exporting %d results to %s", len(results), cfg.OutputFile)

	if cfg.OutputFormat == "csv" {
		exporter := export.NewCSVExporter()
		if err := exporter.Export(results, cfg.OutputFile); err != nil {
			return fmt.Errorf("failed to export CSV: %w", err)
		}
	} else {
		exporter := export.NewJSONExporter(true)
		if err := exporter.Export(results, cfg.OutputFile); err != nil {
			return fmt.Errorf("failed to export JSON: %w", err)
		}
	}

	log.Info("Results saved to %s", cfg.OutputFile)

	return nil
}
