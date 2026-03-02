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

type OllamaClient struct {
	config     *config.Config
	model      string
	baseURL    string
	httpClient *http.Client
}

type OllamaRequest struct {
	Model   string `json:"model"`
	Prompt  string `json:"prompt"`
	Stream  bool   `json:"stream"`
	Options OllamaOptions `json:"options,omitempty"`
}

type OllamaOptions struct {
	Temperature float64 `json:"temperature,omitempty"`
	NumPredict  int     `json:"num_predict,omitempty"`
}

type OllamaResponse struct {
	Model     string `json:"model"`
	Response  string `json:"response"`
	Done      bool   `json:"done"`
	Context   []int  `json:"context,omitempty"`
	TotalDuration int64 `json:"total_duration,omitempty"`
	PromptEvalCount int `json:"prompt_eval_count,omitempty"`
	EvalCount int `json:"eval_count,omitempty"`
}

func NewOllamaClient(cfg *config.Config) (*OllamaClient, error) {
	baseURL := cfg.AI.BaseURL
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}

	return &OllamaClient{
		config:  cfg,
		model:   cfg.AI.Model,
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}, nil
}

func (c *OllamaClient) AnalyzeFlake(ctx context.Context, input *Input) (*types.AIAnalysis, *Metrics, error) {
	startTime := time.Now()

	rateLimiter := GetRateLimiter("ollama")
	rateLimiter.Wait()

	systemPrompt := SystemPrompt
	userPrompt := BuildAnalysisPrompt(input)

	fullPrompt := fmt.Sprintf("%s\n\nUser: %s\n\nAssistant:", systemPrompt, userPrompt)

	reqBody := OllamaRequest{
		Model:  c.model,
		Prompt: fullPrompt,
		Stream: false,
		Options: OllamaOptions{
			Temperature: c.config.AI.Temperature,
			NumPredict:  c.config.AI.MaxTokens,
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/api/generate", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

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

	var apiResp OllamaResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, nil, fmt.Errorf("failed to parse response: %w", err)
	}

	responseText := apiResp.Response

	output, err := ParseAIResponse(responseText)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	inputTokens := apiResp.PromptEvalCount
	outputTokens := apiResp.EvalCount
	totalTokens := inputTokens + outputTokens
	duration := time.Since(startTime).Milliseconds()

	metrics := &Metrics{
		Model:      c.model,
		TokensUsed: totalTokens,
		Cost:       0.0,
		Duration:   duration,
		CacheHit:   false,
	}

	analysis := ConvertToAnalysis(output, metrics)

	return analysis, metrics, nil
}

func (c *OllamaClient) ShouldUseFallback(_ *Input) bool {
	return false
}