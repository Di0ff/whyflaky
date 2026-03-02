package watcher

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"whyflaky/internal/config"
	"whyflaky/internal/types"
)

func TestNewWatcher(t *testing.T) {
	cfg := config.DefaultConfig()
	opts := WatchOptions{
		Paths:     []string{"."},
		Threshold: 1,
	}

	watcher, err := NewWatcher(cfg, opts)
	if err != nil {
		t.Fatalf("Failed to create watcher: %v", err)
	}

	if watcher == nil {
		t.Fatal("Expected non-nil watcher")
	}

	if watcher.analyzer == nil {
		t.Error("Expected non-nil analyzer")
	}

	if watcher.notifier == nil {
		t.Error("Expected non-nil notifier")
	}

	if watcher.fileCache == nil {
		t.Error("Expected non-nil file cache")
	}

	if watcher.opts.DebounceMs == 0 {
		t.Error("Expected default debounce to be set")
	}

	if watcher.opts.Threshold == 0 {
		t.Error("Expected default threshold to be set")
	}
}

func TestFindTestFiles(t *testing.T) {
	tmpDir := t.TempDir()

	testFiles := []string{
		"test.test.js",
		"example.spec.ts",
		"test_example.py",
		"example_test.go",
	}

	for _, file := range testFiles {
		path := filepath.Join(tmpDir, file)
		if err := os.WriteFile(path, []byte("test content"), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	nonTestFile := filepath.Join(tmpDir, "index.js")
	if err := os.WriteFile(nonTestFile, []byte("code"), 0644); err != nil {
		t.Fatalf("Failed to create non-test file: %v", err)
	}

	cfg := config.DefaultConfig()
	opts := WatchOptions{
		Paths: []string{tmpDir},
	}

	watcher, _ := NewWatcher(cfg, opts)

	found, err := watcher.findTestFiles()
	if err != nil {
		t.Fatalf("findTestFiles failed: %v", err)
	}

	if len(found) != len(testFiles) {
		t.Errorf("Expected %d test files, found %d", len(testFiles), len(found))
	}
}

func TestIsTestFile(t *testing.T) {
	cfg := config.DefaultConfig()
	opts := WatchOptions{Paths: []string{"."}}
	watcher, _ := NewWatcher(cfg, opts)

	tests := []struct {
		path     string
		expected bool
	}{
		{"test.test.js", true},
		{"example.spec.ts", true},
		{"test_example.py", true},
		{"example_test.go", true},
		{"index.js", false},
		{"README.md", false},
		{"package.json", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := watcher.isTestFile(tt.path)
			if got != tt.expected {
				t.Errorf("isTestFile(%s) = %v, want %v", tt.path, got, tt.expected)
			}
		})
	}
}

func TestHashFile(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.js")

	content1 := "console.log('test');"
	if err := os.WriteFile(testFile, []byte(content1), 0644); err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	cfg := config.DefaultConfig()
	opts := WatchOptions{Paths: []string{tmpDir}}
	watcher, _ := NewWatcher(cfg, opts)

	hash1, err := watcher.hashFile(testFile)
	if err != nil {
		t.Fatalf("hashFile failed: %v", err)
	}

	if hash1 == "" {
		t.Error("Expected non-empty hash")
	}

	content2 := "console.log('modified');"
	if err := os.WriteFile(testFile, []byte(content2), 0644); err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	hash2, err := watcher.hashFile(testFile)
	if err != nil {
		t.Fatalf("hashFile failed: %v", err)
	}

	if hash1 == hash2 {
		t.Error("Expected different hashes for different content")
	}
}

func TestDetectFramework(t *testing.T) {
	cfg := config.DefaultConfig()
	opts := WatchOptions{Paths: []string{"."}}
	watcher, _ := NewWatcher(cfg, opts)

	tests := []struct {
		filePath string
		code     string
		expected string
	}{
		{"test.py", "", "pytest"},
		{"test.go", "", "go"},
		{"test.js", "", "jest"},
		{"test.js", "import { test } from '@playwright/test'", "playwright"},
		{"test.ts", "import { describe } from 'vitest'", "vitest"},
	}

	for _, tt := range tests {
		t.Run(tt.filePath, func(t *testing.T) {
			got := watcher.detectFramework(tt.filePath, []byte(tt.code))
			if got != tt.expected {
				t.Errorf("detectFramework(%s) = %s, want %s", tt.filePath, got, tt.expected)
			}
		})
	}
}

func TestCountHighConfidence(t *testing.T) {
	cfg := config.DefaultConfig()
	opts := WatchOptions{Paths: []string{"."}}
	watcher, _ := NewWatcher(cfg, opts)

	patterns := []types.Pattern{
		{Confidence: 0.9},
		{Confidence: 0.85},
		{Confidence: 0.7},
		{Confidence: 0.5},
	}

	count := watcher.countHighConfidence(patterns)

	if count != 2 {
		t.Errorf("Expected 2 high confidence patterns, got %d", count)
	}
}

func TestWatchWithContext(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping watch test in short mode")
	}

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.test.js")

	code := `test('example', () => {
  const random = Math.random();
});`

	if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	cfg := config.DefaultConfig()
	opts := WatchOptions{
		Paths:     []string{tmpDir},
		Threshold: 1,
	}

	watcher, err := NewWatcher(cfg, opts)
	if err != nil {
		t.Fatalf("Failed to create watcher: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = watcher.Watch(ctx)
	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Watch failed: %v", err)
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input    string
		max      int
		expected string
	}{
		{"short", 10, "short"},
		{"this is a very long string", 10, "this is..."},
		{"exactly10!", 10, "exactly10!"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := truncate(tt.input, tt.max)
			if got != tt.expected {
				t.Errorf("truncate(%s, %d) = %s, want %s", tt.input, tt.max, got, tt.expected)
			}
		})
	}
}