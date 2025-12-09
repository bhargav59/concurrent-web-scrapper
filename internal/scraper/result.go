package scraper

// Result represents the result of scraping a URL (unified type for export)
type Result struct {
	URL         string                 `json:"url"`
	Title       string                 `json:"title"`
	StatusCode  int                    `json:"status_code"`
	ContentType string                 `json:"content_type"`
	Data        map[string]interface{} `json:"data"`
	Error       string                 `json:"error,omitempty"`
}
