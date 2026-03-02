package commands

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"whyflaky/internal/config"

	"github.com/spf13/cobra"
)

func NewInitCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create .whyflaky.yaml configuration file",
		Long:  `Interactively creates a .whyflaky.yaml configuration file in the current directory.`,
		RunE:  runInit,
	}

	return cmd
}

func runInit(_ *cobra.Command, _ []string) error {
	if config.Exists(".") {
		fmt.Println("⚠️  Configuration file .whyflaky.yaml already exists")
		fmt.Print("Overwrite? (y/N): ")

		reader := bufio.NewReader(os.Stdin)
		response, _ := reader.ReadString('\n')
		response = strings.TrimSpace(strings.ToLower(response))

		if response != "y" && response != "yes" {
			fmt.Println("Cancelled")
			return nil
		}
	}

	fmt.Println("🚀 Creating whyflaky configuration")
	fmt.Println()

	cfg := config.DefaultConfig()

	cfg.Project.Name = promptString("Project name", cfg.Project.Name)

	fmt.Println()
	fmt.Println("Test Framework:")
	fmt.Println("  1. Jest (JavaScript/TypeScript)")
	fmt.Println("  2. Pytest (Python)")
	frameworkChoice := promptInt("Choose framework (1-2)", 1, 1, 2)

	switch frameworkChoice {
	case 2:
		cfg.Project.Framework = "pytest"
	default:
		cfg.Project.Framework = "jest"
	}

	fmt.Println()
	fmt.Println("AI Provider:")
	fmt.Println("  1. Anthropic Claude (recommended - best quality)")
	fmt.Println("  2. OpenAI GPT (popular)")
	fmt.Println("  3. Ollama (free local models)")
	fmt.Println("  4. OpenRouter (access to many models)")
	providerChoice := promptInt("Choose provider (1-4)", 1, 1, 4)

	switch providerChoice {
	case 2:
		cfg.AI.Provider = "openai"
		cfg.AI.Model = "gpt-4o-mini"
		cfg.AI.FallbackModel = "gpt-3.5-turbo"
		cfg.AI.APIKey = "${OPENAI_API_KEY}"
	case 3:
		cfg.AI.Provider = "ollama"
		cfg.AI.Model = "llama3.2"
		cfg.AI.FallbackModel = ""
		cfg.AI.APIKey = ""
		cfg.AI.BaseURL = "http://localhost:11434"
	case 4:
		cfg.AI.Provider = "openrouter"
		cfg.AI.Model = "anthropic/claude-3.5-sonnet"
		cfg.AI.FallbackModel = ""
		cfg.AI.APIKey = "${OPENROUTER_API_KEY}"
	default:
		cfg.AI.Provider = "anthropic"
		cfg.AI.Model = "claude-3-5-sonnet-20241022"
		cfg.AI.FallbackModel = "claude-3-5-haiku-20241022"
		cfg.AI.APIKey = "${ANTHROPIC_API_KEY}"
	}

	fmt.Println()
	cfg.Collector.LogPath = promptString("Test logs directory", cfg.Collector.LogPath)

	fmt.Println()
	fmt.Println("CI Provider:")
	fmt.Println("  1. Local (no CI)")
	fmt.Println("  2. GitHub Actions")
	fmt.Println("  3. CircleCI")
	fmt.Println("  4. Jenkins")
	fmt.Println("  5. GitLab CI")
	ciChoice := promptInt("Choose CI provider (1-5)", 1, 1, 5)

	switch ciChoice {
	case 2:
		cfg.Collector.CIProvider = "github-actions"
	case 3:
		cfg.Collector.CIProvider = "circleci"
	case 4:
		cfg.Collector.CIProvider = "jenkins"
	case 5:
		cfg.Collector.CIProvider = "gitlab-ci"
	default:
		cfg.Collector.CIProvider = "local"
	}

	fmt.Println()
	fmt.Println("Default output format:")
	fmt.Println("  1. Terminal (colored text)")
	fmt.Println("  2. HTML (web report)")
	fmt.Println("  3. JSON (machine-readable)")
	outputChoice := promptInt("Choose output format (1-3)", 1, 1, 3)

	switch outputChoice {
	case 2:
		cfg.Output.Format = "html"
	case 3:
		cfg.Output.Format = "json"
	default:
		cfg.Output.Format = "terminal"
	}

	configPath := config.GetConfigPath(".")
	if err := config.SaveTo(cfg, configPath); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Println()
	fmt.Println("✅ Configuration created:", configPath)
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Println("  1. Set your API key:")
	switch cfg.AI.Provider {
	case "anthropic":
		fmt.Println("     export ANTHROPIC_API_KEY='your-api-key'")
		fmt.Println("     Get your key at: https://console.anthropic.com/")
	case "openai":
		fmt.Println("     export OPENAI_API_KEY='your-api-key'")
		fmt.Println("     Get your key at: https://platform.openai.com/")
	case "ollama":
		fmt.Println("     Install Ollama: https://ollama.com/download")
		fmt.Println("     Run: ollama pull llama3.2")
		fmt.Println("     No API key needed - runs locally!")
	case "openrouter":
		fmt.Println("     export OPENROUTER_API_KEY='your-api-key'")
		fmt.Println("     Get your key at: https://openrouter.ai/")
	}
	fmt.Println("  2. Run diagnosis on a flaky test:")
	fmt.Println("     whyflaky diagnose path/to/test.js")

	return nil
}

func promptString(prompt, defaultValue string) string {
	reader := bufio.NewReader(os.Stdin)

	if defaultValue != "" {
		fmt.Printf("%s [%s]: ", prompt, defaultValue)
	} else {
		fmt.Printf("%s: ", prompt)
	}

	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	if input == "" {
		return defaultValue
	}

	return input
}

func promptInt(prompt string, defaultValue int, min int, max int) int {
	for {
		defaultStr := fmt.Sprintf("%d", defaultValue)
		input := promptString(prompt, defaultStr)

		var value int
		_, err := fmt.Sscanf(input, "%d", &value)
		if err == nil && value >= min && value <= max {
			return value
		}

		fmt.Printf("❌ Please enter a number between %d and %d\n", min, max)
	}
}
