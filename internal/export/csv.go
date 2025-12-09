package export

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"

	"github.com/bhargav59/concurrent-web-scrapper/internal/parser"
	"github.com/bhargav59/concurrent-web-scrapper/internal/scraper"
)

// CSVExporter exports results to CSV format
type CSVExporter struct{}

// NewCSVExporter creates a new CSV exporter
func NewCSVExporter() *CSVExporter {
	return &CSVExporter{}
}

// Export writes results to a CSV file
func (e *CSVExporter) Export(results []*parser.Result, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	headers := []string{"url", "title", "status_code", "content_type", "data", "error"}
	if err := writer.Write(headers); err != nil {
		return err
	}

	// Write data rows
	for _, result := range results {
		// Convert data map to JSON string for CSV
		dataJSON, _ := json.Marshal(result.Data)

		row := []string{
			result.URL,
			result.Title,
			fmt.Sprintf("%d", result.StatusCode),
			result.ContentType,
			string(dataJSON),
			result.Error,
		}

		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

// ExportResults writes scraper.Result to a CSV file
func (e *CSVExporter) ExportResults(results []*scraper.Result, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	headers := []string{"url", "title", "status_code", "content_type", "data", "error"}
	if err := writer.Write(headers); err != nil {
		return err
	}

	// Write data rows
	for _, result := range results {
		// Convert data map to JSON string for CSV
		dataJSON, _ := json.Marshal(result.Data)

		row := []string{
			result.URL,
			result.Title,
			fmt.Sprintf("%d", result.StatusCode),
			result.ContentType,
			string(dataJSON),
			result.Error,
		}

		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}
