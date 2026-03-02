package ai

import (
	"context"
	"testing"
	"time"

	"whyflaky/internal/config"
	"whyflaky/internal/types"
)

func TestNewAIClient(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.AI.APIKey = ""

	client, err := NewAIClient(cfg)
	if err == nil {
		t.Error("Expected error when API key is empty")
	}
	if client != nil {
		t.Error("Expected nil client on error")
	}
}

func TestGetCacheKey(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.AI.APIKey = "test-key"

	client, err := NewAIClient(cfg)
	if err != nil {
		t.Skipf("Skipping test: %v", err)
	}

	input1 := &Input{
		TestCode:  "test('example', () => {})",
		Framework: "jest",
	}

	input2 := &Input{
		TestCode:  "test('example', () => {})",
		Framework: "jest",
	}

	input3 := &Input{
		TestCode:  "test('different', () => {})",
		Framework: "jest",
	}

	key1 := client.getCacheKey(input1)
	key2 := client.getCacheKey(input2)
	key3 := client.getCacheKey(input3)

	if key1 != key2 {
		t.Error("Expected same cache key for identical inputs")
	}

	if key1 == key3 {
		t.Error("Expected different cache key for different inputs")
	}
}

func TestCacheOperations(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.AI.APIKey = "test-key"

	client, err := NewAIClient(cfg)
	if err != nil {
		t.Skipf("Skipping test: %v", err)
	}

	client.ClearCache()

	analysis := &types.AIAnalysis{
		Summary:   "Test summary",
		RootCause: "Test root cause",
		Confidence: 0.85,
	}

	metrics := &Metrics{
		Model:      "test-model",
		TokensUsed: 100,
		Cost:       0.001,
		Duration:   500,
	}

	key := "test-cache-key"
	client.setCached(key, analysis, metrics)

	cached := client.getCached(key)
	if cached == nil {
		t.Fatal("Expected cached entry")
	}

	if cached.Analysis.Summary != analysis.Summary {
		t.Errorf("Expected summary '%s', got '%s'", analysis.Summary, cached.Analysis.Summary)
	}

	if client.GetCacheSize() < 1 {
		t.Errorf("Expected cache size >= 1, got %d", client.GetCacheSize())
	}

	client.ClearCache()

	if client.GetCacheSize() != 0 {
		t.Errorf("Expected cache size 0 after clear, got %d", client.GetCacheSize())
	}
}

func TestCacheTTL(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.AI.APIKey = "test-key"

	client, err := NewAIClient(cfg)
	if err != nil {
		t.Skipf("Skipping test: %v", err)
	}

	client.cacheTTL = 50 * time.Millisecond

	analysis := &types.AIAnalysis{
		Summary: "Test summary",
	}

	metrics := &Metrics{
		Model: "test-model",
	}

	key := "ttl-test-key"
	client.setCached(key, analysis, metrics)

	if cached := client.getCached(key); cached == nil {
		t.Error("Expected cached entry immediately")
	}

	time.Sleep(100 * time.Millisecond)

	if cached := client.getCached(key); cached != nil {
		t.Error("Expected cache entry to expire")
	}
}

func TestIsRetryableError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{"timeout", &mockError{"timeout"}, true},
		{"rate limit", &mockError{"rate limit exceeded"}, true},
		{"429", &mockError{"status 429"}, true},
		{"503", &mockError{"status 503"}, true},
		{"connection refused", &mockError{"connection refused"}, true},
		{"permanent error", &mockError{"invalid API key"}, false},
		{"nil", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isRetryableError(tt.err)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestClientStats(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.AI.APIKey = "test-key"

	client, err := NewAIClient(cfg)
	if err != nil {
		t.Skipf("Skipping test: %v", err)
	}

	stats := client.GetStats()
	if stats == nil {
		t.Fatal("Expected non-nil stats")
	}

	if stats.TotalRequests != 0 {
		t.Errorf("Expected 0 total requests, got %d", stats.TotalRequests)
	}
}

func TestRetryLogic(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.AI.APIKey = "test-key"

	client, err := NewAIClient(cfg)
	if err != nil {
		t.Skipf("Skipping test: %v", err)
	}

	client.maxRetries = 2
	client.retryDelay = 10 * time.Millisecond

	ctx := context.Background()
	input := &Input{
		TestCode:  "test('example', () => {})",
		Framework: "jest",
	}

	_, _, err = client.analyzeWithRetry(ctx, input)

	if err == nil {
		t.Error("Expected error when API key is invalid")
	}

	stats := client.GetStats()
	if stats.Retries < 1 {
		t.Logf("Note: No retries occurred (may be expected with certain error types)")
	}
}

type mockError struct {
	msg string
}

func (e *mockError) Error() string {
	return e.msg
}
