package parser

import (
	"testing"

	"github.com/bhargav59/concurrent-web-scrapper/internal/config"
)

const testHTML = `
<!DOCTYPE html>
<html>
<head>
    <title>Test Page Title</title>
    <meta name="description" content="This is a test description">
    <meta name="keywords" content="test, golang, scraper">
</head>
<body>
    <h1>Main Heading</h1>
    <h1>Another H1</h1>
    <h2>Subheading</h2>
    <p>Some paragraph text.</p>
    <a href="https://example.com">Example Link</a>
    <a href="https://golang.org">Go Link</a>
    <img src="/images/test.jpg" alt="Test Image">
</body>
</html>
`

func TestParser_Parse(t *testing.T) {
	extractors := []config.Extractor{
		{Name: "title", Selector: "title", Multiple: false},
		{Name: "description", Selector: "meta[name=description]", Attribute: "content", Multiple: false},
		{Name: "h1", Selector: "h1", Multiple: true},
		{Name: "links", Selector: "a[href]", Attribute: "href", Multiple: true},
	}

	p := NewParser(extractors)
	result, err := p.Parse(testHTML, "https://test.com")

	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	// Test title
	if result.Title != "Test Page Title" {
		t.Errorf("Expected title 'Test Page Title', got '%s'", result.Title)
	}

	// Test description extraction
	desc, ok := result.Data["description"].(string)
	if !ok || desc != "This is a test description" {
		t.Errorf("Expected description 'This is a test description', got '%v'", result.Data["description"])
	}

	// Test h1 extraction (multiple)
	h1s, ok := result.Data["h1"].([]string)
	if !ok || len(h1s) != 2 {
		t.Errorf("Expected 2 h1 headings, got %v", result.Data["h1"])
	}

	// Test links extraction
	links, ok := result.Data["links"].([]string)
	if !ok || len(links) != 2 {
		t.Errorf("Expected 2 links, got %v", result.Data["links"])
	}
}

func TestParser_ExtractLinks(t *testing.T) {
	p := NewParser(nil)
	links, err := p.ExtractLinks(testHTML, "https://test.com")

	if err != nil {
		t.Fatalf("ExtractLinks failed: %v", err)
	}

	if len(links) != 2 {
		t.Errorf("Expected 2 links, got %d", len(links))
	}

	expectedLinks := []string{"https://example.com", "https://golang.org"}
	for i, link := range links {
		if link != expectedLinks[i] {
			t.Errorf("Expected link '%s', got '%s'", expectedLinks[i], link)
		}
	}
}

func TestParser_ExtractMetadata(t *testing.T) {
	p := NewParser(nil)
	metadata := p.ExtractMetadata(testHTML)

	if metadata["description"] != "This is a test description" {
		t.Errorf("Expected description metadata, got '%s'", metadata["description"])
	}

	if metadata["keywords"] != "test, golang, scraper" {
		t.Errorf("Expected keywords metadata, got '%s'", metadata["keywords"])
	}
}

func TestParser_EmptyHTML(t *testing.T) {
	p := NewParser(nil)
	result, err := p.Parse("", "https://test.com")

	if err != nil {
		t.Fatalf("Parse failed for empty HTML: %v", err)
	}

	if result.URL != "https://test.com" {
		t.Errorf("Expected URL 'https://test.com', got '%s'", result.URL)
	}
}
