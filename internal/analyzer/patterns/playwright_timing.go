package patterns

import (
	"bufio"
	"regexp"
	"strings"

	"whyflaky/internal/types"
)

type PlaywrightTimingDetector struct {
	enabled bool
}

func NewPlaywrightTimingDetector() *PlaywrightTimingDetector {
	return &PlaywrightTimingDetector{
		enabled: true,
	}
}

func (d *PlaywrightTimingDetector) Name() string {
	return "Playwright Timing/Wait Issues"
}

func (d *PlaywrightTimingDetector) Enabled() bool {
	return d.enabled
}

func (d *PlaywrightTimingDetector) Detect(code string, testCase *types.TestCase) ([]types.Pattern, error) {
	if testCase.Framework != "playwright" {
		return nil, nil
	}

	ctx, err := BuildPlaywrightContext(code, testCase)
	if err != nil || ctx == nil {
		return nil, nil
	}

	var patterns []types.Pattern

	if pattern := d.detectWaitForTimeout(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectMissingWaits(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectGotoWithoutWait(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectHardcodedTimeouts(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectNavigationRace(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if !ctx.IsUsingBestPractices() {
		complexity := ctx.GetTestComplexity()
		if complexity == "high" && !ctx.HasWaitFor {
			patterns = append(patterns, types.Pattern{
				Type:        types.PatternTypeTiming,
				Confidence:  0.85,
				Description: "Complex test without explicit waits. High-complexity tests benefit from explicit waitForSelector or waitForLoadState calls to avoid timing issues.",
				Evidence:    []string{"High complexity test detected with many interactions"},
				LineNumbers: []int{1},
				Severity:    "high",
			})
		}
	}

	return patterns, nil
}

func (d *PlaywrightTimingDetector) detectWaitForTimeout(code string, _ *PlaywrightContext) *types.Pattern {
	waitForTimeoutPattern := regexp.MustCompile(`waitForTimeout\s*\(`)
	if !waitForTimeoutPattern.MatchString(code) {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if strings.Contains(line, "waitForTimeout") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeTiming,
		Confidence:  0.95,
		Description: "Test uses waitForTimeout() which is a STRONG anti-pattern in Playwright. Use waitForSelector, waitForLoadState, or waitForFunction instead.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "critical",
	}
}

func (d *PlaywrightTimingDetector) detectMissingWaits(code string, _ *PlaywrightContext) *types.Pattern {
	hasInteractions := strings.Contains(code, "page.click") ||
		strings.Contains(code, "page.fill") ||
		strings.Contains(code, "page.press") ||
		strings.Contains(code, "page.type")

	if !hasInteractions {
		return nil
	}

	hasWaits := strings.Contains(code, "waitForSelector") ||
		strings.Contains(code, "waitForLoadState") ||
		strings.Contains(code, "waitForFunction") ||
		strings.Contains(code, "waitForNavigation")

	if hasWaits {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "page.click") ||
			strings.Contains(line, "page.fill") ||
			strings.Contains(line, "page.type") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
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

func (d *PlaywrightTimingDetector) detectGotoWithoutWait(code string, _ *PlaywrightContext) *types.Pattern {
	if !strings.Contains(code, "page.goto") {
		return nil
	}

	hasWaitForLoad := strings.Contains(code, "waitForLoadState")

	if hasWaitForLoad {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "page.goto") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeTiming,
		Confidence:  0.80,
		Description: "page.goto() used without waitForLoadState. Add await page.waitForLoadState('networkidle') or 'domcontentloaded' after navigation.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}

func (d *PlaywrightTimingDetector) detectHardcodedTimeouts(code string, _ *PlaywrightContext) *types.Pattern {
	timeoutPattern := regexp.MustCompile(`{\s*timeout:\s*(\d+)\s*}`)

	matches := timeoutPattern.FindAllStringSubmatch(code, -1)
	if len(matches) == 0 {
		return nil
	}

	var evidence []string
	var lineNumbers []int
	hasShortTimeout := false

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if timeoutPattern.MatchString(line) {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)

			if strings.Contains(line, "timeout: 500") ||
				strings.Contains(line, "timeout: 300") ||
				strings.Contains(line, "timeout: 100") {
				hasShortTimeout = true
			}
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	confidence := 0.75
	severity := "medium"
	description := "Hard-coded timeout values can cause flakiness on slow CI systems or under load"

	if hasShortTimeout {
		confidence = 0.90
		severity = "high"
		description = "Very short hard-coded timeouts (<1s) are highly likely to cause flakiness"
	}

	return &types.Pattern{
		Type:        types.PatternTypeTiming,
		Confidence:  confidence,
		Description: description,
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    severity,
	}
}

func (d *PlaywrightTimingDetector) detectNavigationRace(code string, _ *PlaywrightContext) *types.Pattern {
	lines := strings.Split(code, "\n")

	var evidence []string
	var lineNumbers []int

	for i := 0; i < len(lines)-1; i++ {
		currentLine := lines[i]
		nextLine := lines[i+1]

		hasNavTrigger := strings.Contains(currentLine, "page.click") &&
			(strings.Contains(currentLine, "a[href") ||
				strings.Contains(currentLine, "link") ||
				strings.Contains(currentLine, "button"))

		if !hasNavTrigger {
			continue
		}

		hasImmediateAction := (strings.Contains(nextLine, "page.click") ||
			strings.Contains(nextLine, "page.fill") ||
			strings.Contains(nextLine, "page.type")) &&
			!strings.Contains(nextLine, "waitFor")

		if hasImmediateAction {
			evidence = append(evidence, strings.TrimSpace(currentLine))
			evidence = append(evidence, strings.TrimSpace(nextLine))
			lineNumbers = append(lineNumbers, i+1)
			lineNumbers = append(lineNumbers, i+2)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRace,
		Confidence:  0.85,
		Description: "Potential navigation race: action immediately after navigation trigger without wait. Add waitForLoadState or waitForSelector between navigation and next action.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}
