package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

func NewVersionCommand(version VersionInfo) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Long:  `Print version information including version, build date, and git commit.`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("WhyFlaky version %s\n", version.Version)
			fmt.Printf("Build date: %s\n", version.BuildDate)
			fmt.Printf("Git commit: %s\n", version.GitCommit)
		},
	}
}
