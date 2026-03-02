package config

import (
	"fmt"
	"os"
)

func Validate(cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("config is nil")
	}

	if err := validateProject(&cfg.Project); err != nil {
		return fmt.Errorf("project validation failed: %w", err)
	}

	if err := validateAI(&cfg.AI); err != nil {
		return fmt.Errorf("AI validation failed: %w", err)
	}

	if err := validateCollector(&cfg.Collector); err != nil {
		return fmt.Errorf("collector validation failed: %w", err)
	}

	if err := validateOutput(&cfg.Output); err != nil {
		return fmt.Errorf("output validation failed: %w", err)
	}

	return nil
}

func validateProject(cfg *ProjectConfig) error {
	if cfg.Name == "" {
		return fmt.Errorf("project name is required")
	}

	if cfg.Framework == "" {
		return fmt.Errorf("framework is required")
	}

	validFrameworks := []string{"jest", "pytest", "go", "testing", "playwright"}
	isValid := false
	for _, fw := range validFrameworks {
		if cfg.Framework == fw {
			isValid = true
			break
		}
	}
	if !isValid {
		return fmt.Errorf("unsupported framework: %s (supported: jest, pytest, go, testing, playwright)", cfg.Framework)
	}

	return nil
}

func validateAI(cfg *AIConfig) error {
	if cfg.Provider == "" {
		cfg.Provider = "anthropic"
	}

	validProviders := []string{"anthropic", "openai", "ollama", "openrouter", "gemini"}
	isValid := false
	for _, p := range validProviders {
		if cfg.Provider == p {
			isValid = true
			break
		}
	}
	if !isValid {
		return fmt.Errorf("unsupported AI provider: %s (supported: anthropic, openai, ollama, openrouter, gemini)", cfg.Provider)
	}

	if cfg.Model == "" {
		return fmt.Errorf("AI model is required")
	}

	if cfg.Provider != "ollama" {
		if cfg.APIKey == "" || cfg.APIKey == "${ANTHROPIC_API_KEY}" || cfg.APIKey == "${OPENAI_API_KEY}" || cfg.APIKey == "${OPENROUTER_API_KEY}" || cfg.APIKey == "${GEMINI_API_KEY}" {
			var envKey string
			switch cfg.Provider {
			case "anthropic":
				envKey = os.Getenv("ANTHROPIC_API_KEY")
			case "openai":
				envKey = os.Getenv("OPENAI_API_KEY")
			case "openrouter":
				envKey = os.Getenv("OPENROUTER_API_KEY")
			case "gemini":
				envKey = os.Getenv("GEMINI_API_KEY")
			}

			if envKey == "" {
				return fmt.Errorf("AI API key is required for %s provider", cfg.Provider)
			}
		}
	}

	if cfg.MaxTokens <= 0 {
		return fmt.Errorf("maxTokens must be positive")
	}

	if cfg.Temperature < 0 || cfg.Temperature > 1 {
		return fmt.Errorf("temperature must be between 0 and 1")
	}

	return nil
}

func validateCollector(cfg *CollectorConfig) error {
	if cfg.CIProvider == "" {
		return fmt.Errorf("CI provider is required")
	}

	validProviders := []string{"local", "github-actions", "circleci", "jenkins", "gitlab-ci"}
	isValid := false
	for _, p := range validProviders {
		if cfg.CIProvider == p {
			isValid = true
			break
		}
	}
	if !isValid {
		return fmt.Errorf("unsupported CI provider: %s", cfg.CIProvider)
	}

	if cfg.LogPath == "" {
		return fmt.Errorf("log path is required")
	}

	if cfg.CIHistoryLimit < 0 {
		return fmt.Errorf("CI history limit must be non-negative")
	}

	return nil
}

func validateOutput(cfg *OutputConfig) error {
	if cfg.Format == "" {
		return fmt.Errorf("output format is required")
	}

	validFormats := []string{"terminal", "html", "json"}
	isValid := false
	for _, f := range validFormats {
		if cfg.Format == f {
			isValid = true
			break
		}
	}
	if !isValid {
		return fmt.Errorf("unsupported output format: %s (supported: terminal, html, json)", cfg.Format)
	}

	if cfg.ReportDir == "" {
		return fmt.Errorf("report directory is required")
	}

	return nil
}
