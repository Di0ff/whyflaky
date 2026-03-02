package parsers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"whyflaky/internal/parser/go_parser"
	"whyflaky/internal/types"
)

type GoParser struct {
	parser *go_parser.GoParser
}

func NewGoParser() *GoParser {
	return &GoParser{
		parser: go_parser.NewGoParser(),
	}
}

func (p *GoParser) ParseTestFile(path string) (*types.TestCase, error) {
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
		Framework:  "go",
		LineNumber: 1,
	}, nil
}

func (p *GoParser) FindTests(path string) ([]*types.TestCase, error) {
	ast, err := p.parser.ParseFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Go file: %w", err)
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
			Code:       testFunc.Body,
			Framework:  "go",
			LineNumber: int(testFunc.GetLineNumber()),
		}
		testCases = append(testCases, testCase)
	}

	return testCases, nil
}

func (p *GoParser) ExtractTestBlock(path string, testName string) (string, error) {
	ast, err := p.parser.ParseFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to parse Go file: %w", err)
	}

	testFunctions, err := ast.FindTestFunctions()
	if err != nil {
		return "", fmt.Errorf("failed to find test functions: %w", err)
	}

	for _, testFunc := range testFunctions {
		if testFunc.Name == testName {
			return testFunc.Body, nil
		}
	}

	return "", fmt.Errorf("test function %s not found", testName)
}

func (p *GoParser) DetectFlakinessPatterns(code string) []string {
	var patterns []string

	if strings.Contains(code, "time.Sleep") {
		patterns = append(patterns, "Uses time.Sleep - potential timing issue")
	}

	if strings.Contains(code, "time.Second") || strings.Contains(code, "time.Millisecond") {
		patterns = append(patterns, "Hard-coded timeout found")
	}

	if strings.Contains(code, "http.Get") || strings.Contains(code, "http.Post") ||
		strings.Contains(code, "http.Client") {
		patterns = append(patterns, "Network call without apparent mocking")
	}

	if strings.Contains(code, "rand.") && !strings.Contains(code, "rand.Seed") {
		patterns = append(patterns, "Uses math/rand - potentially non-deterministic")
	}

	if strings.Contains(code, "time.Now()") {
		patterns = append(patterns, "Uses time.Now() - time-dependent test")
	}

	if strings.Contains(code, "go func") || strings.Contains(code, "go ") {
		if !strings.Contains(code, "WaitGroup") && !strings.Contains(code, "sync.") {
			patterns = append(patterns, "Goroutine without apparent synchronization")
		}
	}

	if strings.Contains(code, "global") || strings.Contains(code, "var ") {
		patterns = append(patterns, "Potential shared state between tests")
	}

	if strings.Contains(code, "err :=") && !strings.Contains(code, "if err != nil") {
		patterns = append(patterns, "Missing error handling")
	}

	return patterns
}
