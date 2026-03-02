package commands

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"whyflaky/internal/watcher"

	"github.com/spf13/cobra"
)

type WatchOptions struct {
	Paths      []string
	Smart      bool
	Threshold  int
	Notify     bool
	Framework  string
	ConfigPath string
}

func NewWatchCommand() *cobra.Command {
	opts := &WatchOptions{}

	cmd := &cobra.Command{
		Use:   "watch [paths...]",
		Short: "Watch test files for flaky patterns in real-time",
		Long: `Watch test files and directories for changes and analyze them in real-time.

The watch command monitors your test files for changes and automatically analyzes
them for flaky patterns. It provides instant feedback during development.

Features:
- Smart mode: Only analyze changed files
- Threshold: Minimum number of patterns to report
- Desktop notifications: Get notified when flaky patterns are detected

Examples:
  # Watch current directory
  whyflaky watch .

  # Watch specific directories
  whyflaky watch src/tests/ tests/

  # Smart mode with notifications
  whyflaky watch src/tests/ --smart --notify

  # Set threshold for reporting
  whyflaky watch . --threshold 3

  # Watch with specific framework
  whyflaky watch tests/ --framework pytest`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.Paths = args
			return runWatch(opts)
		},
	}

	cmd.Flags().BoolVar(&opts.Smart, "smart", true, "Only analyze changed files")
	cmd.Flags().IntVar(&opts.Threshold, "threshold", 1, "Minimum number of patterns to report")
	cmd.Flags().BoolVar(&opts.Notify, "notify", false, "Enable desktop notifications")
	cmd.Flags().StringVarP(&opts.Framework, "framework", "f", "", "Test framework (jest, pytest, go, playwright)")
	cmd.Flags().StringVarP(&opts.ConfigPath, "config", "c", "", "Path to config file")

	return cmd
}

func runWatch(opts *WatchOptions) error {
	for _, path := range opts.Paths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return fmt.Errorf("path not found: %s", path)
		}
	}

	cfg, err := loadConfigWithPath(opts.ConfigPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	watchOpts := watcher.WatchOptions{
		Paths:      opts.Paths,
		Smart:      opts.Smart,
		Threshold:  opts.Threshold,
		Notify:     opts.Notify,
		Framework:  opts.Framework,
		DebounceMs: 500,
	}

	w, err := watcher.NewWatcher(cfg, watchOpts)
	if err != nil {
		return fmt.Errorf("failed to create watcher: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\n\n👋 Stopping watcher...")
		cancel()
	}()

	if err := w.Watch(ctx); err != nil {
		return fmt.Errorf("watch failed: %w", err)
	}

	return nil
}
