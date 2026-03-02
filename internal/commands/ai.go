package commands

import (
	"encoding/json"
	"fmt"

	"whyflaky/internal/ai"

	"github.com/spf13/cobra"
)

func NewAiCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ai",
		Short: "Manage AI settings and cache",
		Long:  `View AI statistics, clear cache, and manage AI settings`,
	}

	cmd.AddCommand(newAiStatsCommand())
	cmd.AddCommand(newAiCacheCommand())

	return cmd
}

func newAiStatsCommand() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "stats",
		Short: "Show AI client statistics",
		Long:  `Display statistics about AI requests, cache hits, costs, and latencies`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAiStats(jsonOutput)
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")

	return cmd
}

func newAiCacheCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cache",
		Short: "Manage AI cache",
		Long:  `Clear or view AI cache`,
	}

	cmd.AddCommand(newAiCacheClearCommand())
	cmd.AddCommand(newAiCacheShowCommand())

	return cmd
}

func newAiCacheClearCommand() *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "clear",
		Short: "Clear AI cache",
		Long:  `Remove all cached AI responses`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !confirm {
				fmt.Println("⚠️  This will delete all cached AI responses.")
				fmt.Println("   Use --yes to confirm.")
				return nil
			}
			return runAiCacheClear()
		},
	}

	cmd.Flags().BoolVar(&confirm, "yes", false, "Skip confirmation prompt")
	cmd.Flags().BoolVar(&confirm, "y", false, "Skip confirmation prompt (shorthand)")

	return cmd
}

func newAiCacheShowCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show",
		Short: "Show cache size",
		Long:  `Display the number of cached responses`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAiCacheShow()
		},
	}

	return cmd
}

func runAiStats(jsonOutput bool) error {
	client, err := ai.NewAIClientForStats()
	if err != nil {
		return fmt.Errorf("failed to create AI client: %w", err)
	}

	stats := client.GetStats()

	if jsonOutput {
		data, err := json.MarshalIndent(stats, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal stats: %w", err)
		}
		fmt.Println(string(data))
		return nil
	}

	fmt.Println("\n📊 AI Client Statistics")
	fmt.Println("═══════════════════════════════════════")
	fmt.Printf("\n📈 Requests:\n")
	fmt.Printf("   Total requests:     %d\n", stats.TotalRequests)
	fmt.Printf("   Cache hits:         %d (%.1f%%)\n", stats.CacheHits, hitRate(stats))
	fmt.Printf("   Cache misses:       %d\n", stats.CacheMisses)
	fmt.Printf("   Retries:            %d\n", stats.Retries)
	fmt.Printf("   Fallbacks used:     %d\n", stats.Fallbacks)

	fmt.Printf("\n💰 Cost & Tokens:\n")
	fmt.Printf("   Total tokens:       %d\n", stats.TotalTokens)
	fmt.Printf("   Total cost:         $%.4f\n", stats.TotalCost)
	if stats.TotalRequests > 0 {
		fmt.Printf("   Avg cost/request:   $%.4f\n", stats.TotalCost/float64(stats.TotalRequests))
	}

	fmt.Printf("\n⏱️  Performance:\n")
	fmt.Printf("   Avg latency:        %.0fms\n", stats.AvgLatencyMs)

	if stats.LastError != "" {
		fmt.Printf("\n❌ Last error:\n")
		fmt.Printf("   %s\n", stats.LastError)
	}

	if !stats.LastRequestTime.IsZero() {
		fmt.Printf("\n🕐 Last request:       %s\n", stats.LastRequestTime.Format("2006-01-02 15:04:05"))
	}

	fmt.Println()
	return nil
}

func hitRate(stats *ai.ClientStats) float64 {
	total := stats.CacheHits + stats.CacheMisses
	if total == 0 {
		return 0
	}
	return float64(stats.CacheHits) / float64(total) * 100
}

func runAiCacheClear() error {
	client, err := ai.NewAIClientForStats()
	if err != nil {
		return fmt.Errorf("failed to create AI client: %w", err)
	}

	client.ClearCache()
	fmt.Println("✅ AI cache cleared successfully")
	return nil
}

func runAiCacheShow() error {
	client, err := ai.NewAIClientForStats()
	if err != nil {
		return fmt.Errorf("failed to create AI client: %w", err)
	}

	size := client.GetCacheSize()
	fmt.Printf("\n📦 AI cache size: %d entries\n\n", size)
	return nil
}
