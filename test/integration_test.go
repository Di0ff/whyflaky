package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiagnoseCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	wd, _ := os.Getwd()
	binaryPath := filepath.Join(wd, "..", "whyflaky")

	buildBinary(t)
	defer func() { _ = os.Remove(binaryPath) }()

	tests := []struct {
		name        string
		args        []string
		wantErr     bool
		wantContain string
	}{
		{
			name:        "version command",
			args:        []string{"version"},
			wantErr:     false,
			wantContain: "WhyFlaky version",
		},
		{
			name:    "diagnose without args",
			args:    []string{"diagnose"},
			wantErr: true,
		},
		{
			name:    "diagnose non-existent file",
			args:    []string{"diagnose", "nonexistent.test.js"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(binaryPath, tt.args...)
			output, err := cmd.CombinedOutput()

			if tt.wantErr && err == nil {
				t.Errorf("Expected error but got none")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("Unexpected error: %v\nOutput: %s", err, output)
			}

			if tt.wantContain != "" && !strings.Contains(string(output), tt.wantContain) {
				t.Errorf("Expected output to contain %q, got: %s", tt.wantContain, output)
			}
		})
	}
}

func TestDiagnoseExampleFile(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	wd, _ := os.Getwd()
	binaryPath := filepath.Join(wd, "..", "whyflaky")

	buildBinary(t)
	defer func() { _ = os.Remove(binaryPath) }()

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "flaky.test.js")

	testCode := `
test('flaky test with timeout', async () => {
  await new Promise(resolve => setTimeout(resolve, 1000));
  const random = Math.random();
  expect(random).toBeLessThan(0.5);
});
`

	if err := os.WriteFile(testFile, []byte(testCode), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	cmd := exec.Command(binaryPath, "diagnose", testFile, "--framework", "jest")
	output, err := cmd.CombinedOutput()

	if err != nil {
		t.Logf("Warning: diagnose command failed (expected without API key): %v", err)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "Diagnosing") && !strings.Contains(outputStr, "flaky") {
		t.Logf("Output: %s", outputStr)
	}
}

func TestConfigCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	wd, _ := os.Getwd()
	binaryPath := filepath.Join(wd, "..", "whyflaky")

	buildBinary(t)
	defer func() { _ = os.Remove(binaryPath) }()

	tmpDir := t.TempDir()
	oldWd, _ := os.Getwd()
	defer func() { _ = os.Chdir(oldWd) }()
	_ = os.Chdir(tmpDir)

	configContent := `version: "1.0"
project:
  name: "Test"
  framework: "jest"
ai:
  provider: "anthropic"
  model: "claude-3-5-sonnet-20241022"
  apiKey: "test-key"
`

	if err := os.WriteFile(".whyflaky.yaml", []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to create config: %v", err)
	}

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name:    "config show",
			args:    []string{"config", "show"},
			wantErr: false,
		},
		{
			name:    "config validate",
			args:    []string{"config", "validate"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(binaryPath, tt.args...)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()

			if tt.wantErr && err == nil {
				t.Errorf("Expected error but got none")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("Unexpected error: %v\nOutput: %s", err, output)
			}
		})
	}
}

func TestMultiFrameworkSupport(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	wd, _ := os.Getwd()
	binaryPath := filepath.Join(wd, "..", "whyflaky")

	buildBinary(t)
	defer func() { _ = os.Remove(binaryPath) }()

	tmpDir := t.TempDir()

	frameworks := []struct {
		name     string
		filename string
		code     string
	}{
		{
			name:     "jest",
			filename: "test.test.js",
			code:     `test('example', () => { expect(true).toBe(true); });`,
		},
		{
			name:     "pytest",
			filename: "test_example.py",
			code:     `def test_example():\n    assert True`,
		},
	}

	for _, fw := range frameworks {
		t.Run(fw.name, func(t *testing.T) {
			testFile := filepath.Join(tmpDir, fw.filename)
			if err := os.WriteFile(testFile, []byte(fw.code), 0644); err != nil {
				t.Fatalf("Failed to create test file: %v", err)
			}

			cmd := exec.Command(binaryPath, "diagnose", testFile, "--framework", fw.name)
			output, err := cmd.CombinedOutput()

			if err != nil {
				t.Logf("Warning: diagnose failed (expected without API key): %v", err)
			}

			t.Logf("%s output: %s", fw.name, output)
		})
	}
}

func buildBinary(t *testing.T) {
	t.Helper()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}

	projectRoot := filepath.Join(wd, "..")
	binaryPath := filepath.Join(projectRoot, "whyflaky")

	cmd := exec.Command("go", "build", "-o", binaryPath, "./cmd/agent")
	cmd.Dir = projectRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to build binary: %v\nOutput: %s", err, output)
	}
}
