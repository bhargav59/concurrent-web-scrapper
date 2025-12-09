# Golang Concurrent Web Scraper

A high-performance, concurrent web scraper built in Go that fetches and extracts data from multiple websites in parallel using goroutines and channels.

## Features

- 🚀 **Parallel HTTP Requests** - Configurable worker pool for concurrent scraping
- 🔄 **Retry with Backoff** - Exponential backoff retry strategy for failed requests
- 🤖 **Robots.txt Support** - Optional compliance with robots.txt rules
- 📊 **Multiple Export Formats** - Export results to JSON or CSV
- 🎯 **Configurable Extraction** - CSS selector-based data extraction
- 📝 **Detailed Logging** - Progress tracking with success/failure rates
- ⚡ **Rate Limiting** - Configurable rate limiting to avoid overwhelming servers
- 🔀 **User-Agent Rotation** - Random user-agent rotation for each request

## Installation

```bash
# Clone the repository
git clone https://github.com/bhargav59/concurrent-web-scrapper.git
cd concurrent-web-scrapper

# Build the binary
go build -o webscraper ./cmd/scraper

# Or install directly
go install ./cmd/scraper
```

## Quick Start

```bash
# Scrape a single URL
./webscraper -u https://example.com

# Scrape multiple URLs from a file
./webscraper -f urls.txt -c 20 -o results.json

# Export to CSV
./webscraper -f urls.txt --format csv -o results.csv

# With verbose logging
./webscraper -f urls.txt -v

# Respect robots.txt
./webscraper -f urls.txt --respect-robots
```

## CLI Options

| Flag | Short | Description | Default |
|------|-------|-------------|---------|
| `--url` | `-u` | Single URL to scrape | - |
| `--urls` | `-f` | Path to file containing URLs | - |
| `--concurrency` | `-c` | Number of concurrent workers | 10 |
| `--output` | `-o` | Output file path | results.json |
| `--format` | - | Output format (json/csv) | json |
| `--config` | - | Path to config file (YAML) | - |
| `--respect-robots` | - | Respect robots.txt rules | false |
| `--verbose` | `-v` | Enable verbose logging | false |
| `--timeout` | - | HTTP timeout in seconds | 30 |
| `--retries` | - | Max retries per URL | 3 |

## Configuration

Create a `config.yaml` file:

```yaml
workers: 20
timeout: 30s
max_retries: 3

extractors:
  - name: title
    selector: title
    
  - name: meta_description
    selector: meta[name=description]
    attribute: content
    
  - name: h1_headings
    selector: h1
    multiple: true
    
  - name: links
    selector: a[href]
    attribute: href
    multiple: true

respect_robots: false
output_format: json
```

Use with: `./webscraper -f urls.txt --config config.yaml`

## URL File Format

Create a text file with one URL per line:

```text
# This is a comment
https://example.com
https://httpbin.org/html
https://golang.org
```

## Output Format

### JSON Output

```json
[
  {
    "url": "https://example.com",
    "title": "Example Domain",
    "status_code": 200,
    "content_type": "text/html",
    "data": {
      "title": "Example Domain",
      "h1_headings": ["Example Domain"],
      "links": ["https://www.iana.org/domains/example"]
    }
  }
]
```

### CSV Output

| url | title | status_code | content_type | data | error |
|-----|-------|-------------|--------------|------|-------|
| https://example.com | Example Domain | 200 | text/html | {...} | |

## Performance

- Scrapes **100+ URLs in under 60 seconds** with default settings
- Achieves **95%+ success rate** on reliable URLs
- Memory efficient with streaming processing
- Graceful shutdown on interrupt signals

## Project Structure

```
├── cmd/
│   └── scraper/
│       └── main.go           # CLI entry point
├── internal/
│   ├── config/
│   │   └── config.go         # Configuration management
│   ├── export/
│   │   ├── json.go           # JSON exporter
│   │   └── csv.go            # CSV exporter
│   ├── parser/
│   │   └── parser.go         # HTML parsing
│   ├── robots/
│   │   └── robots.go         # robots.txt handler
│   └── scraper/
│       ├── client.go         # HTTP client with retry
│       ├── scraper.go        # Main orchestration
│       └── worker.go         # Worker pool
├── pkg/
│   └── logger/
│       └── logger.go         # Structured logging
├── config.yaml               # Default config
├── sample_urls.txt           # Sample URLs
└── README.md
```

## Running Tests

```bash
# Run all tests
go test ./... -v

# Run with coverage
go test ./... -cover

# Run with race detector
go test ./... -race
```

## License

MIT License

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
