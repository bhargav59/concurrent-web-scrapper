package parser

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/bhargav59/concurrent-web-scrapper/internal/config"
)

// Result holds the extracted data from a page
type Result struct {
	URL         string                 `json:"url"`
	Title       string                 `json:"title"`
	StatusCode  int                    `json:"status_code"`
	ContentType string                 `json:"content_type"`
	Data        map[string]interface{} `json:"data"`
	Error       string                 `json:"error,omitempty"`
}

// Parser handles HTML parsing and data extraction
type Parser struct {
	extractors []config.Extractor
}

// NewParser creates a new parser with the given extractors
func NewParser(extractors []config.Extractor) *Parser {
	return &Parser{
		extractors: extractors,
	}
}

// Parse extracts data from HTML content based on configured extractors
func (p *Parser) Parse(htmlContent string, baseURL string) (*Result, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return nil, err
	}

	result := &Result{
		URL:  baseURL,
		Data: make(map[string]interface{}),
	}

	// Extract title
	result.Title = strings.TrimSpace(doc.Find("title").First().Text())

	// Apply each extractor
	for _, ext := range p.extractors {
		value := p.extract(doc, ext)
		result.Data[ext.Name] = value
	}

	return result, nil
}

// extract applies a single extractor rule to the document
func (p *Parser) extract(doc *goquery.Document, ext config.Extractor) interface{} {
	selection := doc.Find(ext.Selector)

	if ext.Multiple {
		var values []string
		selection.Each(func(i int, s *goquery.Selection) {
			val := p.getValue(s, ext.Attribute)
			if val != "" {
				values = append(values, val)
			}
		})
		return values
	}

	// Single value extraction
	first := selection.First()
	return p.getValue(first, ext.Attribute)
}

// getValue gets the value from a selection based on the attribute
func (p *Parser) getValue(s *goquery.Selection, attribute string) string {
	if attribute == "" {
		return strings.TrimSpace(s.Text())
	}
	val, _ := s.Attr(attribute)
	return strings.TrimSpace(val)
}

// ExtractLinks extracts all links from the document
func (p *Parser) ExtractLinks(htmlContent string, baseURL string) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return nil, err
	}

	var links []string
	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if exists && href != "" {
			links = append(links, href)
		}
	})

	return links, nil
}

// ExtractMetadata extracts common metadata from HTML
func (p *Parser) ExtractMetadata(htmlContent string) map[string]string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return nil
	}

	metadata := make(map[string]string)

	// Extract common meta tags
	metaTags := []string{"description", "keywords", "author", "viewport", "robots"}
	for _, name := range metaTags {
		content, exists := doc.Find("meta[name=" + name + "]").Attr("content")
		if exists {
			metadata[name] = content
		}
	}

	// Extract OG tags
	doc.Find("meta[property^='og:']").Each(func(i int, s *goquery.Selection) {
		property, _ := s.Attr("property")
		content, _ := s.Attr("content")
		if property != "" && content != "" {
			metadata[property] = content
		}
	})

	return metadata
}
