package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	FileName = ".whyflaky.yaml"
)

func Load() (*Config, error) {
	return LoadFrom(".")
}

func LoadFrom(dir string) (*Config, error) {
	configPath, err := FindConfigFile(dir)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	expandedData := expandEnvVars(string(data))

	var cfg Config
	if err := yaml.Unmarshal([]byte(expandedData), &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	cfg = mergeWithDefaults(cfg)

	if err := Validate(&cfg); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

func LoadWithoutValidation() (*Config, error) {
	configPath, err := FindConfigFile(".")
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	expandedData := expandEnvVars(string(data))

	var cfg Config
	if err := yaml.Unmarshal([]byte(expandedData), &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	cfg = mergeWithDefaults(cfg)

	return &cfg, nil
}

func FindConfigFile(startDir string) (string, error) {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return "", err
	}

	for {
		configPath := filepath.Join(dir, FileName)
		if _, err := os.Stat(configPath); err == nil {
			return configPath, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return "", fmt.Errorf("%s not found in current or parent directories", FileName)
}

func SaveTo(cfg *Config, path string) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

func expandEnvVars(s string) string {
	re := regexp.MustCompile(`\$\{([A-Z_][A-Z0-9_]*)}`)
	return re.ReplaceAllStringFunc(s, func(match string) string {
		varName := match[2 : len(match)-1]
		if value := os.Getenv(varName); value != "" {
			return value
		}
		return match
	})
}

func mergeWithDefaults(cfg Config) Config {
	defaults := DefaultConfig()

	if cfg.Version == "" {
		cfg.Version = defaults.Version
	}

	if cfg.Project.Name == "" {
		cfg.Project.Name = defaults.Project.Name
	}

	if cfg.Project.Framework == "" {
		cfg.Project.Framework = defaults.Project.Framework
	}

	if cfg.AI.MaxTokens == 0 {
		cfg.AI.MaxTokens = defaults.AI.MaxTokens
	}

	if cfg.AI.Temperature == 0 {
		cfg.AI.Temperature = defaults.AI.Temperature
	}

	if cfg.AI.FallbackModel == "" {
		cfg.AI.FallbackModel = defaults.AI.FallbackModel
	}

	if cfg.Collector.LogPath == "" {
		cfg.Collector.LogPath = defaults.Collector.LogPath
	}

	if cfg.Collector.CIProvider == "" {
		cfg.Collector.CIProvider = defaults.Collector.CIProvider
	}

	if cfg.Collector.CIHistoryLimit == 0 {
		cfg.Collector.CIHistoryLimit = defaults.Collector.CIHistoryLimit
	}

	if cfg.Output.ReportDir == "" {
		cfg.Output.ReportDir = defaults.Output.ReportDir
	}

	if cfg.Output.Format == "" {
		cfg.Output.Format = defaults.Output.Format
	}

	return cfg
}

func Exists(dir string) bool {
	configPath := filepath.Join(dir, FileName)
	_, err := os.Stat(configPath)
	return err == nil
}

func GetConfigPath(dir string) string {
	return filepath.Join(dir, FileName)
}

func HasEnvVars(s string) bool {
	return strings.Contains(s, "${")
}
