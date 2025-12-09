package export

import (
	"encoding/json"
	"os"

	"github.com/bhargav59/concurrent-web-scrapper/internal/parser"
)

// JSONExporter exports results to JSON format
type JSONExporter struct {
	Pretty bool
}

// NewJSONExporter creates a new JSON exporter
func NewJSONExporter(pretty bool) *JSONExporter {
	return &JSONExporter{Pretty: pretty}
}

// Export writes results to a JSON file
func (e *JSONExporter) Export(results []*parser.Result, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	if e.Pretty {
		encoder.SetIndent("", "  ")
	}

	return encoder.Encode(results)
}

// ExportResults writes any results to a JSON file (generic version)
func (e *JSONExporter) ExportResults(results interface{}, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	if e.Pretty {
		encoder.SetIndent("", "  ")
	}

	return encoder.Encode(results)
}

// ExportToString returns results as a JSON string
func (e *JSONExporter) ExportToString(results []*parser.Result) (string, error) {
	var data []byte
	var err error

	if e.Pretty {
		data, err = json.MarshalIndent(results, "", "  ")
	} else {
		data, err = json.Marshal(results)
	}

	if err != nil {
		return "", err
	}

	return string(data), nil
}
