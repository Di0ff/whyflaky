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

type OpenAIClient struct {
	apiKey        string
	config        *config.Config
	model         string
	fallbackModel string
	httpClient    *http.Client
}

type OpenAIRequest struct {
	Model       string          `json:"model"`
	Messages    []OpenAIMessage `json:"messages"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Temperature float64         `json:"temperature,omitempty"`
}

type OpenAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenAIResponse struct {
	ID      string              `json:"id"`
	Choices []OpenAIChoice      `json:"choices"`
	Usage   OpenAIUsage         `json:"usage"`
}

type OpenAIChoice struct {
	Message      OpenAIMessage `json:"message"`
	FinishReason string        `json:"finish_reason"`
}

type OpenAIUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

func NewOpenAIClient(cfg *config.Config) (*OpenAIClient, error) {
	apiKey := cfg.AI.APIKey
	if apiKey == "" || apiKey == "${OPENAI_API_KEY}" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}

	if apiKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY not set")
	}

	return &OpenAIClient{
		apiKey:        apiKey,
		config:        cfg,
		model:         cfg.AI.Model,
		fallbackModel: cfg.AI.FallbackModel,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}, nil
}

func (c *OpenAIClient) AnalyzeFlake(ctx context.Context, input *Input) (*types.AIAnalysis, *Metrics, error) {
	startTime := time.Now()

	rateLimiter := GetRateLimiter("openai")
	rateLimiter.Wait()

	model := c.model
	if c.ShouldUseFallback(input) && c.fallbackModel != "" {
		model = c.fallbackModel
	}

	systemPrompt := SystemPrompt
	userPrompt := BuildAnalysisPrompt(input)

	reqBody := OpenAIRequest{
		Model: model,
		Messages: []OpenAIMessage{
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
		"https://api.openai.com/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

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

	var apiResp OpenAIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(apiResp.Choices) == 0 {
		return nil, nil, fmt.Errorf("empty response from OpenAI")
	}

	responseText := apiResp.Choices[0].Message.Content

	output, err := ParseAIResponse(responseText)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	inputTokens := apiResp.Usage.PromptTokens
	outputTokens := apiResp.Usage.CompletionTokens
	totalTokens := apiResp.Usage.TotalTokens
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

func (c *OpenAIClient) ShouldUseFallback(input *Input) bool {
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