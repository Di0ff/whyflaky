package watcher

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"whyflaky/internal/analyzer"
	"whyflaky/internal/config"
	"whyflaky/internal/types"
)

type Watcher struct {
	config    *config.Config
	analyzer  *analyzer.Analyzer
	notifier  *Notifier
	opts      WatchOptions
	fileCache map[string]*FileState
	lastEvent time.Time
	mu        sync.RWMutex
}

func NewWatcher(cfg *config.Config, opts WatchOptions) (*Watcher, error) {
	analyzerInst, err := analyzer.NewAnalyzer(cfg, false)
	if err != nil {
		return nil, fmt.Errorf("failed to create analyzer: %w", err)
	}

	notifier := NewNotifier(opts.Notify)

	if opts.DebounceMs == 0 {
		opts.DebounceMs = 500
	}

	if opts.Threshold == 0 {
		opts.Threshold = 1
	}

	return &Watcher{
		config:    cfg,
		analyzer:  analyzerInst,
		notifier:  notifier,
		opts:      opts,
		fileCache: make(map[string]*FileState),
		lastEvent: time.Now(),
	}, nil
}

func (w *Watcher) Watch(ctx context.Context) error {
	fmt.Printf("🔍 Watching for changes in:\n")
	for _, path := range w.opts.Paths {
		fmt.Printf("  - %s\n", path)
	}
	fmt.Printf("\nPress Ctrl+C to stop\n\n")

	ticker := time.NewTicker(time.Duration(w.opts.DebounceMs) * time.Millisecond)
	defer ticker.Stop()

	if err := w.scanInitial(ctx); err != nil {
		return fmt.Errorf("initial scan failed: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := w.scanChanges(ctx); err != nil {
				fmt.Printf("⚠️  Scan error: %v\n", err)
			}
		}
	}
}

