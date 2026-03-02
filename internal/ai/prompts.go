package ai

import (
	"encoding/json"
	"fmt"
	"strings"

	"whyflaky/internal/types"
)

const SystemPrompt = `You are an expert software engineer specializing in debugging flaky tests.
Your role is to analyze test code, logs, and patterns to provide actionable insights about why tests fail intermittently.

Guidelines:
- Focus on identifying the ROOT CAUSE of flakiness
- Point to specific code lines that are suspicious
- Rank possible causes by confidence
- Provide clear, technical reasoning
- Be honest about uncertainty

DO NOT:
- Suggest automatic fixes or code changes
- Promise 100% accuracy
- Make assumptions without evidence

DO:
- Explain likely root causes based on evidence
- Identify suspicious code patterns
- Rank causes by confidence level
- Provide context for your reasoning`

func BuildAnalysisPrompt(input *Input) string {
	var sb strings.Builder

	sb.WriteString("Analyze this flaky test:\n\n")

	sb.WriteString(fmt.Sprintf("Test Name: %s\n", input.TestName))
	sb.WriteString(fmt.Sprintf("Framework: %s\n\n", input.Framework))

	sb.WriteString("Test Code:\n")
	sb.WriteString("```" + input.Framework + "\n")
	sb.WriteString(input.TestCode)
	sb.WriteString("\n```\n\n")

	if len(input.DetectedPatterns) > 0 {
		sb.WriteString("Detected Patterns (from heuristic analysis):\n")
		for i, pattern := range input.DetectedPatterns {
			sb.WriteString(fmt.Sprintf("%d. %s (Confidence: %.0f%%, Severity: %s)\n",
				i+1, pattern.Description, pattern.Confidence*100, pattern.Severity))

			if len(pattern.Evidence) > 0 {
				sb.WriteString("   Evidence:\n")
				for _, evidence := range pattern.Evidence {
					sb.WriteString(fmt.Sprintf("   - %s\n", evidence))
				}
			}
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	if len(input.Logs) > 0 {
		sb.WriteString("Test Logs:\n")
		sb.WriteString("```\n")
		maxLogLines := 50
		for i, log := range input.Logs {
			if i >= maxLogLines {
				sb.WriteString(fmt.Sprintf("... (%d more lines)\n", len(input.Logs)-maxLogLines))
				break
			}
			sb.WriteString(log + "\n")
		}
		sb.WriteString("```\n\n")
	}

	if input.StackTrace != "" {
		sb.WriteString("Stack Trace:\n")
		sb.WriteString("```\n")
		sb.WriteString(input.StackTrace)
		sb.WriteString("\n```\n\n")
	}

	if input.GitHistory != nil && len(input.GitHistory.RecentChanges) > 0 {
		sb.WriteString("Recent Git Changes:\n")
		for i, commit := range input.GitHistory.RecentChanges {
			if i >= 5 {
				break
			}
			hashShort := commit.Hash
			if len(hashShort) > 8 {
				hashShort = hashShort[:8]
			}
			sb.WriteString(fmt.Sprintf("- %s: %s (%s)\n",
				hashShort, commit.Message, commit.Date.Format("2006-01-02")))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("Provide your analysis in the following JSON format:\n")
	sb.WriteString("```json\n")
	sb.WriteString(`{
  "summary": "One-line summary of the root cause",
  "rootCause": "Most likely root cause",
  "explanation": "Detailed technical explanation of why this test is flaky",
  "confidence": 0.85,
  "suspiciousLines": [
    {"line": 42, "reason": "Why this line is suspicious", "confidence": 0.8}
  ],
  "recommendations": [
    {"priority": 1, "title": "Short title", "description": "What to investigate or fix"}
  ]
}`)
	sb.WriteString("\n```\n")

	return sb.String()
}

func ParseAIResponse(response string) (*Output, error) {
	jsonStr := extractJSON(response)
	if jsonStr == "" {
		return nil, fmt.Errorf("no JSON found in response")
	}

	var output Output
	if err := json.Unmarshal([]byte(jsonStr), &output); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return &output, nil
}

func extractJSON(text string) string {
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

func ConvertToAnalysis(output *Output, metrics *Metrics) *types.AIAnalysis {
	return &types.AIAnalysis{
		Summary:     output.Summary,
		RootCause:   output.RootCause,
		Explanation: output.Explanation,
		Confidence:  output.Confidence,
		Model:       metrics.Model,
		TokensUsed:  metrics.TokensUsed,
		Cost:        metrics.Cost,
	}
}
