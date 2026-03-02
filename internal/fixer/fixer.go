package fixer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"whyflaky/internal/ai"
	"whyflaky/internal/analyzer"
	"whyflaky/internal/config"
	"whyflaky/internal/types"
)

type Fixer struct {
	config      *config.Config
	ai          ai.Client
	analyzer    *analyzer.Analyzer
	transformer *Transformer
	validator   *Validator
	rollback    *Rollback
	patterns    []TransformPattern
}

func NewFixer(cfg *config.Config) (*Fixer, error) {
	var aiClient ai.Client
	var err error

	if cfg.AI.APIKey != "" {
		aiClient, err = ai.NewClient(cfg)
		if err != nil {
			aiClient = nil
		}
	}

	analyzerInst, err := analyzer.NewAnalyzer(cfg, false)
	if err != nil {
		return nil, fmt.Errorf("failed to create analyzer: %w", err)
	}

	transformer := NewTransformer()
	validator := NewValidator()
	rollback, err := NewRollback()
	if err != nil {
		return nil, fmt.Errorf("failed to create rollback: %w", err)
	}

	patterns := GetAllPatterns()

	return &Fixer{
		config:      cfg,
		ai:          aiClient,
		analyzer:    analyzerInst,
		transformer: transformer,
		validator:   validator,
		rollback:    rollback,
		patterns:    patterns,
	}, nil
}

