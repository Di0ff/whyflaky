package fixer

import (
	"os"
	"path/filepath"
	"testing"

	"whyflaky/internal/config"
)

func TestNewFixer(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.AI.APIKey = ""

	fixer, err := NewFixer(cfg)
	if err != nil {
		t.Fatalf("Failed to create fixer: %v", err)
	}

	if fixer == nil {
		t.Fatal("Expected non-nil fixer")
	}

	if fixer.analyzer == nil {
		t.Error("Expected non-nil analyzer")
	}

	if fixer.transformer == nil {
		t.Error("Expected non-nil transformer")
	}

	if fixer.validator == nil {
		t.Error("Expected non-nil validator")
	}

	if fixer.rollback == nil {
		t.Error("Expected non-nil rollback")
	}

	if len(fixer.patterns) == 0 {
		t.Error("Expected at least one pattern")
	}
}

func TestFixDryRun(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.AI.APIKey = ""

	fixer, err := NewFixer(cfg)
	if err != nil {
		t.Fatalf("Failed to create fixer: %v", err)
	}

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.test.js")

	code := `test('example', () => {
  const random = Math.random();
  expect(random).toBeLessThan(0.5);
});`

	if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	opts := FixOptions{
		FilePath:  testFile,
		DryRun:    true,
		Mode:      ModeConservative,
		Framework: "jest",
	}

	result, err := fixer.Fix(opts)
	if err != nil {
		t.Fatalf("Fix failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected non-nil result")
	}

	if len(result.Fixes) == 0 {
		t.Error("Expected at least one fix")
	}

	if len(result.Applied) != 0 {
		t.Error("Expected no applied fixes in dry-run mode")
	}

	content, _ := os.ReadFile(testFile)
	if string(content) != code {
		t.Error("File should not be modified in dry-run mode")
	}
}

func TestFixApply(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.AI.APIKey = ""

	fixer, err := NewFixer(cfg)
	if err != nil {
		t.Fatalf("Failed to create fixer: %v", err)
	}

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.test.js")

	code := `test('example', () => {
  const random = Math.random();
  expect(random).toBeLessThan(0.5);
});`

	if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	opts := FixOptions{
		FilePath:  testFile,
		DryRun:    false,
		Mode:      ModeConservative,
		Framework: "jest",
	}

	result, err := fixer.Fix(opts)
	if err != nil {
		t.Fatalf("Fix failed: %v", err)
	}

	if len(result.Applied) == 0 {
		t.Error("Expected at least one applied fix")
	}

	content, _ := os.ReadFile(testFile)
	if string(content) == code {
		t.Error("File should be modified after applying fixes")
	}
}

func TestDeduplicateFixes(t *testing.T) {
	cfg := config.DefaultConfig()
	fixer, _ := NewFixer(cfg)

	fixes := []Fix{
		{OldCode: "Math.random()", NewCode: "0.5"},
		{OldCode: "Math.random()", NewCode: "0.5"},
		{OldCode: "Date.now()", NewCode: "123"},
	}

	unique := fixer.deduplicateFixes(fixes)

	if len(unique) != 2 {
		t.Errorf("Expected 2 unique fixes, got %d", len(unique))
	}
}

func TestDetectFramework(t *testing.T) {
	cfg := config.DefaultConfig()
	fixer, _ := NewFixer(cfg)

	tests := []struct {
		filePath string
		code     string
		expected string
	}{
		{"test.py", "", "pytest"},
		{"test_example.py", "", "pytest"},
		{"test.go", "", "go"},
		{"example_test.go", "", "go"},
		{"test.test.js", "", "jest"},
		{"test.test.ts", "import { test } from '@playwright/test'", "playwright"},
		{"test.test.js", "import { describe } from 'vitest'", "vitest"},
		{"test.test.js", "describe('mocha test'", "mocha"},
	}

	for _, tt := range tests {
		t.Run(tt.filePath, func(t *testing.T) {
			got := fixer.detectFramework(tt.filePath, []byte(tt.code))
			if got != tt.expected {
				t.Errorf("detectFramework(%s) = %s, want %s", tt.filePath, got, tt.expected)
			}
		})
	}
}