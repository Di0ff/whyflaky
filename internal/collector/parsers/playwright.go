package parsers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"whyflaky/internal/parser/playwright_parser"
	"whyflaky/internal/types"
)

type PlaywrightParser struct {
	parser *playwright_parser.PlaywrightParser
}

func NewPlaywrightParser() *PlaywrightParser {
	return &PlaywrightParser{
		parser: playwright_parser.NewPlaywrightParser(),
	}
}

func (p *PlaywrightParser) ParseTestFile(path string) (*types.TestCase, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	tests, err := p.FindTests(path)
	if err != nil {
		return nil, err
	}

	if len(tests) > 0 {
		return tests[0], nil
	}

	return &types.TestCase{
		Name:       filepath.Base(path),
		FilePath:   path,
		Code:       string(content),
		Framework:  "playwright",
		LineNumber: 1,
	}, nil
}

func (p *PlaywrightParser) FindTests(path string) ([]*types.TestCase, error) {
	ast, err := p.parser.ParseFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Playwright file: %w", err)
	}

	testFunctions, err := ast.FindTestFunctions()
	if err != nil {
		return nil, fmt.Errorf("failed to find test functions: %w", err)
	}

	if len(testFunctions) == 0 {
		return nil, fmt.Errorf("no test functions found in file")
	}

	var testCases []*types.TestCase
	for _, testFunc := range testFunctions {
		testCase := &types.TestCase{
			Name:       testFunc.Name,
			FilePath:   path,
			Code:       testFunc.GetBody(),
			Framework:  "playwright",
			LineNumber: int(testFunc.GetLineNumber()),
		}
		testCases = append(testCases, testCase)
	}

	return testCases, nil
}

func (p *PlaywrightParser) ExtractTestBlock(path string, testName string) (string, error) {
	ast, err := p.parser.ParseFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to parse Playwright file: %w", err)
	}

	testFunctions, err := ast.FindTestFunctions()
	if err != nil {
		return "", fmt.Errorf("failed to find test functions: %w", err)
	}

	for _, testFunc := range testFunctions {
		if testFunc.Name == testName {
			return testFunc.GetBody(), nil
		}
	}

	return "", fmt.Errorf("test function %s not found", testName)
}

func (p *PlaywrightParser) DetectFlakinessPatterns(code string) []string {
	var patterns []string

	if strings.Contains(code, "waitForTimeout") {
		patterns = append(patterns, "Uses waitForTimeout - potential timing issue")
	}

	if (strings.Contains(code, "page.click") || strings.Contains(code, "page.fill")) &&
		!strings.Contains(code, "waitForSelector") &&
		!strings.Contains(code, "waitForLoadState") {
		patterns = append(patterns, "Click/fill without explicit wait - race condition")
	}

	if strings.Contains(code, "nth-child") || strings.Contains(code, ":first-child") {
		patterns = append(patterns, "Uses positional CSS selectors - fragile")
	}

	if strings.Contains(code, "page.goto") && !strings.Contains(code, "waitForLoadState") {
		patterns = append(patterns, "page.goto without waitForLoadState")
	}

	clickCount := strings.Count(code, "page.click")
	if clickCount > 3 {
		patterns = append(patterns, "Multiple rapid clicks - potential race conditions")
	}

	if strings.Contains(code, "await fetch") || strings.Contains(code, "axios") {
		if !strings.Contains(code, "page.route") && !strings.Contains(code, "mockApi") {
			patterns = append(patterns, "Network call without apparent mocking")
		}
	}

	if strings.Contains(code, "page.screenshot") {
		patterns = append(patterns, "Uses screenshot - timing-dependent")
	}

	if strings.Contains(code, "page.evaluate") && !strings.Contains(code, "waitFor") {
		patterns = append(patterns, "page.evaluate without wait - DOM may not be ready")
	}

	return patterns
}
