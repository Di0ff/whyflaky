package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Project.Framework != "jest" {
		t.Errorf("Expected default framework 'jest', got '%s'", cfg.Project.Framework)
	}

	if cfg.AI.Provider != "anthropic" {
		t.Errorf("Expected default provider 'anthropic', got '%s'", cfg.AI.Provider)
	}

	if cfg.Output.Format != "terminal" {
		t.Errorf("Expected default output format 'terminal', got '%s'", cfg.Output.Format)
	}
}

func TestLoadConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".whyflaky.yaml")

	configContent := `version: "1.0"
project:
  name: "Test Project"
  framework: "pytest"

ai:
  provider: "openai"
  model: "gpt-4"
  apiKey: "test-key"
`

	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write config: %v", err)
	}

	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}
	defer func() { _ = os.Chdir(oldWd) }()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change directory: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if cfg.Project.Framework != "pytest" {
		t.Errorf("Expected framework 'pytest', got '%s'", cfg.Project.Framework)
	}

	if cfg.AI.Provider != "openai" {
		t.Errorf("Expected provider 'openai', got '%s'", cfg.AI.Provider)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
	}{
		{
			name: "valid config",
			cfg: &Config{
				Version: "1.0",
				Project: ProjectConfig{
					Name:      "Test Project",
					Framework: "jest",
				},
				AI: AIConfig{
					Provider:    "anthropic",
					Model:       "claude-3-5-sonnet-20241022",
					APIKey:      "test-key",
					MaxTokens:   4096,
					Temperature: 0.7,
				},
				Collector: CollectorConfig{
					CIProvider: "local",
					LogPath:    "./test-results",
				},
				Output: OutputConfig{
					Format:    "terminal",
					ReportDir: "./reports",
				},
			},
			wantErr: false,
		},
		{
			name: "invalid framework",
			cfg: &Config{
				Version: "1.0",
				Project: ProjectConfig{
					Name:      "Test Project",
					Framework: "invalid",
				},
				AI: AIConfig{
					Provider:    "anthropic",
					Model:       "claude-3-5-sonnet-20241022",
					APIKey:      "test-key",
					MaxTokens:   4096,
					Temperature: 0.7,
				},
				Collector: CollectorConfig{
					CIProvider: "local",
					LogPath:    "./test-results",
				},
				Output: OutputConfig{
					Format:    "terminal",
					ReportDir: "./reports",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid provider",
			cfg: &Config{
				Version: "1.0",
				Project: ProjectConfig{
					Name:      "Test Project",
					Framework: "jest",
				},
				AI: AIConfig{
					Provider:    "invalid",
					Model:       "model",
					APIKey:      "test-key",
					MaxTokens:   4096,
					Temperature: 0.7,
				},
				Collector: CollectorConfig{
					CIProvider: "local",
					LogPath:    "./test-results",
				},
				Output: OutputConfig{
					Format:    "terminal",
					ReportDir: "./reports",
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSaveAndLoad(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".whyflaky.yaml")

	cfg := DefaultConfig()
	cfg.Project.Name = "Test Save"
	cfg.Project.Framework = "pytest"
	cfg.AI.APIKey = "test-key-for-save"

	if err := SaveTo(cfg, configPath); err != nil {
		t.Fatalf("Failed to save config: %v", err)
	}

	loaded, err := LoadFrom(tmpDir)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if loaded.Project.Name != "Test Save" {
		t.Errorf("Expected name 'Test Save', got '%s'", loaded.Project.Name)
	}

	if loaded.Project.Framework != "pytest" {
		t.Errorf("Expected framework 'pytest', got '%s'", loaded.Project.Framework)
	}
}

func TestHasEnvVars(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"with env var", "${API_KEY}", true},
		{"without env var", "sk-test-123", false},
		{"empty string", "", false},
		{"partial match", "prefix${VAR}suffix", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HasEnvVars(tt.input)
			if got != tt.want {
				t.Errorf("HasEnvVars(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}