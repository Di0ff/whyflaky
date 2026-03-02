package reporter

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"whyflaky/internal/types"
)

type JSONReporter struct{}

func NewJSONReporter() *JSONReporter {
	return &JSONReporter{}
}

func (r *JSONReporter) Generate(report *types.FlakeReport) error {
	return r.GenerateToWriter(report, os.Stdout)
}

func (r *JSONReporter) GenerateToWriter(report *types.FlakeReport, w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(report); err != nil {
		return fmt.Errorf("failed to encode JSON: %w", err)
	}

	return nil
}
