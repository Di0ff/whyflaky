package fixer

import "whyflaky/internal/types"

type Mode string

const (
	ModeConservative Mode = "conservative"
	ModeAggressive   Mode = "aggressive"
)

const (
	MinConfidenceConservative = 0.8
	MinConfidenceAggressive   = 0.5
)

type FixOptions struct {
	FilePath    string
	DryRun      bool
	Mode        Mode
	Validate    bool
	Interactive bool
	Framework   string
}

type Fix struct {
	Pattern     types.Pattern
	FilePath    string
	LineStart   int
	LineEnd     int
	OldCode     string
	NewCode     string
	Explanation string
	Confidence  float64
}

type FixResult struct {
	Fixes       []Fix
	Applied     []Fix
	Skipped     []Fix
	TestsPassed bool
	RolledBack  bool
	Error       error
}

type TransformPattern struct {
	Name        string
	PatternType string
	Detect      func(code string, framework string) []Match
	Transform   func(match Match, framework string) (string, error)
	Confidence  float64
	Frameworks  []string
}

type Match struct {
	Start       int
	End         int
	MatchedCode string
	Context     map[string]string
}