func (w *Watcher) scanInitial(_ context.Context) error {
	files, err := w.findTestFiles()
	if err != nil {
		return err
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	for _, file := range files {
		hash, err := w.hashFile(file)
		if err != nil {
			continue
		}

		info, err := os.Stat(file)
		if err != nil {
			continue
		}

		w.fileCache[file] = &FileState{
			FilePath:     file,
			LastModified: info.ModTime(),
			LastAnalyzed: time.Time{},
			Hash:         hash,
		}
	}

	fmt.Printf("📁 Watching %d test files\n\n", len(files))
	return nil
}

func (w *Watcher) scanChanges(ctx context.Context) error {
	files, err := w.findTestFiles()
	if err != nil {
		return err
	}

	for _, file := range files {
		if err := w.checkFile(ctx, file); err != nil {
			continue
		}
	}

	return nil
}

func (w *Watcher) checkFile(ctx context.Context, filePath string) error {
	info, err := os.Stat(filePath)
	if err != nil {
		return err
	}

	hash, err := w.hashFile(filePath)
	if err != nil {
		return err
	}

	w.mu.RLock()
	cached, exists := w.fileCache[filePath]
	w.mu.RUnlock()

	if !exists {
		w.mu.Lock()
		w.fileCache[filePath] = &FileState{
			FilePath:     filePath,
			LastModified: info.ModTime(),
			Hash:         hash,
		}
		w.mu.Unlock()
		return w.analyzeFile(ctx, filePath)
	}

	if cached.Hash == hash {
		return nil
	}

	w.mu.Lock()
	cached.LastModified = info.ModTime()
	cached.Hash = hash
	w.mu.Unlock()

	if time.Since(w.lastEvent) < time.Duration(w.opts.DebounceMs)*time.Millisecond {
		return nil
	}

	w.lastEvent = time.Now()

	return w.analyzeFile(ctx, filePath)
}

func (w *Watcher) analyzeFile(ctx context.Context, filePath string) error {
	code, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	framework := w.opts.Framework
	if framework == "" {
		framework = w.detectFramework(filePath, code)
	}

	testCase := &types.TestCase{
		Name:       filepath.Base(filePath),
		Code:       string(code),
		FilePath:   filePath,
		Framework:  framework,
		LineNumber: 1,
	}

	start := time.Now()
	report, err := w.analyzer.Analyze(ctx, testCase, nil)
	if err != nil {
		return err
	}

	duration := time.Since(start)

	patterns := report.DetectedPatterns
	if len(patterns) < w.opts.Threshold {
		return nil
	}

	result := &AnalysisResult{
		FilePath:         filePath,
		Patterns:         patterns,
		PatternCount:     len(patterns),
		HighConfidence:   w.countHighConfidence(patterns),
		Timestamp:        time.Now(),
		AnalysisDuration: duration,
	}

	w.displayResult(result)

	if w.opts.Notify {
		w.notifier.Notify(result)
	}

	w.mu.Lock()
	if cached, exists := w.fileCache[filePath]; exists {
		cached.LastAnalyzed = time.Now()
		cached.PatternCount = len(patterns)
	}
	w.mu.Unlock()

	return nil
}

func (w *Watcher) displayResult(result *AnalysisResult) {
	fmt.Printf("⚠️  [%s] Flaky patterns detected in %s\n",
		result.Timestamp.Format("15:04:05"),
		filepath.Base(result.FilePath))

	fmt.Printf("   Found %d patterns (%d high confidence)\n",
		result.PatternCount, result.HighConfidence)

	for i, pattern := range result.Patterns {
		if i >= 3 {
			fmt.Printf("   ... and %d more\n", result.PatternCount-3)
			break
		}

		confidenceIcon := "⚠️ "
		if pattern.Confidence >= 0.8 {
			confidenceIcon = "❌"
		}

		fmt.Printf("   %s %s (%.0f%%) - %s\n",
			confidenceIcon,
			pattern.Type,
			pattern.Confidence*100,
			truncate(pattern.Description, 60))
	}

	fmt.Printf("   Analysis took %v\n\n", result.AnalysisDuration)
}

func (w *Watcher) findTestFiles() ([]string, error) {
	var files []string

	for _, path := range w.opts.Paths {
		info, err := os.Stat(path)
		if err != nil {
			continue
		}

		if !info.IsDir() {
			if w.isTestFile(path) {
				files = append(files, path)
			}
			continue
		}

		err = filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}

			if info.IsDir() {
				if strings.HasPrefix(filepath.Base(p), ".") {
					return filepath.SkipDir
				}
				if strings.Contains(p, "node_modules") || strings.Contains(p, "vendor") {
					return filepath.SkipDir
				}
				return nil
			}

			if w.isTestFile(p) {
				files = append(files, p)
			}

			return nil
		})

		if err != nil {
			continue
		}
	}

	return files, nil
}

func (w *Watcher) isTestFile(path string) bool {
	base := filepath.Base(path)

	patterns := []string{
		".test.js", ".test.jsx", ".test.ts", ".test.tsx",
		".spec.js", ".spec.jsx", ".spec.ts", ".spec.tsx",
		"_test.go", "test_", "_test.py",
	}

	for _, pattern := range patterns {
		if strings.Contains(base, pattern) {
			return true
		}
	}

	return false
}

func (w *Watcher) hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: failed to close file: %v\n", closeErr)
		}
	}()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func (w *Watcher) detectFramework(filePath string, code []byte) string {
	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".py":
		return "pytest"
	case ".go":
		return "go"
	case ".js", ".jsx", ".ts", ".tsx":
		if strings.Contains(string(code), "@playwright/test") {
			return "playwright"
		}
		if strings.Contains(string(code), "vitest") {
			return "vitest"
		}
		if strings.Contains(string(code), "mocha") {
			return "mocha"
		}
		return "jest"
	default:
		return "jest"
	}
}

func (w *Watcher) countHighConfidence(patterns []types.Pattern) int {
	count := 0
	for _, p := range patterns {
		if p.Confidence >= 0.8 {
			count++
		}
	}
	return count
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
