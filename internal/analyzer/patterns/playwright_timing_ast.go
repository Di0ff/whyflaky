package patterns

import (
	"strings"

	"whyflaky/internal/parser/playwright_parser"
	"whyflaky/internal/types"
)

type PlaywrightTimingDetectorAST struct {
	enabled       bool
	minConfidence float64
}

func NewPlaywrightTimingDetectorAST(minConfidence float64) *PlaywrightTimingDetectorAST {
	return &PlaywrightTimingDetectorAST{
		enabled:       true,
		minConfidence: minConfidence,
	}
}

func (d *PlaywrightTimingDetectorAST) Name() string {
	return "Playwright Timing Issues (AST)"
}

func (d *PlaywrightTimingDetectorAST) Enabled() bool {
	return d.enabled
}

func (d *PlaywrightTimingDetectorAST) Detect(code string, testCase *types.TestCase) ([]types.Pattern, error) {
	if testCase.Framework != "playwright" {
		return nil, nil
	}

	parser := playwright_parser.NewPlaywrightParser()
	ast, err := parser.Parse([]byte(code))
	if err != nil {
		return d.fallbackDetect(code)
	}

	var patterns []types.Pattern

	waits, _ := ast.FindWaitOperations()
	interactions, _ := ast.FindPageInteractions()
	networkReqs, _ := ast.FindNetworkRequests()

	if pattern := d.detectWaitForTimeout(waits); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectMissingWaits(interactions, waits); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectGotoWithoutWait(networkReqs, waits); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if len(patterns) == 0 {
		return d.fallbackDetect(code)
	}

	filtered := make([]types.Pattern, 0)
	for _, p := range patterns {
		if p.Confidence >= d.minConfidence {
			filtered = append(filtered, p)
		}
	}

	return filtered, nil
}

func (d *PlaywrightTimingDetectorAST) fallbackDetect(code string) ([]types.Pattern, error) {
	var patterns []types.Pattern

	if strings.Contains(code, "waitForTimeout") {
		patterns = append(patterns, types.Pattern{
			Type:        types.PatternTypeTiming,
			Confidence:  0.95,
			Description: "Test uses waitForTimeout() which is a STRONG anti-pattern in Playwright",
			Evidence:    []string{"waitForTimeout found"},
			LineNumbers: []int{1},
			Severity:    "critical",
		})
	}

	if (strings.Contains(code, "page.click") || strings.Contains(code, "page.fill")) &&
		!strings.Contains(code, "waitForSelector") &&
		!strings.Contains(code, "waitForLoadState") {
		patterns = append(patterns, types.Pattern{
			Type:        types.PatternTypeTiming,
			Confidence:  0.75,
			Description: "Test performs interactions without explicit waits",
			Evidence:    []string{"page.click/fill without waitFor"},
			LineNumbers: []int{1},
			Severity:    "high",
		})
	}

	return patterns, nil
}

func (d *PlaywrightTimingDetectorAST) detectWaitForTimeout(waits []playwright_parser.WaitOperation) *types.Pattern {
	for _, wait := range waits {
		if wait.Method == "waitForTimeout" {
			return &types.Pattern{
				Type:        types.PatternTypeTiming,
				Confidence:  0.95,
				Description: "Test uses waitForTimeout() which is a STRONG anti-pattern in Playwright. Use waitForSelector, waitForLoadState, or waitForFunction instead.",
				Evidence:    []string{wait.Arguments},
				LineNumbers: []int{wait.LineNumber},
				Severity:    "critical",
			}
		}
	}
	return nil
}

func (d *PlaywrightTimingDetectorAST) detectMissingWaits(
	interactions []playwright_parser.PageInteraction,
	waits []playwright_parser.WaitOperation,
) *types.Pattern {
	if len(interactions) == 0 {
		return nil
	}

	hasAnyWait := len(waits) > 0

	if !hasAnyWait {
		evidence := make([]string, 0, len(interactions))
		lineNumbers := make([]int, 0, len(interactions))

		for _, interaction := range interactions[:min(len(interactions), 3)] {
			evidence = append(evidence, interaction.Arguments)
			lineNumbers = append(lineNumbers, interaction.LineNumber)
		}

		return &types.Pattern{
			Type:        types.PatternTypeTiming,
			Confidence:  0.88,
			Description: "Test performs interactions (click, fill, type) without explicit waits. Add waitForSelector or waitForLoadState before interactions to avoid race conditions.",
			Evidence:    evidence,
			LineNumbers: lineNumbers,
			Severity:    "high",
		}
	}

	return nil
}

func (d *PlaywrightTimingDetectorAST) detectGotoWithoutWait(
	networkReqs []playwright_parser.NetworkRequest,
	waits []playwright_parser.WaitOperation,
) *types.Pattern {
	for _, req := range networkReqs {
		if req.Method == "goto" {
			hasWaitForLoadState := false
			for _, wait := range waits {
				if wait.Method == "waitForLoadState" {
					hasWaitForLoadState = true
					break
				}
			}

			if !hasWaitForLoadState {
				return &types.Pattern{
					Type:        types.PatternTypeTiming,
					Confidence:  0.80,
					Description: "page.goto() used without waitForLoadState. Add await page.waitForLoadState('networkidle') or 'domcontentloaded' after navigation.",
					Evidence:    []string{req.URL},
					LineNumbers: []int{req.LineNumber},
					Severity:    "medium",
				}
			}
		}
	}
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
