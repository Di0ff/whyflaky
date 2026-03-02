package analyzer

import (
	"context"
	"fmt"
	"os"
	"sort"
	"time"

	"whyflaky/internal/ai"
	"whyflaky/internal/config"
	"whyflaky/internal/types"
)

type Analyzer struct {
	config         *config.Config
	patternManager *PatternDetectorManager
	aiClient       *ai.AIClient
	enableAI       bool
}

func NewAnalyzer(cfg *config.Config, enableAI bool) (*Analyzer, error) {
	analyzer := &Analyzer{
		config:         cfg,
		patternManager: NewPatternDetectorManager(cfg),
		enableAI:       enableAI,
	}

	if enableAI {
		aiClient, err := ai.NewAIClient(cfg)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize AI client: %w", err)
		}
		analyzer.aiClient = aiClient
	}

	return analyzer, nil
}

func (a *Analyzer) Analyze(ctx context.Context, testCase *types.TestCase, logs []string) (*types.FlakeReport, error) {
	startTime := time.Now()

	patterns, err := a.patternManager.DetectAll(testCase)
	if err != nil {
		return nil, fmt.Errorf("pattern detection failed: %w", err)
	}

	var aiAnalysis *types.AIAnalysis

	if a.enableAI && a.aiClient != nil {
		aiInput := &ai.Input{
			TestCase:         testCase,
			TestName:         testCase.Name,
			Framework:        testCase.Framework,
			TestCode:         testCase.Code,
			Logs:             logs,
			DetectedPatterns: patterns,
		}

		aiAnalysis, _, err = a.aiClient.AnalyzeFlake(ctx, aiInput)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: AI analysis failed: %v\n", err)
		}
	}

	suspiciousLines := a.correlateSuspiciousLines(patterns, aiAnalysis, testCase.Code)

	recommendations := a.generateRecommendations(patterns, aiAnalysis)

	report := &types.FlakeReport{
		TestCase:         *testCase,
		DetectedPatterns: patterns,
		SuspiciousLines:  suspiciousLines,
		Recommendations:  recommendations,
		Metadata: types.ReportMetadata{
			GeneratedAt:      time.Now(),
			AnalysisDuration: time.Since(startTime),
			Version:          "0.1.0",
			Framework:        testCase.Framework,
		},
	}

	if aiAnalysis != nil {
		report.AIAnalysis = *aiAnalysis
	}

	return report, nil
}

func (a *Analyzer) correlateSuspiciousLines(patterns []types.Pattern, _ *types.AIAnalysis, code string) []types.SuspiciousLine {
	suspiciousMap := make(map[int]*types.SuspiciousLine)

	for _, pattern := range patterns {
		for _, lineNum := range pattern.LineNumbers {
			if _, exists := suspiciousMap[lineNum]; !exists {
				suspiciousMap[lineNum] = &types.SuspiciousLine{
					LineNumber: lineNum,
					Reason:     pattern.Description,
					Confidence: pattern.Confidence,
					Pattern:    string(pattern.Type),
				}
			} else {
				existing := suspiciousMap[lineNum]
				existing.Confidence = (existing.Confidence + pattern.Confidence) / 2
				existing.Reason = fmt.Sprintf("%s; %s", existing.Reason, pattern.Description)
			}
		}
	}

	lines := splitLines(code)
	for lineNum, suspLine := range suspiciousMap {
		if lineNum > 0 && lineNum <= len(lines) {
			suspLine.Code = lines[lineNum-1]
		}
	}

	var result []types.SuspiciousLine
	for _, line := range suspiciousMap {
		result = append(result, *line)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Confidence > result[j].Confidence
	})

	return result
}

func (a *Analyzer) generateRecommendations(patterns []types.Pattern, _ *types.AIAnalysis) []types.Recommendation {
	var recommendations []types.Recommendation

	patternsByType := make(map[types.PatternType][]types.Pattern)
	for _, pattern := range patterns {
		patternsByType[pattern.Type] = append(patternsByType[pattern.Type], pattern)
	}

	for patternType, patternsOfType := range patternsByType {
		if len(patternsOfType) == 0 {
			continue
		}

		var totalConfidence float64
		for _, p := range patternsOfType {
			totalConfidence += p.Confidence
		}
		avgConfidence := totalConfidence / float64(len(patternsOfType))

		rec := a.getRecommendationForPattern(patternType, avgConfidence, len(patternsOfType))
		if rec != nil {
			if avgConfidence >= 0.8 {
				rec.Priority = "high"
			} else if avgConfidence >= 0.6 {
				rec.Priority = "medium"
			} else {
				rec.Priority = "low"
			}

			switch patternType {
			case types.PatternTypeTiming:
				rec.Category = "Timing"
			case types.PatternTypeRace:
				rec.Category = "Race Conditions"
			case types.PatternTypeNetwork:
				rec.Category = "Network"
			case types.PatternTypeRandom:
				rec.Category = "Randomness"
			}

			rec.IssueCount = len(patternsOfType)
			recommendations = append(recommendations, *rec)
		}
	}

	return recommendations
}

func (a *Analyzer) getRecommendationForPattern(patternType types.PatternType, confidence float64, count int) *types.Recommendation {
	switch patternType {
	case types.PatternTypeTiming:
		return &types.Recommendation{
			Title:       "Fix timing dependencies",
			Description: fmt.Sprintf("Found %d timing-related issues (avg confidence: %.0f%%). Replace setTimeout/sleep with proper event waiting (waitFor, waitForElement). Use fake timers for Date operations.", count, confidence*100),
			Confidence:  confidence,
		}

	case types.PatternTypeRace:
		return &types.Recommendation{
			Title:       "Resolve race conditions",
			Description: fmt.Sprintf("Found %d race condition issues (avg confidence: %.0f%%). Ensure all async operations use await. Add error handling to Promise.all. Avoid shared state between tests.", count, confidence*100),
			Confidence:  confidence,
		}

	case types.PatternTypeNetwork:
		return &types.Recommendation{
			Title:       "Mock network calls",
			Description: fmt.Sprintf("Found %d network-related issues (avg confidence: %.0f%%). Mock all external API calls using jest.mock, MSW, or similar. Add retry mechanism for unavoidable network operations.", count, confidence*100),
			Confidence:  confidence,
		}

	case types.PatternTypeRandom:
		return &types.Recommendation{
			Title:       "Eliminate randomness",
			Description: fmt.Sprintf("Found %d randomness issues (avg confidence: %.0f%%). Seed random generators, use fake timers for Date operations, or use fixed test data instead of random values.", count, confidence*100),
			Confidence:  confidence,
		}
	}

	return nil
}

func splitLines(code string) []string {
	var lines []string
	current := ""
	for _, ch := range code {
		if ch == '\n' {
			lines = append(lines, current)
			current = ""
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

type AnalysisOptions struct {
	EnableAI          bool
	IncludeGitHistory bool
	MaxPatterns       int
}
