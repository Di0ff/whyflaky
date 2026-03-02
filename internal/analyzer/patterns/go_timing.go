package patterns

import (
	"bufio"
	"regexp"
	"strings"

	"whyflaky/internal/analyzer/context"
	"whyflaky/internal/types"
)

type GoTimingDetector struct {
	enabled bool
}

func NewGoTimingDetector() *GoTimingDetector {
	return &GoTimingDetector{
		enabled: true,
	}
}

func (d *GoTimingDetector) Name() string {
	return "Go Timing Issues"
}

func (d *GoTimingDetector) Enabled() bool {
	return d.enabled
}

func (d *GoTimingDetector) Detect(code string, testCase *types.TestCase) ([]types.Pattern, error) {
	if testCase.Framework != "go" && testCase.Framework != "testing" {
		return nil, nil
	}

	ctx, err := context.NewGoContextAnalyzer(testCase)
	if err != nil {
		ctx = nil
	}

	var goCtx *context.Context
	if ctx != nil {
		goCtx, _ = ctx.AnalyzeContext()
	}

	var patterns []types.Pattern

	if pattern := d.detectTimeSleep(code, goCtx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectTimeAfter(code, goCtx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectHardcodedTimeouts(code, goCtx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectTimeNow(code, goCtx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectTickerIssues(code, goCtx); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	return patterns, nil
}

func (d *GoTimingDetector) detectTimeSleep(code string, ctx *context.Context) *types.Pattern {
	timeSleepPattern := regexp.MustCompile(`time\.Sleep\s*\(`)
	if !timeSleepPattern.MatchString(code) {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "time.Sleep") {
			if ctx != nil && ctx.ShouldSkipTimingCheck(line) {
				continue
			}

			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	confidence := 0.95
	if ctx != nil && ctx.HasSynchronization {
		confidence = 0.85
	}

	return &types.Pattern{
		Type:        types.PatternTypeTiming,
		Confidence:  confidence,
		Description: "Test uses time.Sleep() which is a strong indicator of timing issues. Use channels, WaitGroups, or condition variables instead.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *GoTimingDetector) detectTimeAfter(code string, _ *context.Context) *types.Pattern {
	timeAfterPattern := regexp.MustCompile(`time\.After\s*\(`)
	if !timeAfterPattern.MatchString(code) {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if strings.Contains(line, "time.After") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeTiming,
		Confidence:  0.85,
		Description: "Test uses time.After() which can cause timing-dependent flakiness. Consider using context.WithTimeout or testing timeouts.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *GoTimingDetector) detectHardcodedTimeouts(code string, _ *context.Context) *types.Pattern {
	timeoutPattern := regexp.MustCompile(`\d+\s*\*\s*time\.(Second|Millisecond|Microsecond)`)

	matches := timeoutPattern.FindAllString(code, -1)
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

			if strings.Contains(line, "Millisecond") &&
			   (strings.Contains(line, "10 *") ||
			    strings.Contains(line, "50 *") ||
			    strings.Contains(line, "1 *")) {
				hasShortTimeout = true
			}
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	confidence := 0.75
	severity := "medium"
	description := "Hard-coded timeout durations can cause flakiness on slow CI systems"

	if hasShortTimeout {
		confidence = 0.90
		severity = "high"
		description = "Very short hard-coded timeouts (<100ms) are highly likely to cause flakiness"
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

func (d *GoTimingDetector) detectTimeNow(code string, _ *context.Context) *types.Pattern {
	timeNowPattern := regexp.MustCompile(`time\.Now\s*\(\s*\)`)
	if !timeNowPattern.MatchString(code) {
		return nil
	}

	isMocked := strings.Contains(code, "timeMock") ||
		strings.Contains(code, "clock.Now") ||
		strings.Contains(code, "MockNow") ||
		strings.Contains(code, "FakeTime")

	if isMocked {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if strings.Contains(line, "time.Now()") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRandom,
		Confidence:  0.80,
		Description: "Test uses time.Now() without apparent mocking - time-dependent tests can be flaky. Consider using a clock interface.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}

func (d *GoTimingDetector) detectTickerIssues(code string, _ *context.Context) *types.Pattern {
	tickerPattern := regexp.MustCompile(`time\.NewTicker\s*\(`)
	if !tickerPattern.MatchString(code) {
		return nil
	}

	hasStop := strings.Contains(code, ".Stop()")
	hasDefer := strings.Contains(code, "defer") && strings.Contains(code, "Stop()")

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if strings.Contains(line, "time.NewTicker") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	if !hasStop && !hasDefer {
		return &types.Pattern{
			Type:        types.PatternTypeTiming,
			Confidence:  0.85,
			Description: "time.Ticker created without calling Stop() - can leak goroutines and cause timing issues in tests",
			Evidence:    evidence,
			LineNumbers: lineNumbers,
			Severity:    "high",
		}
	}

	return nil
}
