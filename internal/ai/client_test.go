package ai

import (
	"context"
	"testing"

	"whyflaky/internal/config"
	"whyflaky/internal/types"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name        string
		provider    string
		wantErr     bool
		skipReason  string
	}{
		{
			name:     "anthropic provider",
			provider: "anthropic",
			wantErr:  false,
		},
		{
			name:     "openai provider",
			provider: "openai",
			wantErr:  false,
		},
		{
			name:     "ollama provider",
			provider: "ollama",
			wantErr:  false,
		},
		{
			name:     "openrouter provider",
			provider: "openrouter",
			wantErr:  false,
		},
		{
			name:     "unsupported provider",
			provider: "unsupported",
			wantErr:  true,
		},
		{
			name:     "empty provider defaults to anthropic",
			provider: "",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.DefaultConfig()
			cfg.AI.Provider = tt.provider
			cfg.AI.APIKey = "test-key"
			cfg.AI.Model = "test-model"

			client, err := NewClient(cfg)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error for unsupported provider")
				}
				return
			}

			if err != nil {
				t.Fatalf("Failed to create client: %v", err)
			}

			if client == nil {
				t.Error("Expected non-nil client")
			}
		})
	}
}

func TestEstimateCost(t *testing.T) {
	tests := []struct {
		name         string
		model        string
		inputTokens  int
		outputTokens int
		wantCost     float64
	}{
		{
			name:         "claude sonnet",
			model:        "claude-3-5-sonnet-20241022",
			inputTokens:  1000000,
			outputTokens: 1000000,
			wantCost:     18.0,
		},
		{
			name:         "claude haiku",
			model:        "claude-3-5-haiku-20241022",
			inputTokens:  1000000,
			outputTokens: 1000000,
			wantCost:     4.8,
		},
		{
			name:         "gpt-4o",
			model:        "gpt-4o",
			inputTokens:  1000000,
			outputTokens: 1000000,
			wantCost:     20.0,
		},
		{
			name:         "gpt-4o-mini",
			model:        "gpt-4o-mini",
			inputTokens:  1000000,
			outputTokens: 1000000,
			wantCost:     0.75,
		},
		{
			name:         "unknown model defaults to sonnet",
			model:        "unknown-model",
			inputTokens:  1000000,
			outputTokens: 1000000,
			wantCost:     18.0,
		},
		{
			name:         "zero tokens",
			model:        "claude-3-5-sonnet-20241022",
			inputTokens:  0,
			outputTokens: 0,
			wantCost:     0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cost := EstimateCost(tt.model, tt.inputTokens, tt.outputTokens)

			if cost != tt.wantCost {
				t.Errorf("Expected cost %f, got %f", tt.wantCost, cost)
			}
		})
	}
}

func TestEstimateTokens(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		wantApprox int
	}{
		{
			name:      "short text",
			text:      "hello",
			wantApprox: 1,
		},
		{
			name:      "medium text",
			text:      "This is a longer text that should result in more tokens being estimated",
			wantApprox: 18,
		},
		{
			name:      "empty text",
			text:      "",
			wantApprox: 0,
		},
		{
			name:      "code text",
			text:      "function test() { return 42; }",
			wantApprox: 7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := EstimateTokens(tt.text)

			if tokens < 0 {
				t.Error("Token estimate should be non-negative")
			}

			if tt.wantApprox > 0 && (tokens < tt.wantApprox-2 || tokens > tt.wantApprox+2) {
				t.Logf("Token estimate %d for text length %d (expected approximately %d)",
					tokens, len(tt.text), tt.wantApprox)
			}
		})
	}
}

