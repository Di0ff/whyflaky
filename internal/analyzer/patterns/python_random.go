package patterns

import (
	"bufio"
	"regexp"
	"strings"

	"whyflaky/internal/types"
)

type PythonRandomDetector struct {
	enabled bool
}

func NewPythonRandomDetector() *PythonRandomDetector {
	return &PythonRandomDetector{
		enabled: true,
	}
}

func (d *PythonRandomDetector) Name() string {
	return "Python Randomness Issues"
}

func (d *PythonRandomDetector) Enabled() bool {
	return d.enabled
}

func (d *PythonRandomDetector) Detect(code string, testCase *types.TestCase) ([]types.Pattern, error) {
	if testCase.Framework != "pytest" {
		return nil, nil
	}

	var patterns []types.Pattern

	randomPattern := regexp.MustCompile(`random\.\w+\s*\(`)
	if randomPattern.MatchString(code) && !strings.Contains(code, "random.seed") {
		var evidence []string
		var lineNumbers []int

		scanner := bufio.NewScanner(strings.NewReader(code))
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := scanner.Text()
			if strings.Contains(line, "random.") && !strings.Contains(line, "random.seed") {
				evidence = append(evidence, strings.TrimSpace(line))
				lineNumbers = append(lineNumbers, lineNum)
			}
		}

		patterns = append(patterns, types.Pattern{
			Type:        types.PatternTypeRandom,
			Confidence:  0.92,
			Description: "random module used without seed - generates non-deterministic values",
			Evidence:    evidence,
			LineNumbers: lineNumbers,
			Severity:    "high",
		})
	}

	uuidPattern := regexp.MustCompile(`uuid\.uuid4\s*\(\s*\)`)
	if uuidPattern.MatchString(code) {
		var evidence []string
		var lineNumbers []int

		scanner := bufio.NewScanner(strings.NewReader(code))
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := scanner.Text()
			if strings.Contains(line, "uuid.uuid4()") {
				evidence = append(evidence, strings.TrimSpace(line))
				lineNumbers = append(lineNumbers, lineNum)
			}
		}

		patterns = append(patterns, types.Pattern{
			Type:        types.PatternTypeRandom,
			Confidence:  0.95,
			Description: "uuid.uuid4() generates random UUIDs - non-deterministic",
			Evidence:    evidence,
			LineNumbers: lineNumbers,
			Severity:    "high",
		})
	}

	datetimeNowPattern := regexp.MustCompile(`datetime\.now\s*\(\s*\)`)
	if datetimeNowPattern.MatchString(code) && !strings.Contains(code, "freeze_time") && !strings.Contains(code, "@freeze_time") {
		var evidence []string
		var lineNumbers []int

		scanner := bufio.NewScanner(strings.NewReader(code))
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := scanner.Text()
			if strings.Contains(line, "datetime.now()") {
				evidence = append(evidence, strings.TrimSpace(line))
				lineNumbers = append(lineNumbers, lineNum)
			}
		}

		patterns = append(patterns, types.Pattern{
			Type:        types.PatternTypeRandom,
			Confidence:  0.85,
			Description: "datetime.now() without freezing time - time-dependent behavior",
			Evidence:    evidence,
			LineNumbers: lineNumbers,
			Severity:    "medium",
		})
	}

	return patterns, nil
}
