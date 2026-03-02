package patterns

import (
	"bufio"
	"strings"

	"whyflaky/internal/types"
)

type PlaywrightRaceDetector struct {
	enabled bool
}

func NewPlaywrightRaceDetector() *PlaywrightRaceDetector {
	return &PlaywrightRaceDetector{
		enabled: true,
	}
}

func (d *PlaywrightRaceDetector) Name() string {
	return "Playwright UI Race Conditions"
}

func (d *PlaywrightRaceDetector) Enabled() bool {
	return d.enabled
}

func (d *PlaywrightRaceDetector) Detect(code string, testCase *types.TestCase) ([]types.Pattern, error) {
	if testCase.Framework != "playwright" {
		return nil, nil
	}

	ctx, err := BuildPlaywrightContext(code, testCase)
	if err != nil || ctx == nil {
		return nil, nil
	}

	var patterns []types.Pattern

	if pattern := d.detectParallelActions(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectMissingWaitAfterChange(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectEvaluateRace(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectRapidInteractions(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectContextLeaks(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if ctx.HasBrowserFixture && !ctx.HasContextFixture {
		patterns = append(patterns, types.Pattern{
			Type:        types.PatternTypeRace,
			Confidence:  0.70,
			Description: "Test uses browser fixture directly. Consider using context fixture for better test isolation and cleaner resource management.",
			Evidence:    []string{"Browser fixture used without context management"},
			LineNumbers: []int{1},
			Severity:    "low",
		})
	}

	return patterns, nil
}

func (d *PlaywrightRaceDetector) detectParallelActions(code string, _ *PlaywrightContext) *types.Pattern {
	if !strings.Contains(code, "Promise.all") {
		return nil
	}

	hasPageActions := strings.Contains(code, "page.click") ||
		strings.Contains(code, "page.fill") ||
		strings.Contains(code, "page.type")

	if !hasPageActions {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	inPromiseAll := false

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "Promise.all") {
			inPromiseAll = true
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		} else if inPromiseAll && (strings.Contains(line, "page.") || strings.Contains(line, "])")) {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)

			if strings.Contains(line, "])") {
				inPromiseAll = false
			}
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRace,
		Confidence:  0.85,
		Description: "Promise.all with page actions can cause race conditions. Playwright actions auto-wait, so parallel execution may lead to unexpected behavior. Execute actions sequentially unless specifically testing parallel behavior.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *PlaywrightRaceDetector) detectMissingWaitAfterChange(code string, _ *PlaywrightContext) *types.Pattern {
	lines := strings.Split(code, "\n")

	var evidence []string
	var lineNumbers []int

	for i := 0; i < len(lines)-1; i++ {
		currentLine := lines[i]

		triggersDOMChange := strings.Contains(currentLine, "page.click") ||
			strings.Contains(currentLine, "page.fill") ||
			strings.Contains(currentLine, "page.check")

		if !triggersDOMChange {
			continue
		}

		nextLine := lines[i+1]
		readsDOMWithoutWait := (strings.Contains(nextLine, "page.textContent") ||
			strings.Contains(nextLine, "page.innerText") ||
			strings.Contains(nextLine, "page.getAttribute") ||
			strings.Contains(nextLine, "expect(")) &&
			!strings.Contains(nextLine, "waitFor")

		if readsDOMWithoutWait {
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
		Confidence:  0.82,
		Description: "DOM read immediately after action that triggers DOM change, without explicit wait. Add waitForSelector or wait for specific condition before reading DOM.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *PlaywrightRaceDetector) detectEvaluateRace(code string, _ *PlaywrightContext) *types.Pattern {
	if !strings.Contains(code, "page.evaluate") {
		return nil
	}

	hasWaitBefore := strings.Index(code, "waitFor") < strings.Index(code, "page.evaluate")

	if hasWaitBefore {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "page.evaluate") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRace,
		Confidence:  0.80,
		Description: "page.evaluate() used without prior wait. DOM might not be ready. Use waitForSelector or waitForFunction before evaluating.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}

func (d *PlaywrightRaceDetector) detectRapidInteractions(code string, _ *PlaywrightContext) *types.Pattern {
	clickCount := strings.Count(code, "page.click")
	fillCount := strings.Count(code, "page.fill")
	typeCount := strings.Count(code, "page.type")

	totalInteractions := clickCount + fillCount + typeCount

	if totalInteractions < 5 {
		return nil
	}

	waitCount := strings.Count(code, "waitFor")

	if waitCount > totalInteractions/3 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRace,
		Confidence:  0.75,
		Description: "Many rapid interactions (clicks, fills, types) without enough explicit waits. Consider adding waitForSelector or waitForLoadState between key interactions.",
		Evidence:    []string{"Many interactions detected with few explicit waits"},
		LineNumbers: []int{1},
		Severity:    "medium",
	}
}

func (d *PlaywrightRaceDetector) detectContextLeaks(code string, _ *PlaywrightContext) *types.Pattern {
	if !strings.Contains(code, "newContext") {
		return nil
	}

	hasClose := strings.Contains(code, "context.close")

	if hasClose {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "newContext") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRace,
		Confidence:  0.88,
		Description: "Browser context created with newContext() but not closed. Add await context.close() in test cleanup to prevent resource leaks.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}
