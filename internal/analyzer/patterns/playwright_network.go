package patterns

import (
	"bufio"
	"regexp"
	"strings"

	"whyflaky/internal/types"
)

type PlaywrightNetworkDetector struct {
	enabled bool
}

func NewPlaywrightNetworkDetector() *PlaywrightNetworkDetector {
	return &PlaywrightNetworkDetector{
		enabled: true,
	}
}

func (d *PlaywrightNetworkDetector) Name() string {
	return "Playwright Network Issues"
}

func (d *PlaywrightNetworkDetector) Enabled() bool {
	return d.enabled
}

func (d *PlaywrightNetworkDetector) Detect(code string, testCase *types.TestCase) ([]types.Pattern, error) {
	if testCase.Framework != "playwright" {
		return nil, nil
	}

	ctx, err := BuildPlaywrightContext(code, testCase)
	if err != nil || ctx == nil {
		return nil, nil
	}

	var patterns []types.Pattern

	if pattern := d.detectUnmockedAPICalls(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectExternalURLs(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectMissingNetworkWait(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectFetchWithoutMock(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectMissingRouteMocking(code, ctx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if ctx.ShouldUseMocking(code) && !ctx.HasRoute {
		patterns = append(patterns, types.Pattern{
			Type:        types.PatternTypeNetwork,
			Confidence:  0.80,
			Description: "Test makes network requests without mocking. Consider using page.route() to intercept and mock API responses for faster, more reliable tests.",
			Evidence:    []string{"Network activity detected without route mocking"},
			LineNumbers: []int{1},
			Severity:    "high",
		})
	}

	return patterns, nil
}

func (d *PlaywrightNetworkDetector) detectUnmockedAPICalls(code string, _ *PlaywrightContext) *types.Pattern {
	apiPattern := regexp.MustCompile(`https?://[^/]*api\.[^'"]*|https?://[^/]*/api/`)

	matches := apiPattern.FindAllString(code, -1)
	if len(matches) == 0 {
		return nil
	}

	hasMocking := strings.Contains(code, "page.route") ||
		strings.Contains(code, "context.route") ||
		strings.Contains(code, "mockApi")

	if hasMocking {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if apiPattern.MatchString(line) {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeNetwork,
		Confidence:  0.92,
		Description: "Test makes real API calls without mocking. Use page.route() to mock API responses for stable and fast tests.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "critical",
	}
}

func (d *PlaywrightNetworkDetector) detectExternalURLs(code string, _ *PlaywrightContext) *types.Pattern {
	urlPattern := regexp.MustCompile(`https?://[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)

	matches := urlPattern.FindAllString(code, -1)
	if len(matches) == 0 {
		return nil
	}

	realExternalURLs := false
	for _, match := range matches {
		if !strings.Contains(match, "localhost") &&
			!strings.Contains(match, "127.0.0.1") &&
			!strings.Contains(match, "example.com") &&
			!strings.Contains(match, "test.com") &&
			!strings.Contains(match, "playwright.dev") {
			realExternalURLs = true
			break
		}
	}

	if !realExternalURLs {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if urlPattern.MatchString(line) {
			if strings.Contains(line, "localhost") ||
				strings.Contains(line, "127.0.0.1") ||
				strings.Contains(line, "example.com") ||
				strings.Contains(line, "test.com") ||
				strings.Contains(line, "playwright.dev") {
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
		Type:        types.PatternTypeNetwork,
		Confidence:  0.95,
		Description: "Test navigates to real external URLs - extreme network flakiness. Use local test environment or page.route() to mock responses.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "critical",
	}
}

func (d *PlaywrightNetworkDetector) detectMissingNetworkWait(code string, _ *PlaywrightContext) *types.Pattern {
	if !strings.Contains(code, "page.goto") {
		return nil
	}

	hasNetworkWait := strings.Contains(code, "networkidle")

	if hasNetworkWait {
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
		Type:        types.PatternTypeNetwork,
		Confidence:  0.78,
		Description: "page.goto() without waitForLoadState('networkidle'). For pages with async requests, add network idle wait to avoid race conditions.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}

func (d *PlaywrightNetworkDetector) detectFetchWithoutMock(code string, _ *PlaywrightContext) *types.Pattern {
	hasFetch := strings.Contains(code, "await fetch(") || strings.Contains(code, "axios.")

	if !hasFetch {
		return nil
	}

	hasMocking := strings.Contains(code, "page.route") ||
		strings.Contains(code, "context.route") ||
		strings.Contains(code, "mockServer") ||
		strings.Contains(code, "nock")

	if hasMocking {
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

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeNetwork,
		Confidence:  0.88,
		Description: "Test uses fetch/axios for real network calls without mocking. Use page.route() or mock server to avoid network flakiness.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *PlaywrightNetworkDetector) detectMissingRouteMocking(code string, _ *PlaywrightContext) *types.Pattern {
	hasFormSubmit := strings.Contains(code, `type="submit"`) ||
		strings.Contains(code, "page.click") && strings.Contains(code, "button")

	if !hasFormSubmit {
		return nil
	}

	hasRouteMocking := strings.Contains(code, "page.route") ||
		strings.Contains(code, "context.route")

	if hasRouteMocking {
		return nil
	}

	hasWaitForResponse := strings.Contains(code, "waitForResponse") ||
		strings.Contains(code, "waitForRequest")

	if !hasWaitForResponse {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeNetwork,
		Confidence:  0.80,
		Description: "Test appears to make API calls (form submit + waitForResponse) without route mocking. Consider using page.route() to mock API responses for faster and more reliable tests.",
		Evidence:    []string{"Form submission with network wait but no route mocking"},
		LineNumbers: []int{1},
		Severity:    "medium",
	}
}
