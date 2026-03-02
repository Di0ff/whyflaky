package ai

import (
	"context"
	"fmt"

	"whyflaky/internal/config"
	"whyflaky/internal/types"
)

type Client interface {
	AnalyzeFlake(ctx context.Context, input *Input) (*types.AIAnalysis, *Metrics, error)
	ShouldUseFallback(input *Input) bool
}

func NewClient(cfg *config.Config) (Client, error) {
	provider := cfg.AI.Provider
	if provider == "" {
		provider = "anthropic"
	}

	switch provider {
	case "anthropic":
		return NewAnthropicClient(cfg)
	case "openai":
		return NewOpenAIClient(cfg)
	case "ollama":
		return NewOllamaClient(cfg)
	case "openrouter":
		return NewOpenRouterClient(cfg)
	default:
		return nil, fmt.Errorf("unsupported AI provider: %s (supported: anthropic, openai, ollama, openrouter)", provider)
	}
}

func EstimateCost(model string, inputTokens, outputTokens int) float64 {
	prices := map[string]struct{ input, output float64 }{
		"claude-3-5-sonnet-20241022": {3.0, 15.0},
		"claude-3-5-haiku-20241022":  {0.8, 4.0},
		"gpt-4o":                     {5.0, 15.0},
		"gpt-4o-mini":                {0.15, 0.6},
		"gpt-4-turbo":                {10.0, 30.0},
		"gpt-3.5-turbo":              {0.5, 1.5},
	}

	pricing, ok := prices[model]
	if !ok {
		pricing = prices["claude-3-5-sonnet-20241022"]
	}

	inputCost := (float64(inputTokens) / 1_000_000) * pricing.input
	outputCost := (float64(outputTokens) / 1_000_000) * pricing.output

	return inputCost + outputCost
}

func EstimateTokens(text string) int {
	return len(text) / 4
}
