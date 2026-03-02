package patterns

import (
	"bufio"
	"regexp"
	"strings"

	"whyflaky/internal/types"
)

type PythonTimingDetector struct {
	enabled bool
}

func NewPythonTimingDetector() *PythonTimingDetector {
	return &PythonTimingDetector{
		enabled: true,
	}
}

func (d *PythonTimingDetector) Name() string {
	return "Python Timing Issues"
}

func (d *PythonTimingDetector) Enabled() bool {
	return d.enabled
}

func (d *PythonTimingDetector) Detect(code string, testCase *types.TestCase) ([]types.Pattern, error) {
	if testCase.Framework != "pytest" {
		return nil, nil
	}

	var patterns []types.Pattern

	sleepPattern := regexp.MustCompile(`time\.sleep\s*\(`)
	if sleepPattern.MatchString(code) {
		var evidence []string
		var lineNumbers []int

		scanner := bufio.NewScanner(strings.NewReader(code))
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := scanner.Text()
			if strings.Contains(line, "time.sleep") {
				evidence = append(evidence, strings.TrimSpace(line))
				lineNumbers = append(lineNumbers, lineNum)
			}
		}

		patterns = append(patterns, types.Pattern{
			Type:        types.PatternTypeTiming,
			Confidence:  0.90,
			Description: "Test uses time.sleep() which is a strong indicator of timing issues",
			Evidence:    evidence,
			LineNumbers: lineNumbers,
			Severity:    "high",
		})
	}

	asyncSleepPattern := regexp.MustCompile(`asyncio\.sleep\s*\(`)
	if asyncSleepPattern.MatchString(code) {
		var evidence []string
		var lineNumbers []int

		scanner := bufio.NewScanner(strings.NewReader(code))
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := scanner.Text()
			if strings.Contains(line, "asyncio.sleep") {
				evidence = append(evidence, strings.TrimSpace(line))
				lineNumbers = append(lineNumbers, lineNum)
			}
		}

		patterns = append(patterns, types.Pattern{
			Type:        types.PatternTypeTiming,
			Confidence:  0.85,
			Description: "Test uses asyncio.sleep() which can cause timing-dependent flakiness",
			Evidence:    evidence,
			LineNumbers: lineNumbers,
			Severity:    "high",
		})
	}

	timeTimePattern := regexp.MustCompile(`time\.time\s*\(\s*\)`)
	if timeTimePattern.MatchString(code) && !strings.Contains(code, "freeze_time") && !strings.Contains(code, "@freeze_time") {
		var evidence []string
		var lineNumbers []int

		scanner := bufio.NewScanner(strings.NewReader(code))
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := scanner.Text()
			if strings.Contains(line, "time.time()") {
				evidence = append(evidence, strings.TrimSpace(line))
				lineNumbers = append(lineNumbers, lineNum)
			}
		}

		patterns = append(patterns, types.Pattern{
			Type:        types.PatternTypeRandom,
			Confidence:  0.80,
			Description: "time.time() used without freezing time - results will vary",
			Evidence:    evidence,
			LineNumbers: lineNumbers,
			Severity:    "medium",
		})
	}

	return patterns, nil
}
