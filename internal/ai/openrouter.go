package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"whyflaky/internal/config"
	"whyflaky/internal/types"
)

type OpenRouterClient struct {
	apiKey     string
	config     *config.Config
	model      string
	httpClient *http.Client
}

type OpenRouterRequest struct {
	Model       string                `json:"model"`
	Messages    []OpenRouterMessage   `json:"messages"`
	MaxTokens   int                   `json:"max_tokens,omitempty"`
	Temperature float64               `json:"temperature,omitempty"`
}

type OpenRouterMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenRouterResponse struct {
	ID      string                `json:"id"`
	Choices []OpenRouterChoice    `json:"choices"`
	Usage   OpenRouterUsage       `json:"usage"`
}

type OpenRouterChoice struct {
	Message      OpenRouterMessage `json:"message"`
	FinishReason string            `json:"finish_reason"`
}

type OpenRouterUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

func NewOpenRouterClient(cfg *config.Config) (*OpenRouterClient, error) {
	apiKey := cfg.AI.APIKey
	if apiKey == "" || apiKey == "${OPENROUTER_API_KEY}" {
		apiKey = os.Getenv("OPENROUTER_API_KEY")
	}

	if apiKey == "" {
		return nil, fmt.Errorf("OPENROUTER_API_KEY not set")
	}

	return &OpenRouterClient{
		apiKey: apiKey,
		config: cfg,
		model:  cfg.AI.Model,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}, nil
}

func (c *OpenRouterClient) AnalyzeFlake(ctx context.Context, input *Input) (*types.AIAnalysis, *Metrics, error) {
	startTime := time.Now()

	rateLimiter := GetRateLimiter("openrouter")
	rateLimiter.Wait()

	systemPrompt := SystemPrompt
	userPrompt := BuildAnalysisPrompt(input)

	reqBody := OpenRouterRequest{
		Model: c.model,
		Messages: []OpenRouterMessage{
			{
				Role:    "system",
				Content: systemPrompt,
			},
			{
				Role:    "user",
				Content: userPrompt,
			},
		},
		MaxTokens:   c.config.AI.MaxTokens,
		Temperature: c.config.AI.Temperature,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST",
		"https://openrouter.ai/api/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("HTTP-Referer", "https://github.com/whyflaky/whyflaky")
	req.Header.Set("X-Title", "WhyFlaky")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("API request failed: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: failed to close response body: %v\n", closeErr)
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var apiResp OpenRouterResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(apiResp.Choices) == 0 {
		return nil, nil, fmt.Errorf("empty response from OpenRouter")
	}

	responseText := apiResp.Choices[0].Message.Content

	output, err := ParseAIResponse(responseText)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	inputTokens := apiResp.Usage.PromptTokens
	outputTokens := apiResp.Usage.CompletionTokens
	totalTokens := apiResp.Usage.TotalTokens
	cost := EstimateCost(c.model, inputTokens, outputTokens)
	duration := time.Since(startTime).Milliseconds()

	metrics := &Metrics{
		Model:      c.model,
		TokensUsed: totalTokens,
		Cost:       cost,
		Duration:   duration,
		CacheHit:   false,
	}

	analysis := ConvertToAnalysis(output, metrics)

	return analysis, metrics, nil
}

func (c *OpenRouterClient) ShouldUseFallback(_ *Input) bool {
	return false
}