package fixer

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

type Validator struct{}

func NewValidator() *Validator {
	return &Validator{}
}

func (v *Validator) ValidateTest(testFile string, framework string) (bool, error) {
	cmd, err := v.buildTestCommand(testFile, framework)
	if err != nil {
		return false, err
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return false, nil
	}

	return v.parseTestOutput(string(output), framework), nil
}

func (v *Validator) buildTestCommand(testFile string, framework string) (*exec.Cmd, error) {
	absPath, err := filepath.Abs(testFile)
	if err != nil {
		return nil, err
	}

	var cmd *exec.Cmd

	switch framework {
	case "jest":
		cmd = exec.Command("npm", "test", "--", absPath)
	case "vitest":
		cmd = exec.Command("npx", "vitest", "run", absPath)
	case "playwright":
		cmd = exec.Command("npx", "playwright", "test", absPath)
	case "mocha":
		cmd = exec.Command("npx", "mocha", absPath)
	case "pytest":
		cmd = exec.Command("pytest", absPath, "-v")
	case "go":
		cmd = exec.Command("go", "test", "-v", "-run", v.extractTestName(testFile), filepath.Dir(absPath))
	default:
		return nil, fmt.Errorf("unsupported framework: %s", framework)
	}

	return cmd, nil
}

func (v *Validator) parseTestOutput(output string, framework string) bool {
	output = strings.ToLower(output)

	switch framework {
	case "jest", "vitest", "mocha":
		return strings.Contains(output, "passing") || strings.Contains(output, "pass")
	case "playwright":
		return strings.Contains(output, "passed") && !strings.Contains(output, "failed")
	case "pytest":
		return strings.Contains(output, "passed") || strings.Contains(output, "ok")
	case "go":
		return strings.Contains(output, "pass") && !strings.Contains(output, "fail")
	default:
		return false
	}
}

func (v *Validator) extractTestName(testFile string) string {
	base := filepath.Base(testFile)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func (v *Validator) ValidateMultipleTests(testFiles []string, framework string) (map[string]bool, error) {
	results := make(map[string]bool)

	for _, testFile := range testFiles {
		passed, err := v.ValidateTest(testFile, framework)
		if err != nil {
			return nil, err
		}
		results[testFile] = passed
	}

	return results, nil
}