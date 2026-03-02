package watcher

import (
	"time"

	"whyflaky/internal/types"
)

type WatchOptions struct {
	Paths       []string
	Smart       bool
	Threshold   int
	Notify      bool
	Framework   string
	DebounceMs  int
	Incremental bool
}

type WatchEvent struct {
	FilePath  string
	EventType string
	Timestamp time.Time
}

type AnalysisResult struct {
	FilePath        string
	Patterns        []types.Pattern
	PatternCount    int
	HighConfidence  int
	Timestamp       time.Time
	AnalysisDuration time.Duration
}

type FileState struct {
	FilePath     string
	LastModified time.Time
	LastAnalyzed time.Time
	Hash         string
	PatternCount int
}