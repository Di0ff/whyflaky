package patterns

import (
	"whyflaky/internal/parser/go_parser"
	"whyflaky/internal/types"
)

type GoTimingDetectorAST struct {
	enabled       bool
	minConfidence float64
}

func NewGoTimingDetectorAST(minConfidence float64) *GoTimingDetectorAST {
	return &GoTimingDetectorAST{
		enabled:       true,
		minConfidence: minConfidence,
	}
}

func (d *GoTimingDetectorAST) Name() string {
	return "Go Timing Issues (AST)"
}

func (d *GoTimingDetectorAST) Enabled() bool {
	return d.enabled
}

func (d *GoTimingDetectorAST) Detect(code string, testCase *types.TestCase) ([]types.Pattern, error) {
	if testCase.Framework != "go" && testCase.Framework != "testing" {
		return nil, nil
	}

	parser := go_parser.NewGoParser()
	ast, err := parser.Parse([]byte(code))
	if err != nil {
		return d.fallbackDetect(code)
	}

	var patterns []types.Pattern

	sleepCalls, _ := ast.FindFunctionCalls("Sleep")
	afterCalls, _ := ast.FindFunctionCalls("After")
	tickerCalls, _ := ast.FindFunctionCalls("NewTicker")
	nowCalls, _ := ast.FindFunctionCalls("Now")

	if pattern := d.detectTimeSleep(sleepCalls); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectTimeAfter(afterCalls); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectTickerIssues(tickerCalls, ast); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectTimeNow(nowCalls); pattern != nil {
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

func (d *GoTimingDetectorAST) fallbackDetect(code string) ([]types.Pattern, error) {
	var patterns []types.Pattern

	if contains(code, "time.Sleep") {
		patterns = append(patterns, types.Pattern{
			Type:        types.PatternTypeTiming,
			Confidence:  0.90,
			Description: "Test uses time.Sleep() which is a strong indicator of timing issues",
			Evidence:    []string{"time.Sleep found"},
			LineNumbers: []int{1},
			Severity:    "high",
		})
	}

	if contains(code, "time.After") {
		patterns = append(patterns, types.Pattern{
			Type:        types.PatternTypeTiming,
			Confidence:  0.85,
			Description: "Test uses time.After() which can cause timing-dependent flakiness",
			Evidence:    []string{"time.After found"},
			LineNumbers: []int{1},
			Severity:    "high",
		})
	}

	return patterns, nil
}

func (d *GoTimingDetectorAST) detectTimeSleep(calls []go_parser.FunctionCall) *types.Pattern {
	if len(calls) == 0 {
		return nil
	}

	evidence := make([]string, 0, len(calls))
	lineNumbers := make([]int, 0, len(calls))

	for _, call := range calls {
		if contains(call.Arguments, "time.") || contains(call.FunctionName, "Sleep") {
			evidence = append(evidence, call.Arguments)
			lineNumbers = append(lineNumbers, call.LineNumber)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeTiming,
		Confidence:  0.95,
		Description: "Test uses time.Sleep() which is a strong indicator of timing issues. Use channels, WaitGroups, or condition variables instead.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *GoTimingDetectorAST) detectTimeAfter(calls []go_parser.FunctionCall) *types.Pattern {
	if len(calls) == 0 {
		return nil
	}

	evidence := make([]string, 0, len(calls))
	lineNumbers := make([]int, 0, len(calls))

	for _, call := range calls {
		if contains(call.FunctionName, "After") {
			evidence = append(evidence, call.Arguments)
			lineNumbers = append(lineNumbers, call.LineNumber)
		}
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

func (d *GoTimingDetectorAST) detectTickerIssues(
	calls []go_parser.FunctionCall,
	ast *go_parser.GoAST,
) *types.Pattern {
	if len(calls) == 0 {
		return nil
	}

	hasStop := false
	hasDefer := false

	code := ast.GetCode()
	if contains(code, ".Stop()") {
		hasStop = true
	}
	if contains(code, "defer") && contains(code, "Stop()") {
		hasDefer = true
	}

	if !hasStop && !hasDefer {
		evidence := make([]string, 0, len(calls))
		lineNumbers := make([]int, 0, len(calls))

		for _, call := range calls {
			evidence = append(evidence, call.Arguments)
			lineNumbers = append(lineNumbers, call.LineNumber)
		}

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

func (d *GoTimingDetectorAST) detectTimeNow(calls []go_parser.FunctionCall) *types.Pattern {
	if len(calls) == 0 {
		return nil
	}

	code := ""
	if len(calls) > 0 {
		code = calls[0].Arguments
	}

	isMocked := contains(code, "timeMock") ||
		contains(code, "clock.Now") ||
		contains(code, "MockNow") ||
		contains(code, "FakeTime")

	if isMocked {
		return nil
	}

	evidence := make([]string, 0, len(calls))
	lineNumbers := make([]int, 0, len(calls))

	for _, call := range calls {
		if contains(call.FunctionName, "Now") {
			evidence = append(evidence, call.Arguments)
			lineNumbers = append(lineNumbers, call.LineNumber)
		}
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

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || findSubstr(s, substr) >= 0)
}

func findSubstr(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
