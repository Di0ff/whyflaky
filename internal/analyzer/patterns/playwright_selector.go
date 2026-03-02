package patterns

import (
	"bufio"
	"regexp"
	"strings"

	"whyflaky/internal/types"
)

type PlaywrightSelectorDetector struct {
	enabled bool
}

func NewPlaywrightSelectorDetector() *PlaywrightSelectorDetector {
	return &PlaywrightSelectorDetector{
		enabled: true,
	}
}

func (d *PlaywrightSelectorDetector) Name() string {
	return "Playwright Selector Issues"
}

func (d *PlaywrightSelectorDetector) Enabled() bool {
	return d.enabled
}

func (d *PlaywrightSelectorDetector) Detect(code string, testCase *types.TestCase) ([]types.Pattern, error) {
	if testCase.Framework != "playwright" {
		return nil, nil
	}

	ctx, err := BuildPlaywrightContext(code, testCase)
	if err != nil || ctx == nil {
		return nil, nil
	}

	var patterns []types.Pattern

	if pattern := d.detectFragileSelectors(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectTextSelectors(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectXPathSelectors(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectDynamicIDs(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectMissingTestIds(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	quality := ctx.GetSelectorQuality()
	if quality == "needs-improvement" && len(patterns) > 0 {
			patterns = append(patterns, types.Pattern{
				Type:        types.PatternTypeRandom,
				Confidence:  0.75,
				Description: "Consider adopting Playwright's recommended selector strategy: prioritize getByRole, getByTestId, then fallback to CSS selectors. This makes tests more resilient to UI changes.",
				Evidence:    []string{"Multiple selector issues detected"},
				LineNumbers: []int{1},
				Severity:    "medium",
			})
	}

	return patterns, nil
}

func scanCodeForPattern(code string, pattern *regexp.Regexp) ([]string, []int) {
	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if pattern.MatchString(line) {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	return evidence, lineNumbers
}

func (d *PlaywrightSelectorDetector) detectFragileSelectors(code string, _ *PlaywrightContext) *types.Pattern {
	fragilePattern := regexp.MustCompile(`:nth-child|:first-child|:last-child|:nth-of-type|:nth-last-child`)

	if !fragilePattern.MatchString(code) {
		return nil
	}

	evidence, lineNumbers := scanCodeForPattern(code, fragilePattern)

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRandom,
		Confidence:  0.90,
		Description: "Uses positional CSS selectors (:nth-child, :first-child, etc.) which are fragile and break when DOM structure changes. Use data-testid or role-based selectors instead.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *PlaywrightSelectorDetector) detectTextSelectors(code string, _ *PlaywrightContext) *types.Pattern {
	textPattern := regexp.MustCompile(`text=|:has-text\(`)

	if !textPattern.MatchString(code) {
		return nil
	}

	hasExact := strings.Contains(code, "text=") && strings.Contains(code, ">> ")

	if hasExact {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "text=") || strings.Contains(line, ":has-text") {
			if strings.Contains(line, ">> ") {
				continue
			}

			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRandom,
		Confidence:  0.75,
		Description: "Uses text-based selectors without exact match. Partial text matches can be flaky. Use getByRole, getByTestId, or exact text match.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}

func (d *PlaywrightSelectorDetector) detectXPathSelectors(code string, _ *PlaywrightContext) *types.Pattern {
	xpathPattern := regexp.MustCompile(`xpath=|['"(]\s*//[a-zA-Z][\w\[\]@='"\-]*`)

	if !xpathPattern.MatchString(code) {
		return nil
	}

	evidence, lineNumbers := scanCodeForPattern(code, xpathPattern)

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRandom,
		Confidence:  0.82,
		Description: "Uses XPath selectors which are verbose and fragile. Prefer CSS selectors, getByRole, or data-testid attributes.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}

func (d *PlaywrightSelectorDetector) detectDynamicIDs(code string, _ *PlaywrightContext) *types.Pattern {
	dynamicIDPattern := regexp.MustCompile(`#[\w-]*(uuid|guid|random|timestamp|\d{10,})[\w-]*|id=["'][^"']*\d{5,}[^"']*["']`)

	if !dynamicIDPattern.MatchString(code) {
		return nil
	}

	evidence, lineNumbers := scanCodeForPattern(code, dynamicIDPattern)

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRandom,
		Confidence:  0.85,
		Description: "Selectors appear to use dynamically generated IDs (timestamps, UUIDs, etc.). These will fail on every run. Use stable data-testid or role-based selectors.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "critical",
	}
}

func (d *PlaywrightSelectorDetector) detectMissingTestIds(code string, _ *PlaywrightContext) *types.Pattern {
	hasComplexSelectors := strings.Count(code, "page.locator") > 3 ||
		strings.Count(code, "page.querySelector") > 2

	if !hasComplexSelectors {
		return nil
	}

	usesTestId := strings.Contains(code, "data-testid") ||
		strings.Contains(code, "getByTestId") ||
		strings.Contains(code, "test-id")

	if usesTestId {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRandom,
		Confidence:  0.70,
		Description: "Test uses many complex selectors. Consider adding data-testid attributes to key elements for more stable and maintainable selectors.",
		Evidence:    []string{"Multiple complex selectors found without data-testid"},
		LineNumbers: []int{1},
		Severity:    "low",
	}
}
