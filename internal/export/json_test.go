package export

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/bhargav59/concurrent-web-scrapper/internal/parser"
)

func TestJSONExporter_Export(t *testing.T) {
	results := []*parser.Result{
		{
			URL:        "https://example.com",
			Title:      "Example",
			StatusCode: 200,
			Data: map[string]interface{}{
				"h1": []string{"Heading 1"},
			},
		},
		{
			URL:        "https://test.com",
			Title:      "Test",
			StatusCode: 200,
			Data: map[string]interface{}{
				"h1": []string{"Test Heading"},
			},
		},
	}

	exporter := NewJSONExporter(true)
	tmpFile := "/tmp/test_export.json"
	defer os.Remove(tmpFile)

	err := exporter.Export(results, tmpFile)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	// Read and verify
	data, err := os.ReadFile(tmpFile)
	if err != nil {
		t.Fatalf("Failed to read exported file: %v", err)
	}

	var exported []*parser.Result
	if err := json.Unmarshal(data, &exported); err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	if len(exported) != 2 {
		t.Errorf("Expected 2 results, got %d", len(exported))
	}

	if exported[0].URL != "https://example.com" {
		t.Errorf("Expected URL 'https://example.com', got '%s'", exported[0].URL)
	}
}

func TestJSONExporter_ExportToString(t *testing.T) {
	results := []*parser.Result{
		{
			URL:   "https://example.com",
			Title: "Example",
		},
	}

	exporter := NewJSONExporter(false)
	str, err := exporter.ExportToString(results)

	if err != nil {
		t.Fatalf("ExportToString failed: %v", err)
	}

	if str == "" {
		t.Error("Expected non-empty string")
	}

	// Verify it's valid JSON
	var parsed []interface{}
	if err := json.Unmarshal([]byte(str), &parsed); err != nil {
		t.Errorf("Output is not valid JSON: %v", err)
	}
}
