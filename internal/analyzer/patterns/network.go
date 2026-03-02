package patterns

import (
	"bufio"
	"strings"

	"whyflaky/internal/types"
)

type NetworkDetector struct {
	minConfidence float64
	enabled       bool
}

const (
	httpPrefix  = "http" + "://"
	httpsPrefix = "https" + "://"
)

func NewNetworkDetector(minConfidence float64) *NetworkDetector {
	return &NetworkDetector{
		minConfidence: minConfidence,
		enabled:       true,
	}
}

func (d *NetworkDetector) Name() string {
	return "Network Flakiness"
}

func (d *NetworkDetector) Enabled() bool {
	return d.enabled
}

func (d *NetworkDetector) Detect(code string, _ *types.TestCase) ([]types.Pattern, error) {
	var patterns []types.Pattern

	if pattern := d.detectUnmockedHTTP(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectExternalAPIs(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectNoRetry(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	filtered := make([]types.Pattern, 0)
	for _, p := range patterns {
		if p.Confidence >= d.minConfidence {
			filtered = append(filtered, p)
		}
	}

	return filtered, nil
}

func (d *NetworkDetector) detectUnmockedHTTP(code string) *types.Pattern {
	httpPatterns := []string{"fetch(", "axios.", "http.", "request("}

	var evidence []string
	var lineNumbers []int
	foundHTTP := false

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		for _, pattern := range httpPatterns {
			if strings.Contains(line, pattern) {
				foundHTTP = true
				evidence = append(evidence, strings.TrimSpace(line))
				lineNumbers = append(lineNumbers, lineNum)
				break
			}
		}
	}

	if !foundHTTP {
		return nil
	}

	hasMocking := strings.Contains(code, "mock") ||
		strings.Contains(code, "jest.fn") ||
		strings.Contains(code, "stub") ||
		strings.Contains(code, "spy")

	if hasMocking {
		return &types.Pattern{
			Type:        types.PatternTypeNetwork,
			Confidence:  0.3,
			Description: "HTTP calls found but mocking detected",
			Evidence:    evidence,
			LineNumbers: lineNumbers,
			Severity:    "low",
		}
	}

	return &types.Pattern{
		Type:        types.PatternTypeNetwork,
		Confidence:  0.85,
		Description: "Unmocked HTTP calls detected - external network dependency",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *NetworkDetector) detectExternalAPIs(code string) *types.Pattern {
	if !strings.Contains(code, httpPrefix) && !strings.Contains(code, httpsPrefix) {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, httpPrefix) || strings.Contains(line, httpsPrefix) {
			if !strings.Contains(line, "localhost") && !strings.Contains(line, "127.0.0.1") {
				evidence = append(evidence, strings.TrimSpace(line))
				lineNumbers = append(lineNumbers, lineNum)
			}
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeNetwork,
		Confidence:  0.9,
		Description: "External API URLs found - dependency on external services",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *NetworkDetector) detectNoRetry(code string) *types.Pattern {
	hasNetworkCalls := strings.Contains(code, "fetch(") ||
		strings.Contains(code, "axios.") ||
		strings.Contains(code, "http.")

	if !hasNetworkCalls {
		return nil
	}

	hasRetry := strings.Contains(code, "retry") ||
		strings.Contains(code, "for (") ||
		strings.Contains(code, "while (")

	if hasRetry {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "fetch(") || strings.Contains(line, "axios.") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	return &types.Pattern{
		Type:        types.PatternTypeNetwork,
		Confidence:  0.6,
		Description: "Network calls without retry mechanism",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}
