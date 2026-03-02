package reporter

import (
	"fmt"
	"io"
	"os"

	"whyflaky/internal/config"
	"whyflaky/internal/types"
)

type Reporter interface {
	Generate(report *types.FlakeReport) error
	GenerateToWriter(report *types.FlakeReport, w io.Writer) error
}

type Manager struct {
	config *config.Config
}

func NewReporterManager(cfg *config.Config) *Manager {
	return &Manager{
		config: cfg,
	}
}

func (m *Manager) Generate(report *types.FlakeReport) error {
	format := m.config.Output.Format
	if format == "" {
		format = "terminal"
	}

	switch format {
	case "terminal":
		reporter := NewTerminalReporter()
		return reporter.Generate(report)
	case "html":
		reporter, err := NewHTMLReporter()
		if err != nil {
			return fmt.Errorf("failed to create HTML reporter: %w", err)
		}
		return reporter.Generate(report)
	case "json":
		reporter := NewJSONReporter()
		return reporter.Generate(report)
	default:
		return fmt.Errorf("unsupported output format: %s", format)
	}
}

func (m *Manager) GenerateAll(report *types.FlakeReport) error {
	format := m.config.Output.Format
	if format == "" {
		format = "terminal"
	}

	switch format {
	case "json":
		reporter := NewJSONReporter()
		if err := reporter.Generate(report); err != nil {
			return fmt.Errorf("JSON output failed: %w", err)
		}
	case "html":
		reporter, err := NewHTMLReporter()
		if err != nil {
			return fmt.Errorf("failed to create HTML reporter: %w", err)
		}
		if err := reporter.Generate(report); err != nil {
			return fmt.Errorf("HTML output failed: %w", err)
		}
	default:
		terminalReporter := NewTerminalReporter()
		if err := terminalReporter.Generate(report); err != nil {
			return fmt.Errorf("terminal output failed: %w", err)
		}
	}

	if m.config.Output.SaveReport {
		reportDir := m.config.Output.ReportDir
		if reportDir == "" {
			reportDir = "./whyflaky-reports"
		}

		if err := os.MkdirAll(reportDir, 0750); err != nil {
			return fmt.Errorf("failed to create report directory: %w", err)
		}

		htmlReporter, err := NewHTMLReporter()
		if err != nil {
			return fmt.Errorf("failed to create HTML reporter: %w", err)
		}
		htmlFile := fmt.Sprintf("%s/report.html", reportDir)
		if err := m.generateToFile(htmlReporter, report, htmlFile); err != nil {
			return fmt.Errorf("HTML report failed: %w", err)
		}
		fmt.Printf("\n📄 HTML report saved to: %s\n", htmlFile)

		jsonReporter := NewJSONReporter()
		jsonFile := fmt.Sprintf("%s/report.json", reportDir)
		if err := m.generateToFile(jsonReporter, report, jsonFile); err != nil {
			return fmt.Errorf("JSON report failed: %w", err)
		}
		fmt.Printf("📄 JSON report saved to: %s\n", jsonFile)
	}

	return nil
}

func (m *Manager) generateToFile(reporter Reporter, report *types.FlakeReport, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer func() { _ = file.Close() }()

	return reporter.GenerateToWriter(report, file)
}
