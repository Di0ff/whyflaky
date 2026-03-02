package types

import (
	"time"

	"whyflaky/pkg/analysis"
)

type TestCase struct {
	Name       string
	FilePath   string
	Code       string
	Framework  string
	LineNumber int
	Tags       []string
}

type TestRun struct {
	TestCase   TestCase
	Status     string
	Logs       []string
	StackTrace string
	Duration   time.Duration
	Timestamp  time.Time
	CI         bool
	RunID      string
}

type Pattern struct {
	Type        PatternType
	Confidence  float64
	Description string
	Evidence    []string
	LineNumbers []int
	Severity    string
}

type PatternType string

const (
	PatternTypeTiming  PatternType = "timing"
	PatternTypeRace    PatternType = "race"
	PatternTypeNetwork PatternType = "network"
	PatternTypeRandom  PatternType = "random"
)

type FlakeReport struct {
	TestCase          TestCase
	TestRuns          []TestRun
	DetectedPatterns  []Pattern
	AIAnalysis        AIAnalysis
	SuspiciousLines   []SuspiciousLine
	Recommendations   []Recommendation
	OrderDependencies []analysis.OrderDependency
	CostEstimate      *analysis.CostEstimate
	Metadata          ReportMetadata
}

type AIAnalysis struct {
	Summary     string
	RootCause   string
	Explanation string
	Confidence  float64
	Model       string
	TokensUsed  int
	Cost        float64
}

type SuspiciousLine struct {
	FilePath   string
	LineNumber int
	Code       string
	Reason     string
	Confidence float64
	Pattern    string
}

type Recommendation struct {
	Priority    string
	Category    string
	Title       string
	Description string
	CodeExample string
	IssueCount  int
	Confidence  float64
}

type ReportMetadata struct {
	GeneratedAt      time.Time
	AnalysisDuration time.Duration
	Version          string
	Framework        string
}

type GitCommit struct {
	Hash      string
	Author    string
	Date      time.Time
	Message   string
	FilesChanged []string
}

type GitHistory struct {
	Commits      []GitCommit
	BlameInfo    map[int]GitCommit
	FirstFlaky   *GitCommit
	RecentChanges []GitCommit
}

func (tc *TestCase) Validate() error {
	if tc.Name == "" {
		return &ValidationError{Field: "Name", Message: "test case name is required"}
	}
	if tc.FilePath == "" {
		return &ValidationError{Field: "FilePath", Message: "file path is required"}
	}
	return nil
}

func (p *Pattern) IsCritical() bool {
	return p.Severity == "high" && p.Confidence >= 0.8
}

func (fr *FlakeReport) HasCriticalIssues() bool {
	for _, pattern := range fr.DetectedPatterns {
		if pattern.IsCritical() {
			return true
		}
	}
	return false
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

type CIOutput struct {
	TestName          string                       `json:"test_name"`
	TestFile          string                       `json:"test_file"`
	FlakyScore        float64                      `json:"flaky_score"`
	HasIssues         bool                         `json:"has_issues"`
	Patterns          []CIPattern                  `json:"patterns"`
	Analysis          CIAnalysis                   `json:"analysis"`
	OrderDependencies []analysis.OrderDependency   `json:"order_dependencies,omitempty"`
	CostEstimate      *analysis.CostEstimate       `json:"cost_estimate,omitempty"`
	Framework         string                       `json:"framework"`
	GeneratedAt       string                       `json:"generated_at"`
}

type CIPattern struct {
	Type        string   `json:"type"`
	Severity    string   `json:"severity"`
	Confidence  float64  `json:"confidence"`
	Description string   `json:"description"`
	Evidence    []string `json:"evidence,omitempty"`
}

type CIAnalysis struct {
	RootCause   string  `json:"root_cause"`
	Summary     string  `json:"summary"`
	Confidence  float64 `json:"confidence"`
}

func (fr *FlakeReport) ToCIOutput() *CIOutput {
	output := &CIOutput{
		TestName:    fr.TestCase.Name,
		TestFile:    fr.TestCase.FilePath,
		Framework:   fr.TestCase.Framework,
		HasIssues:   len(fr.DetectedPatterns) > 0,
		GeneratedAt: fr.Metadata.GeneratedAt.Format("2006-01-02T15:04:05Z07:00"),
		Patterns:    make([]CIPattern, 0, len(fr.DetectedPatterns)),
	}

	var score float64
	for _, pattern := range fr.DetectedPatterns {
		weight := pattern.Confidence
		switch pattern.Severity {
		case "high":
			weight *= 0.15
		case "medium":
			weight *= 0.10
		case "low":
			weight *= 0.05
		}
		score += weight

		output.Patterns = append(output.Patterns, CIPattern{
			Type:        string(pattern.Type),
			Severity:    pattern.Severity,
			Confidence:  pattern.Confidence,
			Description: pattern.Description,
			Evidence:    pattern.Evidence,
		})
	}

	if score > 1.0 {
		score = 1.0
	}
	output.FlakyScore = score

	if fr.AIAnalysis.RootCause != "" {
		output.Analysis = CIAnalysis{
			RootCause:  fr.AIAnalysis.RootCause,
			Summary:    fr.AIAnalysis.Summary,
			Confidence: fr.AIAnalysis.Confidence,
		}
	} else {
		output.Analysis = CIAnalysis{
			RootCause:  "Pattern-based analysis only",
			Summary:    "No AI analysis available",
			Confidence: 0.0,
		}
	}

	if len(fr.OrderDependencies) > 0 {
		output.OrderDependencies = fr.OrderDependencies
	}

	if fr.CostEstimate != nil {
		output.CostEstimate = fr.CostEstimate
	}

	return output
}
