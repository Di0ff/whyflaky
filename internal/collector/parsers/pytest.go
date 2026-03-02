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

type PytestParser struct{}

func NewPytestParser() *PytestParser {
	return &PytestParser{}
}

func (p *PytestParser) ParseTestFile(path string) (*types.TestCase, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	tests, err := p.FindTests(absPath)
	if err != nil {
		return nil, err
	}

	if len(tests) == 0 {
		return nil, fmt.Errorf("no test functions found in file")
	}

	return tests[0], nil
}

func (p *PytestParser) FindTests(path string) ([]*types.TestCase, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	file, err := os.Open(absPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: failed to close file: %v\n", closeErr)
		}
	}()

	var tests []*types.TestCase
	scanner := bufio.NewScanner(file)
	lineNumber := 0

	testFuncPattern := regexp.MustCompile(`^\s*def\s+(test_\w+)\s*\(`)
	classPattern := regexp.MustCompile(`^\s*class\s+(Test\w+)`)

	var currentClass string

	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()

		if match := classPattern.FindStringSubmatch(line); match != nil {
			currentClass = match[1]
			continue
		}

		if match := testFuncPattern.FindStringSubmatch(line); match != nil {
			testName := match[1]

			fullName := testName
			if currentClass != "" {
				fullName = fmt.Sprintf("%s::%s", currentClass, testName)
			}

			testCode, err := p.ExtractTestBlock(absPath, lineNumber)
			if err != nil {
				testCode = line
			}

			test := &types.TestCase{
				Name:       fullName,
				FilePath:   absPath,
				Code:       testCode,
				Framework:  "pytest",
				LineNumber: lineNumber,
			}

			tests = append(tests, test)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return tests, nil
}

func (p *PytestParser) ExtractTestBlock(path string, startLine int) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()

	scanner := bufio.NewScanner(file)
	lineNumber := 0
	var lines []string
	inBlock := false
	baseIndent := -1

	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()

		if lineNumber == startLine {
			inBlock = true
			baseIndent = p.getIndentation(line)
			lines = append(lines, line)
			continue
		}

		if inBlock {
			if strings.TrimSpace(line) == "" {
				lines = append(lines, line)
				continue
			}

			currentIndent := p.getIndentation(line)

			if currentIndent <= baseIndent && strings.TrimSpace(line) != "" {
				break
			}

			lines = append(lines, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return strings.Join(lines, "\n"), nil
}

func (p *PytestParser) getIndentation(line string) int {
	indent := 0
	for _, ch := range line {
		if ch == ' ' {
			indent++
		} else if ch == '\t' {
			indent += 4
		} else {
			break
		}
	}
	return indent
}

func (p *PytestParser) DetectFlakinessPatterns(code string) []string {
	var patterns []string

	if strings.Contains(code, "time.sleep") {
		patterns = append(patterns, "time.sleep() detected - potential timing issue")
	}

	if strings.Contains(code, "asyncio.sleep") {
		patterns = append(patterns, "asyncio.sleep() detected - potential timing issue")
	}

	if (strings.Contains(code, "requests.get") ||
		strings.Contains(code, "requests.post") ||
		strings.Contains(code, "httpx.") ||
		strings.Contains(code, "urllib.request")) &&
		!strings.Contains(code, "mock") &&
		!strings.Contains(code, "@patch") {
		patterns = append(patterns, "Unmocked network call detected")
	}

	if strings.Contains(code, "random.") && !strings.Contains(code, "random.seed") {
		patterns = append(patterns, "random module without seed - non-deterministic")
	}

	if strings.Contains(code, "uuid.uuid4()") {
		patterns = append(patterns, "uuid.uuid4() detected - non-deterministic")
	}

	if (strings.Contains(code, "datetime.now()") ||
		strings.Contains(code, "time.time()")) &&
		!strings.Contains(code, "freeze_time") &&
		!strings.Contains(code, "@freeze_time") {
		patterns = append(patterns, "datetime.now()/time.time() without freezing time")
	}

	if strings.Contains(code, "pytest.mark.flaky") {
		patterns = append(patterns, "Test marked as flaky with @pytest.mark.flaky")
	}

	if (strings.Contains(code, "db.session") ||
		strings.Contains(code, "Session()") ||
		strings.Contains(code, "cursor.execute")) &&
		!strings.Contains(code, "rollback") {
		patterns = append(patterns, "Database operations without explicit rollback")
	}

	if strings.Contains(code, "global ") {
		patterns = append(patterns, "Global variables - potential shared state")
	}

	if (strings.Contains(code, "open(") ||
		strings.Contains(code, "os.path.exists") ||
		strings.Contains(code, "Path(")) &&
		!strings.Contains(code, "tmp_path") &&
		!strings.Contains(code, "tmpdir") {
		patterns = append(patterns, "File system operations without temp directory fixtures")
	}

	return patterns
}
