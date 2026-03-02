package commands

import (
	"encoding/json"
	"fmt"
	"strings"

	"whyflaky/internal/config"

	"github.com/spf13/cobra"
)

func NewConfigCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage configuration",
		Long:  `Show, validate, or edit .whyflaky.yaml configuration`,
	}

	cmd.AddCommand(newConfigShowCommand())
	cmd.AddCommand(newConfigValidateCommand())

	return cmd
}

func newConfigShowCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show current configuration",
		RunE:  runConfigShow,
	}
}

func newConfigValidateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate configuration",
		RunE:  runConfigValidate,
	}

	cmd.Flags().Bool("json", false, "Output in JSON format")

	return cmd
}

func runConfigShow(_ *cobra.Command, _ []string) error {
	cfg, err := config.LoadWithoutValidation()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	maskedCfg := *cfg
	if maskedCfg.AI.APIKey != "" && !config.HasEnvVars(maskedCfg.AI.APIKey) {
		maskedCfg.AI.APIKey = maskAPIKey(maskedCfg.AI.APIKey)
	}

	data, err := json.MarshalIndent(maskedCfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	fmt.Println(string(data))
	return nil
}

func runConfigValidate(cmd *cobra.Command, _ []string) error {
	jsonOutput, err := cmd.Flags().GetBool("json")
	if err != nil {
		return fmt.Errorf("failed to get json flag: %w", err)
	}

	cfg, err := config.LoadWithoutValidation()
	if err != nil {
		if jsonOutput {
			output, marshalErr := json.Marshal(map[string]any{
				"valid": false,
				"error": err.Error(),
			})
			if marshalErr != nil {
				return fmt.Errorf("failed to marshal error response: %w", marshalErr)
			}
			fmt.Println(string(output))
			return fmt.Errorf("config load failed")
		}
		return fmt.Errorf("❌ Failed to load config: %w", err)
	}

	if err := config.Validate(cfg); err != nil {
		if jsonOutput {
			output, marshalErr := json.Marshal(map[string]any{
				"valid": false,
				"error": err.Error(),
			})
			if marshalErr != nil {
				return fmt.Errorf("failed to marshal error response: %w", marshalErr)
			}
			fmt.Println(string(output))
			return fmt.Errorf("config validation failed")
		}
		return fmt.Errorf("❌ Config validation failed: %w", err)
	}

	var warnings []string

	if config.HasEnvVars(cfg.AI.APIKey) {
		warnings = append(warnings, fmt.Sprintf("AI API key is using environment variable: %s", cfg.AI.APIKey))
	}

	if jsonOutput {
		output, err := json.MarshalIndent(map[string]any{
			"valid":    true,
			"warnings": warnings,
		}, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal success response: %w", err)
		}
		fmt.Println(string(output))
		return nil
	}

	fmt.Println("✅ Configuration is valid")

	if len(warnings) > 0 {
		fmt.Println("\nℹ️  Notes:")
		for _, warning := range warnings {
			fmt.Printf("  - %s\n", warning)
		}
		fmt.Println("\nMake sure these environment variables are set before running tests.")
	}

	return nil
}

func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return "****"
	}

	return key[:4] + strings.Repeat("*", len(key)-8) + key[len(key)-4:]
}
