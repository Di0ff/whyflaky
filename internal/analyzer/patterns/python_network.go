package patterns

import (
	"bufio"
	"regexp"
	"strings"

	"whyflaky/internal/types"
)

type PythonNetworkDetector struct {
	enabled bool
}

func NewPythonNetworkDetector() *PythonNetworkDetector {
	return &PythonNetworkDetector{
		enabled: true,
	}
}

func (d *PythonNetworkDetector) Name() string {
	return "Python Network Issues"
}

func (d *PythonNetworkDetector) Enabled() bool {
	return d.enabled
}

func (d *PythonNetworkDetector) Detect(code string, testCase *types.TestCase) ([]types.Pattern, error) {
	if testCase.Framework != "pytest" {
		return nil, nil
	}

	var patterns []types.Pattern

	requestsPattern := regexp.MustCompile(`requests\.(get|post|put|delete|patch)\s*\(`)
	if requestsPattern.MatchString(code) &&
	   !strings.Contains(code, "mock") &&
	   !strings.Contains(code, "@patch") &&
	   !strings.Contains(code, "responses") {
		var evidence []string
		var lineNumbers []int

		scanner := bufio.NewScanner(strings.NewReader(code))
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := scanner.Text()
			if strings.Contains(line, "requests.") {
				evidence = append(evidence, strings.TrimSpace(line))
				lineNumbers = append(lineNumbers, lineNum)
			}
		}

		patterns = append(patterns, types.Pattern{
			Type:        types.PatternTypeNetwork,
			Confidence:  0.90,
			Description: "requests library used without mocking - external HTTP dependency",
			Evidence:    evidence,
			LineNumbers: lineNumbers,
			Severity:    "high",
		})
	}

	httpxPattern := regexp.MustCompile(`httpx\.\w+\s*\(`)
	if httpxPattern.MatchString(code) && !strings.Contains(code, "mock") && !strings.Contains(code, "@patch") {
		var evidence []string
		var lineNumbers []int

		scanner := bufio.NewScanner(strings.NewReader(code))
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := scanner.Text()
			if strings.Contains(line, "httpx.") {
				evidence = append(evidence, strings.TrimSpace(line))
				lineNumbers = append(lineNumbers, lineNum)
			}
		}

		patterns = append(patterns, types.Pattern{
			Type:        types.PatternTypeNetwork,
			Confidence:  0.88,
			Description: "httpx library used without mocking - external HTTP dependency",
			Evidence:    evidence,
			LineNumbers: lineNumbers,
			Severity:    "high",
		})
	}

	urllibPattern := regexp.MustCompile(`urllib\.request\.\w+\s*\(`)
	if urllibPattern.MatchString(code) && !strings.Contains(code, "mock") {
		var evidence []string
		var lineNumbers []int

		scanner := bufio.NewScanner(strings.NewReader(code))
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := scanner.Text()
			if strings.Contains(line, "urllib.request") {
				evidence = append(evidence, strings.TrimSpace(line))
				lineNumbers = append(lineNumbers, lineNum)
			}
		}

		patterns = append(patterns, types.Pattern{
			Type:        types.PatternTypeNetwork,
			Confidence:  0.85,
			Description: "urllib.request used without mocking - external HTTP dependency",
			Evidence:    evidence,
			LineNumbers: lineNumbers,
			Severity:    "high",
		})
	}

	return patterns, nil
}
