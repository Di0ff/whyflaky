package config

type Config struct {
	Version   string          `yaml:"version"`
	Project   ProjectConfig   `yaml:"project"`
	AI        AIConfig        `yaml:"ai"`
	Collector CollectorConfig `yaml:"collector"`
	Patterns  PatternsConfig  `yaml:"patterns"`
	Output    OutputConfig    `yaml:"output"`
}

type ProjectConfig struct {
	Name      string `yaml:"name"`
	Framework string `yaml:"framework"`
}

type AIConfig struct {
	Provider      string  `yaml:"provider"`
	Model         string  `yaml:"model"`
	APIKey        string  `yaml:"apiKey"`
	FallbackModel string  `yaml:"fallbackModel"`
	MaxTokens     int     `yaml:"maxTokens"`
	Temperature   float64 `yaml:"temperature"`
	BaseURL       string  `yaml:"baseUrl,omitempty"`
}

type CollectorConfig struct {
	CIProvider       string `yaml:"ciProvider"`
	LogPath          string `yaml:"logPath"`
	GitAnalysis      bool   `yaml:"gitAnalysis"`
	CIHistoryLimit   int    `yaml:"ciHistoryLimit"`
	IncludePassedRuns bool `yaml:"includePassedRuns"`
}

type PatternsConfig struct {
	Timing  PatternSetting `yaml:"timing"`
	Race    PatternSetting `yaml:"race"`
	Network PatternSetting `yaml:"network"`
	Random  PatternSetting `yaml:"random"`
}

type PatternSetting struct {
	Enabled       bool    `yaml:"enabled"`
	MinConfidence float64 `yaml:"minConfidence"`
}

type OutputConfig struct {
	Format     string `yaml:"format"`
	Verbose    bool   `yaml:"verbose"`
	SaveReport bool   `yaml:"saveReport"`
	ReportDir  string `yaml:"reportDir"`
	Colors     bool   `yaml:"colors"`
}

func DefaultConfig() *Config {
	return &Config{
		Version: "1.0",
		Project: ProjectConfig{
			Name:      "My Project",
			Framework: "jest",
		},
		AI: AIConfig{
			Provider:      "anthropic",
			Model:         "claude-3-5-sonnet-20241022",
			FallbackModel: "claude-3-5-haiku-20241022",
			MaxTokens:     4096,
			Temperature:   0.7,
		},
		Collector: CollectorConfig{
			CIProvider:        "local",
			LogPath:           "./test-results",
			GitAnalysis:       true,
			CIHistoryLimit:    10,
			IncludePassedRuns: false,
		},
		Patterns: PatternsConfig{
			Timing: PatternSetting{
				Enabled:       true,
				MinConfidence: 0.6,
			},
			Race: PatternSetting{
				Enabled:       true,
				MinConfidence: 0.5,
			},
			Network: PatternSetting{
				Enabled:       true,
				MinConfidence: 0.7,
			},
			Random: PatternSetting{
				Enabled:       true,
				MinConfidence: 0.6,
			},
		},
		Output: OutputConfig{
			Format:     "terminal",
			Verbose:    true,
			SaveReport: true,
			ReportDir:  "./whyflaky-reports",
			Colors:     true,
		},
	}
}
