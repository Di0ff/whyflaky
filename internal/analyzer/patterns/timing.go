package patterns

import (
	"bufio"
	"regexp"
	"strings"

	"whyflaky/internal/types"
)

type TimingDetector struct {
	minConfidence float64
	enabled       bool
}

func NewTimingDetector(minConfidence float64) *TimingDetector {
	return &TimingDetector{
		minConfidence: minConfidence,
		enabled:       true,
	}
}

func (d *TimingDetector) Name() string {
	return "Timing Issues"
}

func (d *TimingDetector) Enabled() bool {
	return d.enabled
}

func (d *TimingDetector) Detect(code string, _ *types.TestCase) ([]types.Pattern, error) {
	var patterns []types.Pattern

	if pattern := d.detectSetTimeout(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectHardcodedDelays(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectShortTimeouts(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectSleep(code); pattern != nil {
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

func (d *TimingDetector) detectSetTimeout(code string) *types.Pattern {
	setTimeoutPattern := regexp.MustCompile(`setTimeout\s*\([^,]+,\s*(\d+)\s*\)`)

	matches := setTimeoutPattern.FindAllStringSubmatch(code, -1)
	if len(matches) == 0 {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "setTimeout") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	confidence := 0.75
	for _, match := range matches {
		if len(match) > 1 {
			if strings.Contains(match[1], "50") || strings.Contains(match[1], "100") {
				confidence = 0.9
			}
		}
	}

	return &types.Pattern{
		Type:        types.PatternTypeTiming,
		Confidence:  confidence,
		Description: "Test uses setTimeout which can cause timing-dependent flakiness",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *TimingDetector) detectHardcodedDelays(code string) *types.Pattern {
	delayPattern := regexp.MustCompile(`new\s+Promise\s*\([^)]*setTimeout[^)]*,\s*(\d+)`)

	matches := delayPattern.FindAllString(code, -1)
	if len(matches) == 0 {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "new Promise") && strings.Contains(line, "setTimeout") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	return &types.Pattern{
		Type:        types.PatternTypeTiming,
		Confidence:  0.85,
		Description: "Hard-coded delay using Promise + setTimeout pattern",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *TimingDetector) detectShortTimeouts(code string) *types.Pattern {
	waitForPattern := regexp.MustCompile(`waitFor[^{]*\{\s*timeout:\s*(\d+)`)

	matches := waitForPattern.FindAllStringSubmatch(code, -1)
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

		if strings.Contains(line, "waitFor") && strings.Contains(line, "timeout") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)

			if strings.Contains(line, "500") || strings.Contains(line, "300") {
				hasShortTimeout = true
			}
		}
	}

	if !hasShortTimeout {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeTiming,
		Confidence:  0.8,
		Description: "waitFor with short timeout (<1s) may be insufficient",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}

func (d *TimingDetector) detectSleep(code string) *types.Pattern {
	if !strings.Contains(code, "sleep") {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "sleep(") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeTiming,
		Confidence:  0.9,
		Description: "Test uses sleep() which is a strong indicator of timing issues",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}
