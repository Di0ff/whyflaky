package ai

import (
	"whyflaky/internal/types"
)

type Input struct {
	TestCase         *types.TestCase
	TestName         string
	Framework        string
	TestCode         string
	Logs             []string
	StackTrace       string
	DetectedPatterns []types.Pattern
	GitHistory       *types.GitHistory
}

type Output struct {
	Summary         string               `json:"summary"`
	RootCause       string               `json:"rootCause"`
	Explanation     string               `json:"explanation"`
	Confidence      float64              `json:"confidence"`
	SuspiciousLines []SuspiciousLineInfo `json:"suspiciousLines"`
	Recommendations []RecommendationInfo `json:"recommendations"`
}

type SuspiciousLineInfo struct {
	Line       int     `json:"line"`
	Reason     string  `json:"reason"`
	Confidence float64 `json:"confidence"`
}

type RecommendationInfo struct {
	Priority    int    `json:"priority"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type Metrics struct {
	Model      string
	TokensUsed int
	Cost       float64
	Duration   int64
	CacheHit   bool
}
