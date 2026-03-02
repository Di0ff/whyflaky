package commands

import (
	"fmt"
	"os"

	"whyflaky/internal/fixer"

	"github.com/spf13/cobra"
)

type FixOptions struct {
	FilePath    string
	DryRun      bool
	Mode        string
	Validate    bool
	Interactive bool
	Framework   string
	ConfigPath  string
}

func NewFixCommand() *cobra.Command {
	opts := &FixOptions{}

	cmd := &cobra.Command{
		Use:   "fix [test-file]",
		Short: "Automatically fix flaky test patterns",
		Long: `Automatically fix common flaky test patterns using AI and heuristics.

The fix command analyzes your test file, detects flaky patterns, and applies
code transformations to fix them. It supports multiple modes:

- conservative: Only applies high-confidence fixes (>0.8)
- aggressive: Applies all detected fixes

Examples:
  # Preview fixes without applying (dry-run)
  whyflaky fix src/auth/login.test.js --dry-run

  # Apply conservative fixes
  whyflaky fix src/auth/login.test.js --mode conservative

  # Apply aggressive fixes with validation
  whyflaky fix src/auth/login.test.js --mode aggressive --validate

  # Interactive mode (ask for each fix)
  whyflaky fix src/auth/login.test.js --interactive

  # Fix with specific framework
  whyflaky fix tests/test_auth.py --framework pytest`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.FilePath = args[0]
			return runFix(opts)
		},
	}

	cmd.Flags().BoolVar(&opts.DryRun, "dry-run", false, "Preview fixes without applying")
	cmd.Flags().StringVar(&opts.Mode, "mode", "conservative", "Fix mode: conservative or aggressive")
	cmd.Flags().BoolVar(&opts.Validate, "validate", false, "Run tests after applying fixes")
	cmd.Flags().BoolVar(&opts.Interactive, "interactive", false, "Ask for confirmation on each fix")
	cmd.Flags().StringVarP(&opts.Framework, "framework", "f", "", "Test framework (jest, pytest, go, playwright)")
	cmd.Flags().StringVarP(&opts.ConfigPath, "config", "c", "", "Path to config file")

	return cmd
}

func runFix(opts *FixOptions) error {
	if _, err := os.Stat(opts.FilePath); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", opts.FilePath)
	}

	if opts.Mode != "conservative" && opts.Mode != "aggressive" {
		return fmt.Errorf("invalid mode: %s (must be 'conservative' or 'aggressive')", opts.Mode)
	}

	cfg, err := loadConfigWithPath(opts.ConfigPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	f, err := fixer.NewFixer(cfg)
	if err != nil {
		return fmt.Errorf("failed to create fixer: %w", err)
	}

	fixOpts := fixer.FixOptions{
		FilePath:    opts.FilePath,
		DryRun:      opts.DryRun,
		Mode:        fixer.Mode(opts.Mode),
		Validate:    opts.Validate,
		Interactive: opts.Interactive,
		Framework:   opts.Framework,
	}

	result, err := f.Fix(fixOpts)
	if err != nil {
		return fmt.Errorf("failed to fix test: %w", err)
	}

	displayFixResult(result, opts)

	return nil
}

func displayFixResult(result *fixer.FixResult, opts *FixOptions) {
	fmt.Printf("\n=== Fix Summary ===\n")
	fmt.Printf("File: %s\n", opts.FilePath)
	fmt.Printf("Mode: %s\n", opts.Mode)

	if opts.DryRun {
		fmt.Printf("\nMode: DRY RUN (no changes applied)\n")
	}

	fmt.Printf("\nTotal fixes found: %d\n", len(result.Fixes))
	fmt.Printf("Fixes applied: %d\n", len(result.Applied))
	fmt.Printf("Fixes skipped: %d\n", len(result.Skipped))

	if len(result.Fixes) == 0 {
		fmt.Printf("\n✓ No flaky patterns detected!\n")
		return
	}

	if opts.DryRun {
		fmt.Printf("\n=== Proposed Fixes ===\n")
		for i, fix := range result.Fixes {
			fmt.Printf("\n%d. %s (confidence: %.2f)\n", i+1, fix.Explanation, fix.Confidence)
			fmt.Printf("   Pattern: %s\n", fix.Pattern.Type)
			fmt.Printf("   Old: %s\n", fix.OldCode)
			fmt.Printf("   New: %s\n", fix.NewCode)
		}
		fmt.Printf("\nRun without --dry-run to apply these fixes.\n")
		return
	}

	if len(result.Applied) > 0 {
		fmt.Printf("\n=== Applied Fixes ===\n")
		for i, fix := range result.Applied {
			fmt.Printf("\n%d. %s\n", i+1, fix.Explanation)
			fmt.Printf("   Old: %s\n", fix.OldCode)
			fmt.Printf("   New: %s\n", fix.NewCode)
		}
	}

	if opts.Validate {
		fmt.Printf("\n=== Validation ===\n")
		if result.TestsPassed {
			fmt.Printf("✓ Tests passed after applying fixes\n")
		} else {
			fmt.Printf("✗ Tests failed after applying fixes\n")
			if result.RolledBack {
				fmt.Printf("✓ Changes rolled back automatically\n")
			}
		}
	}

	if !opts.Validate && len(result.Applied) > 0 {
		fmt.Printf("\nℹ  Run with --validate to automatically test the fixes\n")
	}
}
