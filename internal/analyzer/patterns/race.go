package patterns

import (
	"bufio"
	"regexp"
	"strings"

	"whyflaky/internal/types"
)

type RaceDetector struct {
	minConfidence float64
	enabled       bool
}

func NewRaceDetector(minConfidence float64) *RaceDetector {
	return &RaceDetector{
		minConfidence: minConfidence,
		enabled:       true,
	}
}

func (d *RaceDetector) Name() string {
	return "Race Conditions"
}

func (d *RaceDetector) Enabled() bool {
	return d.enabled
}

func (d *RaceDetector) Detect(code string, _ *types.TestCase) ([]types.Pattern, error) {
	var patterns []types.Pattern

	if pattern := d.detectAsyncWithoutAwait(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectMissingAwait(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectPromiseAllNoErrorHandling(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectSharedState(code); pattern != nil {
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

func (d *RaceDetector) detectAsyncWithoutAwait(code string) *types.Pattern {
	asyncPattern := regexp.MustCompile(`async\s+(?:function\s+\w+\s*)?\([^)]*\)\s*(?:=>)?\s*\{`)

	if !asyncPattern.MatchString(code) {
		return nil
	}

	if strings.Contains(code, "await") {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "async") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	return &types.Pattern{
		Type:        types.PatternTypeRace,
		Confidence:  0.7,
		Description: "Async function declared but no await found - possible race condition",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}

func (d *RaceDetector) detectMissingAwait(code string) *types.Pattern {
	asyncOps := []string{"fetch(", ".json()", ".then(", "Promise."}

	var evidence []string
	var lineNumbers []int
	foundMissing := false

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		hasAsyncOp := false
		for _, op := range asyncOps {
			if strings.Contains(line, op) {
				hasAsyncOp = true
				break
			}
		}

		if hasAsyncOp && !strings.Contains(line, "await") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
			foundMissing = true
		}
	}

	if !foundMissing {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRace,
		Confidence:  0.75,
		Description: "Async operations (fetch, json, Promise) without await",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *RaceDetector) detectPromiseAllNoErrorHandling(code string) *types.Pattern {
	if !strings.Contains(code, "Promise.all") {
		return nil
	}

	hasErrorHandling := strings.Contains(code, ".catch") ||
		(strings.Contains(code, "try") && strings.Contains(code, "catch"))

	if hasErrorHandling {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "Promise.all") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	return &types.Pattern{
		Type:        types.PatternTypeRace,
		Confidence:  0.65,
		Description: "Promise.all without error handling - one failure fails all",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}

func (d *RaceDetector) detectSharedState(code string) *types.Pattern {
	sharedStateIndicators := []string{
		"let ", "var ", "const ",
	}

	var evidence []string
	var lineNumbers []int
	foundShared := false

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	inTestBlock := false

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "it(") || strings.Contains(line, "test(") {
			inTestBlock = true
		}

		if !inTestBlock {
			for _, indicator := range sharedStateIndicators {
				if strings.Contains(line, indicator) {
					evidence = append(evidence, strings.TrimSpace(line))
					lineNumbers = append(lineNumbers, lineNum)
					foundShared = true
					break
				}
			}
		}
	}

	if !foundShared {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRace,
		Confidence:  0.5,
		Description: "Module-level variables detected - potential shared state between tests",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "low",
	}
}
