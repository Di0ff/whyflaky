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

type AnthropicClient struct {
	apiKey        string
	config        *config.Config
	model         string
	fallbackModel string
	httpClient    *http.Client
}

type AnthropicRequest struct {
	Model       string              `json:"model"`
	MaxTokens   int                 `json:"max_tokens"`
	Temperature float64             `json:"temperature,omitempty"`
	System      string              `json:"system,omitempty"`
	Messages    []AnthropicMessage  `json:"messages"`
}

type AnthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AnthropicResponse struct {
	ID      string                    `json:"id"`
	Type    string                    `json:"type"`
	Role    string                    `json:"role"`
	Content []AnthropicContentBlock   `json:"content"`
	Model   string                    `json:"model"`
	Usage   AnthropicUsage            `json:"usage"`
}

type AnthropicContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type AnthropicUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

func NewAnthropicClient(cfg *config.Config) (*AnthropicClient, error) {
	apiKey := cfg.AI.APIKey
	if apiKey == "" || apiKey == "${ANTHROPIC_API_KEY}" {
		apiKey = os.Getenv("ANTHROPIC_API_KEY")
	}

	if apiKey == "" {
		return nil, fmt.Errorf("ANTHROPIC_API_KEY not set")
	}

	return &AnthropicClient{
		apiKey:        apiKey,
		config:        cfg,
		model:         cfg.AI.Model,
		fallbackModel: cfg.AI.FallbackModel,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}, nil
}

func (c *AnthropicClient) AnalyzeFlake(ctx context.Context, input *Input) (*types.AIAnalysis, *Metrics, error) {
	startTime := time.Now()

	rateLimiter := GetRateLimiter("anthropic")
	rateLimiter.Wait()

	model := c.model
	if c.ShouldUseFallback(input) {
		model = c.fallbackModel
	}

	systemPrompt := SystemPrompt
	userPrompt := BuildAnalysisPrompt(input)

	reqBody := AnthropicRequest{
		Model:       model,
		MaxTokens:   c.config.AI.MaxTokens,
		Temperature: c.config.AI.Temperature,
		System:      systemPrompt,
		Messages: []AnthropicMessage{
			{
				Role:    "user",
				Content: userPrompt,
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST",
		"https://api.anthropic.com/v1/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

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

	var apiResp AnthropicResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, nil, fmt.Errorf("failed to parse response: %w", err)
	}

	var responseText string
	for _, block := range apiResp.Content {
		if block.Type == "text" {
			responseText += block.Text
		}
	}

	if responseText == "" {
		return nil, nil, fmt.Errorf("empty response from Claude")
	}

	output, err := ParseAIResponse(responseText)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	inputTokens := apiResp.Usage.InputTokens
	outputTokens := apiResp.Usage.OutputTokens
	totalTokens := inputTokens + outputTokens
	cost := EstimateCost(model, inputTokens, outputTokens)
	duration := time.Since(startTime).Milliseconds()

	metrics := &Metrics{
		Model:      model,
		TokensUsed: totalTokens,
		Cost:       cost,
		Duration:   duration,
		CacheHit:   false,
	}

	analysis := ConvertToAnalysis(output, metrics)

	return analysis, metrics, nil
}

func (c *AnthropicClient) ShouldUseFallback(input *Input) bool {
	complexityScore := 0

	if len(input.DetectedPatterns) >= 3 {
		complexityScore += 2
	}

	if len(input.TestCode) > 800 {
		complexityScore += 2
	}

	if len(input.Logs) > 10 {
		complexityScore += 1
	}

	if input.StackTrace != "" {
		complexityScore += 1
	}

	return complexityScore < 3 && c.fallbackModel != ""
}
