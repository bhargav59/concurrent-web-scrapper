package config

import (
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds all configuration options for the scraper
type Config struct {
	// Input options
	URLs    []string `yaml:"urls"`
	URLFile string   `yaml:"url_file"`

	// Concurrency settings
	Workers    int           `yaml:"workers"`
	RateLimit  time.Duration `yaml:"rate_limit"`
	Timeout    time.Duration `yaml:"timeout"`
	MaxRetries int           `yaml:"max_retries"`

	// Output settings
	OutputFile   string `yaml:"output_file"`
	OutputFormat string `yaml:"output_format"` // json or csv

	// Extraction rules
	Extractors []Extractor `yaml:"extractors"`

	// Behavior options
	RespectRobots bool     `yaml:"respect_robots"`
	UserAgents    []string `yaml:"user_agents"`
	Verbose       bool     `yaml:"verbose"`
}

// Extractor defines a data extraction rule using CSS selectors
type Extractor struct {
	Name      string `yaml:"name"`
	Selector  string `yaml:"selector"`
	Attribute string `yaml:"attribute"` // Optional: attribute to extract, defaults to text
	Multiple  bool   `yaml:"multiple"`  // Whether to extract multiple matches
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		Workers:      10,
		RateLimit:    100 * time.Millisecond,
		Timeout:      30 * time.Second,
		MaxRetries:   3,
		OutputFile:   "results.json",
		OutputFormat: "json",
		Extractors: []Extractor{
			{Name: "title", Selector: "title", Multiple: false},
			{Name: "meta_description", Selector: "meta[name=description]", Attribute: "content", Multiple: false},
			{Name: "h1", Selector: "h1", Multiple: true},
			{Name: "links", Selector: "a[href]", Attribute: "href", Multiple: true},
		},
		RespectRobots: false,
		UserAgents: []string{
			"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
			"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
			"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		},
		Verbose: false,
	}
}

// LoadFromFile loads configuration from a YAML file
func LoadFromFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	config := DefaultConfig()
	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, err
	}

	return config, nil
}

// LoadURLsFromFile reads URLs from a text file (one URL per line)
func LoadURLsFromFile(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")
	urls := make([]string, 0, len(lines))

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			urls = append(urls, line)
		}
	}

	return urls, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if len(c.URLs) == 0 && c.URLFile == "" {
		return ErrNoURLs
	}
	if c.Workers < 1 {
		c.Workers = 1
	}
	if c.Workers > 100 {
		c.Workers = 100
	}
	if c.Timeout < time.Second {
		c.Timeout = 30 * time.Second
	}
	if c.MaxRetries < 0 {
		c.MaxRetries = 3
	}
	if c.OutputFormat != "json" && c.OutputFormat != "csv" {
		c.OutputFormat = "json"
	}
	return nil
}

// Error types
type ConfigError string

func (e ConfigError) Error() string { return string(e) }

const (
	ErrNoURLs ConfigError = "no URLs provided: use -u flag, -urls flag, or specify in config"
)
