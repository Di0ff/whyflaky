package commands

import (
	"github.com/spf13/cobra"
)

type VersionInfo struct {
	Version   string
	BuildDate string
	GitCommit string
}

func NewRootCommand(version VersionInfo) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "whyflaky",
		Short: "AI-powered flaky test diagnostics tool",
		Long: `whyflaky - CLI tool for intelligent diagnosis of flaky tests using AI.

WhyFlaky analyzes your test code, logs, stack traces, and git history to identify
patterns of flakiness (timing issues, race conditions, network problems, randomness)
and provides AI-powered insights to help you understand and fix the root causes.

Examples:
  whyflaky init                                    # create .whyflaky.yaml config
  whyflaky diagnose src/auth/login.test.js        # diagnose a flaky test
  whyflaky diagnose src/tests/ --framework pytest  # diagnose pytest tests
  whyflaky config show                             # show current config
  whyflaky ai stats                                # show AI statistics
  whyflaky ai cache clear --yes                    # clear AI cache`,
	}

	cmd.AddCommand(NewInitCommand())
	cmd.AddCommand(NewDiagnoseCommand())
	cmd.AddCommand(NewFixCommand())
	cmd.AddCommand(NewWatchCommand())
	cmd.AddCommand(NewConfigCommand())
	cmd.AddCommand(NewHistoryCommand())
	cmd.AddCommand(NewVersionCommand(version))
	cmd.AddCommand(NewAiCommand())

	return cmd
}