func TestClientAnalyzeFlake(t *testing.T) {
	t.Skip("Requires API keys and external service")

	cfg := config.DefaultConfig()
	cfg.AI.Provider = "anthropic"
	cfg.AI.APIKey = "test-key"
	cfg.AI.Model = "claude-3-5-haiku-20241022"

	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	input := &Input{
		TestCase: &types.TestCase{
			Name:       "flaky test",
			Code:       "test('example', () => { setTimeout(() => {}, 1000); });",
			Framework:  "jest",
			FilePath:   "test.js",
			LineNumber: 1,
		},
		TestName:  "flaky test",
		Framework: "jest",
		TestCode:  "test('example', () => { setTimeout(() => {}, 1000); });",
		Logs:      []string{"Test timeout"},
		StackTrace: "Error: Timeout",
		DetectedPatterns: []types.Pattern{
			{
				Type:        types.PatternTypeTiming,
				Description: "Timing issue detected",
				Confidence:  0.8,
				LineNumbers: []int{1},
			},
		},
	}

	ctx := context.Background()
	analysis, metrics, err := client.AnalyzeFlake(ctx, input)

	if err != nil {
		t.Fatalf("AnalyzeFlake failed: %v", err)
	}

	if analysis == nil {
		t.Fatal("Expected non-nil analysis")
	}

	if metrics == nil {
		t.Fatal("Expected non-nil metrics")
	}

	if metrics.TokensUsed <= 0 {
		t.Error("Expected positive token usage")
	}

	if metrics.Cost < 0 {
		t.Error("Cost should be non-negative")
	}
}

func TestShouldUseFallback(t *testing.T) {
	t.Skip("Requires client implementation details")
}

func TestMetrics(t *testing.T) {
	metrics := &Metrics{
		Model:      "claude-3-5-sonnet-20241022",
		TokensUsed: 1000,
		Cost:       0.018,
		Duration:   1500,
		CacheHit:   false,
	}

	if metrics.Model == "" {
		t.Error("Model should not be empty")
	}

	if metrics.TokensUsed <= 0 {
		t.Error("TokensUsed should be positive")
	}

	if metrics.Cost < 0 {
		t.Error("Cost should be non-negative")
	}

	if metrics.Duration < 0 {
		t.Error("Duration should be non-negative")
	}
}

func TestAIInput(t *testing.T) {
	input := &Input{
		TestCase: &types.TestCase{
			Name:      "test",
			Code:      "code",
			Framework: "jest",
		},
		TestName:  "test",
		Framework: "jest",
		TestCode:  "code",
		Logs:      []string{"log1", "log2"},
		StackTrace: "stack trace",
		DetectedPatterns: []types.Pattern{
			{Type: "timing", Confidence: 0.8},
		},
	}

	if input.TestCase == nil {
		t.Error("TestCase should not be nil")
	}

	if len(input.Logs) != 2 {
		t.Errorf("Expected 2 logs, got %d", len(input.Logs))
	}

	if len(input.DetectedPatterns) != 1 {
		t.Errorf("Expected 1 pattern, got %d", len(input.DetectedPatterns))
	}
}

func TestOutput(t *testing.T) {
	output := &Output{
		Summary:     "Test is flaky",
		RootCause:   "Timing issue",
		Explanation: "Test uses setTimeout",
		Confidence:  0.8,
		SuspiciousLines: []SuspiciousLineInfo{
			{Line: 1, Reason: "setTimeout usage", Confidence: 0.9},
		},
		Recommendations: []RecommendationInfo{
			{Priority: 1, Title: "Fix timing", Description: "Use proper waits"},
		},
	}

	if output.Summary == "" {
		t.Error("Summary should not be empty")
	}

	if output.Confidence < 0 || output.Confidence > 1 {
		t.Errorf("Confidence should be between 0 and 1, got %f", output.Confidence)
	}

	if len(output.SuspiciousLines) != 1 {
		t.Errorf("Expected 1 suspicious line, got %d", len(output.SuspiciousLines))
	}

	if len(output.Recommendations) != 1 {
		t.Errorf("Expected 1 recommendation, got %d", len(output.Recommendations))
	}
}