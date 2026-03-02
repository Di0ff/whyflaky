package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"whyflaky/internal/config"
	"whyflaky/internal/orchestrator"
	"whyflaky/internal/types"

	"github.com/spf13/cobra"
)

type DiagnoseOptions struct {
	TestPath     string
	Framework    string
	OutputFormat string
	CIHistory    int
	Verbose      bool
	SaveReport   bool
	ConfigPath   string
	EnableAI     bool
	JSONOutput   bool
	APIKey       string
}

func NewDiagnoseCommand() *cobra.Command {
	opts := &DiagnoseOptions{}

	cmd := &cobra.Command{
		Use:   "diagnose [test-path]",
		Short: "Diagnose a flaky test",
		Long: `Diagnose a flaky test by analyzing its code, logs, and execution history.

The diagnose command collects data about your test (code, logs, stack traces,
git history) and uses both heuristic pattern detection and AI analysis to
identify likely causes of flakiness.

Examples:
  # Diagnose a single Jest test file
  whyflaky diagnose src/auth/login.test.js

  # Diagnose with CI history
  whyflaky diagnose src/auth/login.test.js --ci-history 10

  # Generate HTML report
  whyflaky diagnose src/auth/login.test.js --output html

  # Diagnose pytest test
  whyflaky diagnose tests/test_auth.py --framework pytest

  # Use custom config file
  whyflaky diagnose tests/ --config .whyflaky.custom.yaml`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.TestPath = args[0]
			return runDiagnose(opts)
		},
	}

	cmd.Flags().StringVarP(&opts.Framework, "framework", "f", "", "Test framework (jest, pytest, go, playwright)")
	cmd.Flags().StringVarP(&opts.OutputFormat, "output", "o", "", "Output format (terminal, html, json)")
	cmd.Flags().IntVar(&opts.CIHistory, "ci-history", 0, "Number of CI runs to analyze")
	cmd.Flags().BoolVarP(&opts.Verbose, "verbose", "v", false, "Verbose output")
	cmd.Flags().BoolVar(&opts.SaveReport, "save", false, "Save report to disk")
	cmd.Flags().StringVarP(&opts.ConfigPath, "config", "c", "", "Path to config file")
	cmd.Flags().BoolVar(&opts.EnableAI, "ai", false, "Enable AI-powered analysis (requires API key)")
	cmd.Flags().BoolVar(&opts.JSONOutput, "json", false, "Output in JSON format (for CI integration)")
	cmd.Flags().StringVar(&opts.APIKey, "api-key", "", "AI provider API key (or set via env var based on provider)")

	return cmd
}

func runDiagnose(opts *DiagnoseOptions) error {
	if opts.Framework != "" {
		validFrameworks := []string{"jest", "pytest", "go", "playwright"}
		isValid := false
		for _, fw := range validFrameworks {
			if opts.Framework == fw {
				isValid = true
				break
			}
		}
		if !isValid {
			return fmt.Errorf("invalid framework: %s (supported: jest, pytest, go, playwright)", opts.Framework)
		}
	}

	if opts.OutputFormat != "" {
		validOutputs := []string{"terminal", "html", "json"}
		isValid := false
		for _, out := range validOutputs {
			if opts.OutputFormat == out {
				isValid = true
				break
			}
		}
		if !isValid {
			return fmt.Errorf("invalid output format: %s (supported: terminal, html, json)", opts.OutputFormat)
		}
	}

	var cfg *config.Config
	var err error

	if opts.ConfigPath != "" {
		cfg, err = config.LoadFrom(opts.ConfigPath)
	} else {
		cfg, err = config.Load()
	}

	if err != nil {
		if !opts.JSONOutput {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: No config file found, using defaults. Run 'whyflaky init' to create one.\n\n")
		}
		cfg = config.DefaultConfig()
	}

	if opts.Framework != "" {
		cfg.Project.Framework = opts.Framework
	}
	if opts.OutputFormat != "" {
		cfg.Output.Format = opts.OutputFormat
	}
	if opts.JSONOutput {
		cfg.Output.Format = "json"
	}
	if opts.CIHistory > 0 {
		cfg.Collector.CIHistoryLimit = opts.CIHistory
	}
	if opts.Verbose {
		cfg.Output.Verbose = true
	}
	if opts.SaveReport {
		cfg.Output.SaveReport = true
	}

	if opts.APIKey != "" {
		cfg.AI.APIKey = opts.APIKey
		opts.EnableAI = true
	} else if cfg.AI.APIKey != "" {
		opts.EnableAI = true
	}

	if !opts.EnableAI && !opts.JSONOutput {
		provider := cfg.AI.Provider
		if provider == "" {
			provider = "anthropic"
		}

		envVarName := getEnvVarNameForProvider(provider)
		fmt.Println("⚠️  No API key provided - running pattern detection only")
		fmt.Printf("   For AI-powered analysis, set %s env var or use --api-key\n", envVarName)
		fmt.Println()
	}

	if _, err := os.Stat(opts.TestPath); os.IsNotExist(err) {
		return fmt.Errorf("test path does not exist: %s", opts.TestPath)
	}

	if !opts.JSONOutput {
		fmt.Printf("\n🔍 Diagnosing flaky test: %s\n", opts.TestPath)
		fmt.Printf("Framework: %s\n\n", cfg.Project.Framework)
	}

	var orch *orchestrator.Orchestrator
	if opts.JSONOutput {
		orch = orchestrator.NewSilentOrchestrator(cfg)
	} else {
		orch = orchestrator.NewOrchestrator(cfg, opts.Verbose)
	}

	ctx := context.Background()
	report, err := orch.DiagnoseTest(ctx, opts.TestPath, opts.EnableAI)
	if err != nil {
		return fmt.Errorf("diagnosis failed: %w", err)
	}

	if opts.JSONOutput {
		return outputCIJSON(report)
	}

	fmt.Println()
	if err := orch.GenerateReport(report); err != nil {
		return fmt.Errorf("report generation failed: %w", err)
	}

	return nil
}

func outputCIJSON(report *types.FlakeReport) error {
	ciOutput := report.ToCIOutput()

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(ciOutput); err != nil {
		return fmt.Errorf("failed to encode JSON: %w", err)
	}

	return nil
}

func getEnvVarNameForProvider(provider string) string {
	switch provider {
	case "anthropic":
		return "ANTHROPIC_API_KEY"
	case "openai":
		return "OPENAI_API_KEY"
	case "openrouter":
		return "OPENROUTER_API_KEY"
	case "gemini":
		return "GEMINI_API_KEY"
	case "ollama":
		return "(no API key needed for Ollama)"
	default:
		return "API_KEY"
	}
}