func (f *Fixer) Fix(opts FixOptions) (*FixResult, error) {
	result := &FixResult{}

	code, err := os.ReadFile(opts.FilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	if opts.Framework == "" {
		opts.Framework = f.detectFramework(opts.FilePath, code)
	}

	testCase := &types.TestCase{
		Name:       filepath.Base(opts.FilePath),
		Code:       string(code),
		FilePath:   opts.FilePath,
		Framework:  opts.Framework,
		LineNumber: 1,
	}

	report, err := f.analyzer.Analyze(context.Background(), testCase, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze test case: %w", err)
	}

	if len(report.DetectedPatterns) == 0 {
		return result, nil
	}

	fixes, err := f.generateFixes(testCase, report.DetectedPatterns, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to generate fixes: %w", err)
	}

	fixes = f.deduplicateFixes(fixes)

	result.Fixes = fixes

	if opts.DryRun {
		return result, nil
	}

	if !opts.Validate {
		if err := f.rollback.CreateBackup(opts.FilePath); err != nil {
			return nil, fmt.Errorf("failed to create backup: %w", err)
		}
	}

	applied, skipped, err := f.applyFixes(opts.FilePath, fixes, opts.Interactive)
	if err != nil {
		return nil, fmt.Errorf("failed to apply fixes: %w", err)
	}

	result.Applied = applied
	result.Skipped = skipped

	if opts.Validate && len(applied) > 0 {
		if err := f.rollback.CreateBackup(opts.FilePath); err != nil {
			return nil, fmt.Errorf("failed to create backup: %w", err)
		}

		passed, err := f.validator.ValidateTest(opts.FilePath, opts.Framework)
		if err != nil {
			return nil, fmt.Errorf("failed to validate test: %w", err)
		}

		result.TestsPassed = passed

		if !passed {
			if err := f.rollback.Restore(opts.FilePath); err != nil {
				return nil, fmt.Errorf("failed to rollback: %w", err)
			}
			result.RolledBack = true
		}
	}

	return result, nil
}

func (f *Fixer) generateFixes(testCase *types.TestCase, patterns []types.Pattern, opts FixOptions) ([]Fix, error) {
	var fixes []Fix

	minConfidence := MinConfidenceConservative
	if opts.Mode == ModeAggressive {
		minConfidence = MinConfidenceAggressive
	}

	for _, pattern := range patterns {
		if pattern.Confidence < minConfidence {
			continue
		}

		patternFixes, err := f.generateFixesForPattern(testCase, pattern, opts.Framework)
		if err != nil {
			continue
		}

		fixes = append(fixes, patternFixes...)
	}

	aiFixes, err := f.generateAIFixes(testCase, patterns)
	if err == nil {
		fixes = append(fixes, aiFixes...)
	}

	return fixes, nil
}

func (f *Fixer) generateFixesForPattern(testCase *types.TestCase, pattern types.Pattern, framework string) ([]Fix, error) {
	var fixes []Fix

	for _, tp := range f.patterns {
		if tp.PatternType != string(pattern.Type) {
			continue
		}

		if len(tp.Frameworks) > 0 && !contains(tp.Frameworks, framework) {
			continue
		}

		matches := tp.Detect(testCase.Code, framework)
		for _, match := range matches {
			newCode, err := tp.Transform(match, framework)
			if err != nil {
				continue
			}

			fixes = append(fixes, Fix{
				Pattern:     pattern,
				FilePath:    testCase.FilePath,
				LineStart:   testCase.LineNumber,
				LineEnd:     testCase.LineNumber,
				OldCode:     match.MatchedCode,
				NewCode:     newCode,
				Explanation: fmt.Sprintf("Fix %s pattern", tp.Name),
				Confidence:  tp.Confidence,
			})
		}
	}

	return fixes, nil
}

func (f *Fixer) generateAIFixes(testCase *types.TestCase, patterns []types.Pattern) ([]Fix, error) {
	if f.ai == nil {
		return nil, nil
	}

	if len(patterns) == 0 {
		return nil, nil
	}

	ctx := context.Background()

	input := &ai.Input{
		TestCase:         testCase,
		TestName:         testCase.Name,
		Framework:        testCase.Framework,
		TestCode:         testCase.Code,
		DetectedPatterns: patterns,
	}

	fixerPrompt := buildFixerPrompt(input)

	reqBody := aiFixerRequest{
		Model:       f.config.AI.Model,
		MaxTokens:   f.config.AI.MaxTokens,
		Temperature: f.config.AI.Temperature,
		System:      aiFixerSystemPrompt,
		Messages: []aiFixerMessage{
			{
				Role:    "user",
				Content: fixerPrompt,
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST",
		"https://api.anthropic.com/v1/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	apiKey := f.config.AI.APIKey
	if apiKey == "" || apiKey == "${ANTHROPIC_API_KEY}" {
		apiKey = os.Getenv("ANTHROPIC_API_KEY")
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	httpClient := &http.Client{Timeout: 60 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var aiResp aiFixerResponse
	if err := json.Unmarshal(body, &aiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	var responseText string
	for _, block := range aiResp.Content {
		if block.Type == "text" {
			responseText += block.Text
		}
	}

	if responseText == "" {
		return nil, nil
	}

	fixes, err := parseFixerResponse(responseText, testCase, patterns)
	if err != nil {
		return nil, fmt.Errorf("failed to parse fixes: %w", err)
	}

	return fixes, nil
}

type aiFixerRequest struct {
	Model       string            `json:"model"`
	MaxTokens   int               `json:"max_tokens"`
	Temperature float64           `json:"temperature,omitempty"`
	System      string            `json:"system,omitempty"`
	Messages    []aiFixerMessage  `json:"messages"`
}

type aiFixerMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type aiFixerResponse struct {
	ID      string               `json:"id"`
	Type    string               `json:"type"`
	Role    string               `json:"role"`
	Content []aiFixerContentBlock `json:"content"`
	Model   string               `json:"model"`
	Usage   aiFixerUsage         `json:"usage"`
}

type aiFixerContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type aiFixerUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

type aiFixerOutput struct {
	Fixes []aiFix `json:"fixes"`
}

type aiFix struct {
	PatternType string `json:"patternType"`
	LineStart   int    `json:"lineStart"`
	LineEnd     int    `json:"lineEnd"`
	OldCode     string `json:"oldCode"`
	NewCode     string `json:"newCode"`
	Explanation string `json:"explanation"`
}

const aiFixerSystemPrompt = `You are an expert at fixing flaky tests. Generate code fixes for detected patterns.

Output ONLY valid JSON in this format:
{
  "fixes": [
    {
      "patternType": "timing",
      "lineStart": 5,
      "lineEnd": 7,
      "oldCode": "setTimeout(() => {}, 1000)",
      "newCode": "await new Promise(resolve => setTimeout(resolve, 1000))",
      "explanation": "Added await to handle async timing"
    }
  ]
}

Do not include any text outside the JSON.`

func buildFixerPrompt(input *ai.Input) string {
	var sb strings.Builder

	sb.WriteString("Generate code fixes for these flaky test patterns:\n\n")
	sb.WriteString(fmt.Sprintf("Framework: %s\n\n", input.Framework))
	sb.WriteString("Test Code:\n```" + input.Framework + "\n")
	sb.WriteString(input.TestCode)
	sb.WriteString("\n```\n\n")

	sb.WriteString("Detected Patterns:\n")
	for i, pattern := range input.DetectedPatterns {
		sb.WriteString(fmt.Sprintf("%d. Type: %s, Confidence: %.0f%%\n",
			i+1, pattern.Type, pattern.Confidence*100))
		sb.WriteString(fmt.Sprintf("   Description: %s\n", pattern.Description))
		if len(pattern.Evidence) > 0 {
			sb.WriteString("   Evidence:\n")
			for _, evidence := range pattern.Evidence {
				sb.WriteString(fmt.Sprintf("   - %s\n", evidence))
			}
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\nGenerate fixes for each pattern. Output only valid JSON.")

	return sb.String()
}

func parseFixerResponse(response string, testCase *types.TestCase, patterns []types.Pattern) ([]Fix, error) {
	jsonStr := extractFixerJSON(response)
	if jsonStr == "" {
		return nil, nil
	}

	var output aiFixerOutput
	if err := json.Unmarshal([]byte(jsonStr), &output); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	var fixes []Fix
	for _, fix := range output.Fixes {
		pattern := findPatternByType(patterns, fix.PatternType)
		confidence := 0.7
		if pattern != nil {
			confidence = pattern.Confidence
		}

		p := types.Pattern{}
		if pattern != nil {
			p = *pattern
		}

		fixes = append(fixes, Fix{
			Pattern:     p,
			FilePath:    testCase.FilePath,
			LineStart:   fix.LineStart,
			LineEnd:     fix.LineEnd,
			OldCode:     fix.OldCode,
			NewCode:     fix.NewCode,
			Explanation: fix.Explanation,
			Confidence:  confidence,
		})
	}

	return fixes, nil
}

func extractFixerJSON(text string) string {
	start := strings.Index(text, "```json")
	if start != -1 {
		start += 7
		end := strings.Index(text[start:], "```")
		if end != -1 {
			return strings.TrimSpace(text[start : start+end])
		}
	}

	start = strings.Index(text, "{")
	if start != -1 {
		braceCount := 0
		for i := start; i < len(text); i++ {
			if text[i] == '{' {
				braceCount++
			} else if text[i] == '}' {
				braceCount--
				if braceCount == 0 {
					return strings.TrimSpace(text[start : i+1])
				}
			}
		}
	}

	return ""
}

func findPatternByType(patterns []types.Pattern, patternType string) *types.Pattern {
	for _, p := range patterns {
		if string(p.Type) == patternType {
			return &p
		}
	}
	return nil
}

func (f *Fixer) applyFixes(filePath string, fixes []Fix, interactive bool) (applied []Fix, skipped []Fix, err error) {
	if len(fixes) == 0 {
		return nil, nil, nil
	}

	code, err := os.ReadFile(filePath)
	if err != nil {
		return nil, nil, err
	}

	newCode := string(code)

	for _, fix := range fixes {
		if interactive {
			if !f.promptUserForFix(fix) {
				skipped = append(skipped, fix)
				continue
			}
		}

		newCode, err = f.transformer.ApplyFix(newCode, fix)
		if err != nil {
			skipped = append(skipped, fix)
			continue
		}

		applied = append(applied, fix)
	}

	if len(applied) > 0 {
		if err := os.WriteFile(filePath, []byte(newCode), 0600); err != nil {
			return nil, nil, err
		}
	}

	return applied, skipped, nil
}

func (f *Fixer) promptUserForFix(fix Fix) bool {
	fmt.Printf("\n=== Proposed Fix ===\n")
	fmt.Printf("Pattern: %s\n", fix.Pattern.Type)
	fmt.Printf("Confidence: %.2f\n", fix.Confidence)
	fmt.Printf("Explanation: %s\n\n", fix.Explanation)
	fmt.Printf("Old code:\n%s\n\n", fix.OldCode)
	fmt.Printf("New code:\n%s\n\n", fix.NewCode)
	fmt.Print("Apply this fix? [y/N]: ")

	var response string
	_, _ = fmt.Scanln(&response)

	return response == "y" || response == "Y"
}

func (f *Fixer) detectFramework(filePath string, code []byte) string {
	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".py":
		return "pytest"
	case ".go":
		return "go"
	case ".test.js", ".test.jsx", ".test.ts", ".test.tsx":
		if strings.Contains(string(code), "@playwright/test") {
			return "playwright"
		}
		if strings.Contains(string(code), "vitest") {
			return "vitest"
		}
		if strings.Contains(string(code), "mocha") {
			return "mocha"
		}
		return "jest"
	case ".js", ".jsx", ".ts", ".tsx":
		if strings.Contains(string(code), "@playwright/test") {
			return "playwright"
		}
		if strings.Contains(string(code), "vitest") {
			return "vitest"
		}
		if strings.Contains(string(code), "mocha") {
			return "mocha"
		}
		return "jest"
	default:
		return "jest"
	}
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func (f *Fixer) deduplicateFixes(fixes []Fix) []Fix {
	seen := make(map[string]bool)
	var unique []Fix

	for _, fix := range fixes {
		key := fmt.Sprintf("%s->%s", fix.OldCode, fix.NewCode)
		if !seen[key] {
			seen[key] = true
			unique = append(unique, fix)
		}
	}

	return unique
}
