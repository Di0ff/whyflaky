package parsers

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"whyflaky/internal/types"
)

type JestParser struct {
	describePattern *regexp.Regexp
	itPattern       *regexp.Regexp
	testPattern     *regexp.Regexp
}

func NewJestParser() *JestParser {
	return &JestParser{
		describePattern: regexp.MustCompile(`describe\s*\(\s*['"` + "`" + `]([^'"` + "`" + `]+)['"` + "`" + `]`),
		itPattern:       regexp.MustCompile(`it\s*\(\s*['"` + "`" + `]([^'"` + "`" + `]+)['"` + "`" + `]`),
		testPattern:     regexp.MustCompile(`test\s*\(\s*['"` + "`" + `]([^'"` + "`" + `]+)['"` + "`" + `]`),
	}
}

func (p *JestParser) ParseTestFile(path string) (*types.TestCase, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	tests, err := p.FindTests(path)
	if err != nil {
		return nil, err
	}

	if len(tests) == 1 {
		return tests[0], nil
	}

	if len(tests) > 0 {
		return tests[0], nil
	}

	return &types.TestCase{
		Name:       filepath.Base(path),
		FilePath:   path,
		Code:       string(content),
		Framework:  "jest",
		LineNumber: 1,
	}, nil
}

func (p *JestParser) FindTests(path string) ([]*types.TestCase, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: failed to close file: %v\n", closeErr)
		}
	}()

	var tests []*types.TestCase
	var currentDescribe string
	lineNum := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if matches := p.describePattern.FindStringSubmatch(line); len(matches) > 1 {
			currentDescribe = matches[1]
		}

		var testName string
		if matches := p.itPattern.FindStringSubmatch(line); len(matches) > 1 {
			testName = matches[1]
		} else if matches := p.testPattern.FindStringSubmatch(line); len(matches) > 1 {
			testName = matches[1]
		}

		if testName != "" {
			fullName := testName
			if currentDescribe != "" {
				fullName = currentDescribe + " > " + testName
			}

			testCode, err := p.ExtractTestBlock(path, lineNum)
			if err != nil {
				testCode = line
			}

			testCase := &types.TestCase{
				Name:       fullName,
				FilePath:   path,
				Code:       testCode,
				Framework:  "jest",
				LineNumber: lineNum,
			}

			tests = append(tests, testCase)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to scan file: %w", err)
	}

	return tests, nil
}

func (p *JestParser) ExtractTestBlock(path string, startLine int) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()

	var lines []string
	lineNum := 0
	inBlock := false
	braceCount := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if lineNum >= startLine && !inBlock {
			inBlock = true
		}

		if inBlock {
			lines = append(lines, line)

			braceCount += strings.Count(line, "{")
			braceCount -= strings.Count(line, "}")

			if braceCount == 0 && lineNum > startLine {
				break
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return strings.Join(lines, "\n"), nil
}

func (p *JestParser) DetectFlakinessPatterns(code string) []string {
	var patterns []string

	if strings.Contains(code, "setTimeout") {
		patterns = append(patterns, "Uses setTimeout - potential timing issue")
	}

	if matched, err := regexp.MatchString(`(wait|delay|sleep)\s*\(\s*\d+`, code); err == nil && matched {
		patterns = append(patterns, "Hard-coded delay found")
	}

	if strings.Contains(code, "fetch(") || strings.Contains(code, "axios.") {
		if !strings.Contains(code, "mock") && !strings.Contains(code, "jest.fn") {
			patterns = append(patterns, "Network call without apparent mocking")
		}
	}

	if strings.Contains(code, "Math.random()") {
		patterns = append(patterns, "Uses Math.random() - non-deterministic")
	}

	if strings.Contains(code, "Date.now()") {
		if !strings.Contains(code, "jest.useFakeTimers") {
			patterns = append(patterns, "Uses Date.now() without fake timers")
		}
	}

	if matched, err := regexp.MatchString(`async\s+\(.*\)\s*=>\s*\{[^}]*}`, code); err == nil && matched {
		if !strings.Contains(code, "await") {
			patterns = append(patterns, "Async function without await")
		}
	}

	return patterns
}
