package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"whyflaky/pkg/history"

	"github.com/spf13/cobra"
)

func NewHistoryCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "history",
		Short: "View and manage test execution history",
		Long: `View and manage local test execution history stored in ~/.whyflaky/history.db

The history command allows you to:
  - View recent test runs
  - Get statistics and flaky scores
  - Clean up old data

All data is stored locally on your machine and never sent to our servers.`,
	}

	cmd.AddCommand(newHistoryShowCommand())
	cmd.AddCommand(newHistoryStatsCommand())
	cmd.AddCommand(newHistoryCleanCommand())

	return cmd
}

func newHistoryShowCommand() *cobra.Command {
	var limit int

	cmd := &cobra.Command{
		Use:   "show <test-name>",
		Short: "Show recent test runs",
		Long:  `Display recent test execution history for a specific test`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			testName := args[0]
			return runHistoryShow(testName, limit)
		},
	}

	cmd.Flags().IntVarP(&limit, "limit", "n", 20, "Number of recent runs to show")

	return cmd
}

func newHistoryStatsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stats <test-name>",
		Short: "Show test statistics",
		Long:  `Display statistics and flaky score for a specific test`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			testName := args[0]
			return runHistoryStats(testName)
		},
	}

	return cmd
}

func newHistoryCleanCommand() *cobra.Command {
	var olderThanDays int

	cmd := &cobra.Command{
		Use:   "clean",
		Short: "Clean up old history data",
		Long:  `Remove test runs older than specified number of days`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runHistoryClean(olderThanDays)
		},
	}

	cmd.Flags().IntVar(&olderThanDays, "older-than", 90, "Delete runs older than this many days")

	return cmd
}

func runHistoryShow(testName string, limit int) error {
	historyPath, err := getHistoryPath()
	if err != nil {
		return err
	}

	storage, err := history.NewLocalStorage(historyPath)
	if err != nil {
		return fmt.Errorf("failed to open history: %w", err)
	}
	defer func() { _ = storage.Close() }()

	runs, err := storage.GetRuns("default", testName, limit)
	if err != nil {
		return fmt.Errorf("failed to get runs: %w", err)
	}

	if len(runs) == 0 {
		fmt.Printf("No history found for test: %s\n", testName)
		fmt.Println("\nℹ️  History tracking is enabled. Run tests to start collecting data.")
		return nil
	}

	fmt.Printf("\n📊 Recent runs for: %s\n\n", testName)
	fmt.Printf("%-20s %-8s %-10s %-12s %s\n", "Timestamp", "Status", "Duration", "Branch", "Commit")
	fmt.Println("--------------------------------------------------------------------------------")

	for _, run := range runs {
		timestamp := run.Timestamp.Format("2006-01-02 15:04")
		duration := fmt.Sprintf("%dms", run.DurationMs)

		statusEmoji := "✅"
		if run.Status == "fail" {
			statusEmoji = "❌"
		} else if run.Status == "skip" {
			statusEmoji = "⏭️"
		}

		branch := run.Branch
		if branch == "" {
			branch = "-"
		}

		commit := run.CommitSHA
		if commit != "" && len(commit) > 8 {
			commit = commit[:8]
		} else if commit == "" {
			commit = "-"
		}

		fmt.Printf("%-20s %s %-6s %-10s %-12s %s\n",
			timestamp,
			statusEmoji,
			run.Status,
			duration,
			branch,
			commit,
		)
	}

	fmt.Printf("\nTotal runs: %d\n", len(runs))

	return nil
}

func runHistoryStats(testName string) error {
	historyPath, err := getHistoryPath()
	if err != nil {
		return err
	}

	storage, err := history.NewLocalStorage(historyPath)
	if err != nil {
		return fmt.Errorf("failed to open history: %w", err)
	}
	defer func() { _ = storage.Close() }()

	stats, err := storage.GetStats("default", testName)
	if err != nil {
		return fmt.Errorf("failed to get stats: %w", err)
	}

	if stats.TotalRuns == 0 {
		fmt.Printf("No history found for test: %s\n", testName)
		fmt.Println("\nℹ️  History tracking is enabled. Run tests to start collecting data.")
		return nil
	}

	fmt.Printf("\n📈 Statistics for: %s\n\n", testName)
	fmt.Printf("Total runs:        %d\n", stats.TotalRuns)
	fmt.Printf("Passed:            %d (%.1f%%)\n", stats.PassedRuns, float64(stats.PassedRuns)/float64(stats.TotalRuns)*100)
	fmt.Printf("Failed:            %d (%.1f%%)\n", stats.FailedRuns, float64(stats.FailedRuns)/float64(stats.TotalRuns)*100)
	if stats.SkippedRuns > 0 {
		fmt.Printf("Skipped:           %d (%.1f%%)\n", stats.SkippedRuns, float64(stats.SkippedRuns)/float64(stats.TotalRuns)*100)
	}
	fmt.Println()

	fmt.Printf("Flaky Score:       %.2f", stats.FlakyScore)
	if stats.FlakyScore >= 0.7 {
		fmt.Print(" 🔴 HIGH\n")
	} else if stats.FlakyScore >= 0.4 {
		fmt.Print(" 🟡 MEDIUM\n")
	} else if stats.FlakyScore >= 0.1 {
		fmt.Print(" 🟢 LOW\n")
	} else {
		fmt.Print(" ✅ STABLE\n")
	}
	fmt.Println()

	fmt.Printf("First seen:        %s\n", stats.FirstSeen.Format("2006-01-02 15:04"))
	fmt.Printf("Last seen:         %s\n", stats.LastSeen.Format("2006-01-02 15:04"))
	fmt.Printf("Last status:       %s\n", stats.LastStatus)
	if stats.ConsecutiveFails > 0 {
		fmt.Printf("Consecutive fails: %d\n", stats.ConsecutiveFails)
	}
	if stats.AvgDurationMs > 0 {
		fmt.Printf("Avg duration:      %dms\n", stats.AvgDurationMs)
	}

	fmt.Println()
	if stats.FlakyScore >= 0.7 {
		fmt.Println("⚠️  This test is highly flaky and should be fixed immediately.")
	} else if stats.FlakyScore >= 0.4 {
		fmt.Println("⚠️  This test shows flaky behavior and needs attention.")
	} else if stats.FlakyScore >= 0.1 {
		fmt.Println("ℹ️  This test occasionally fails, monitor for patterns.")
	} else if stats.TotalRuns >= 5 {
		fmt.Println("✅ This test appears stable based on history.")
	} else {
		fmt.Println("ℹ️  Need more runs for reliable flaky score (minimum 5).")
	}

	return nil
}

func runHistoryClean(olderThanDays int) error {
	historyPath, err := getHistoryPath()
	if err != nil {
		return err
	}

	storage, err := history.NewLocalStorage(historyPath)
	if err != nil {
		return fmt.Errorf("failed to open history: %w", err)
	}
	defer func() { _ = storage.Close() }()

	olderThan := time.Duration(olderThanDays) * 24 * time.Hour
	deleted, err := storage.DeleteOldRuns(olderThan)
	if err != nil {
		return fmt.Errorf("failed to clean history: %w", err)
	}

	if deleted == 0 {
		fmt.Printf("No runs older than %d days found.\n", olderThanDays)
	} else {
		fmt.Printf("✅ Deleted %d runs older than %d days.\n", deleted, olderThanDays)
	}

	return nil
}

func getHistoryPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(homeDir, ".whyflaky", "history.db"), nil
}
