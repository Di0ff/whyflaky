package reporter

import (
	"fmt"
	"io"
	"os"
	"time"

	"whyflaky/internal/types"
)

type TerminalReporter struct {
}

func NewTerminalReporter() *TerminalReporter {
	return &TerminalReporter{}
}

func (r *TerminalReporter) Generate(report *types.FlakeReport) error {
	return r.GenerateToWriter(report, os.Stdout)
}

func (r *TerminalReporter) GenerateToWriter(report *types.FlakeReport, w io.Writer) error {
	r.displayPatterns(w, report)
	r.displaySuspiciousLines(w, report)
	r.displayAIAnalysis(w, report)
	r.displayOrderDependencies(w, report)
	r.displayCostEstimate(w, report)
	r.displayRecommendations(w, report)
	r.displayMetadata(w, report)

	return nil
}

func (r *TerminalReporter) displayPatterns(w io.Writer, report *types.FlakeReport) {
	if len(report.DetectedPatterns) > 0 {
		_, _ = fmt.Fprintf(w, "\n📊 Detected %d potential issues:\n\n", len(report.DetectedPatterns))

		for i, pattern := range report.DetectedPatterns {
			emoji := "⚠️"
			switch pattern.Severity {
			case "high":
				emoji = "🔴"
			case "medium":
				emoji = "🟡"
			case "low":
				emoji = "🟢"
			}

			_, _ = fmt.Fprintf(w, "%d. %s %s (Confidence: %.0f%%)\n",
				i+1, emoji, pattern.Description, pattern.Confidence*100)
			_, _ = fmt.Fprintf(w, "   Type: %s | Severity: %s\n", pattern.Type, pattern.Severity)

			if len(pattern.LineNumbers) > 0 {
				_, _ = fmt.Fprintf(w, "   Lines: %v\n", pattern.LineNumbers)
			}

			if len(pattern.Evidence) > 0 && len(pattern.Evidence) <= 3 {
				_, _ = fmt.Fprintf(w, "   Evidence:\n")
				for _, evidence := range pattern.Evidence {
					if len(evidence) > 80 {
						evidence = evidence[:77] + "..."
					}
					_, _ = fmt.Fprintf(w, "     • %s\n", evidence)
				}
			}
			_, _ = fmt.Fprintln(w)
		}
	} else {
		_, _ = fmt.Fprintln(w, "\n✓ No obvious patterns detected")
	}
}

func (r *TerminalReporter) displaySuspiciousLines(w io.Writer, report *types.FlakeReport) {
	if len(report.SuspiciousLines) == 0 {
		return
	}

	_, _ = fmt.Fprintln(w, "\n🎯 Suspicious Code Lines:")
	_, _ = fmt.Fprintln(w, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	maxLines := 5
	if len(report.SuspiciousLines) < maxLines {
		maxLines = len(report.SuspiciousLines)
	}

	for i := 0; i < maxLines; i++ {
		line := report.SuspiciousLines[i]
		_, _ = fmt.Fprintf(w, "\nLine %d (Confidence: %.0f%%):\n", line.LineNumber, line.Confidence*100)
		_, _ = fmt.Fprintf(w, "   %s\n", line.Code)
		_, _ = fmt.Fprintf(w, "   → %s\n", line.Reason)
	}
	_, _ = fmt.Fprintln(w)
}

func (r *TerminalReporter) displayAIAnalysis(w io.Writer, report *types.FlakeReport) {
	if report.AIAnalysis.Summary == "" {
		return
	}

	_, _ = fmt.Fprintln(w, "\n🤖 AI Analysis:")
	_, _ = fmt.Fprintln(w, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	_, _ = fmt.Fprintf(w, "\n💡 Summary: %s\n", report.AIAnalysis.Summary)
	_, _ = fmt.Fprintf(w, "\n🎯 Root Cause: %s\n", report.AIAnalysis.RootCause)

	if report.AIAnalysis.Explanation != "" {
		_, _ = fmt.Fprintf(w, "\n📖 Explanation:\n%s\n", report.AIAnalysis.Explanation)
	}

	_, _ = fmt.Fprintf(w, "\n📊 Confidence: %.0f%%\n", report.AIAnalysis.Confidence*100)

	if report.AIAnalysis.Model != "" {
		_, _ = fmt.Fprintln(w, "\n📈 AI Metrics:")
		_, _ = fmt.Fprintf(w, "   Model: %s\n", report.AIAnalysis.Model)
		_, _ = fmt.Fprintf(w, "   Tokens: %d\n", report.AIAnalysis.TokensUsed)
		_, _ = fmt.Fprintf(w, "   Cost: $%.4f\n", report.AIAnalysis.Cost)
	}
}

func (r *TerminalReporter) displayRecommendations(w io.Writer, report *types.FlakeReport) {
	if len(report.Recommendations) == 0 {
		return
	}

	_, _ = fmt.Fprintln(w, "\n💡 Recommendations:")
	_, _ = fmt.Fprintln(w, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	for i, rec := range report.Recommendations {
		priorityEmoji := "•"
		switch rec.Priority {
		case "high":
			priorityEmoji = "🔴"
		case "medium":
			priorityEmoji = "🟡"
		case "low":
			priorityEmoji = "🟢"
		}

		_, _ = fmt.Fprintf(w, "\n%d. %s %s\n", i+1, priorityEmoji, rec.Title)
		_, _ = fmt.Fprintf(w, "   %s\n", rec.Description)
		if rec.Category != "" {
			_, _ = fmt.Fprintf(w, "   Category: %s | Issues found: %d\n", rec.Category, rec.IssueCount)
		}
	}
	_, _ = fmt.Fprintln(w)
}

func (r *TerminalReporter) displayMetadata(w io.Writer, report *types.FlakeReport) {
	_, _ = fmt.Fprintln(w, "\n⏱️  Analysis completed:")
	_, _ = fmt.Fprintf(w, "   Duration: %v\n", report.Metadata.AnalysisDuration.Round(time.Millisecond))
	_, _ = fmt.Fprintf(w, "   Framework: %s\n", report.Metadata.Framework)

	if report.AIAnalysis.Summary == "" {
		_, _ = fmt.Fprintln(w, "\n💡 Tip: Use --ai flag for AI-powered root cause analysis")
		_, _ = fmt.Fprintln(w, "   Example: whyflaky diagnose test.js --ai")
	}
}

func (r *TerminalReporter) displayOrderDependencies(w io.Writer, report *types.FlakeReport) {
	if len(report.OrderDependencies) == 0 {
		return
	}

	_, _ = fmt.Fprintln(w, "\n🔗 Order Dependencies Detected:")
	_, _ = fmt.Fprintf(w, "   Found %d test order dependencies\n\n", len(report.OrderDependencies))

	for i, dep := range report.OrderDependencies {
		_, _ = fmt.Fprintf(w, "%d. Test: %s\n", i+1, dep.TestName)
		_, _ = fmt.Fprintf(w, "   Depends on: %s\n", dep.DependsOn)
		_, _ = fmt.Fprintf(w, "   Confidence: %.0f%%\n", dep.Confidence*100)
		_, _ = fmt.Fprintf(w, "   Evidence: %s\n", dep.Evidence)
		_, _ = fmt.Fprintln(w, "")
		_, _ = fmt.Fprintln(w, "   Recommendation:")
		_, _ = fmt.Fprintln(w, "   ❌ Don't rely on test execution order")
		_, _ = fmt.Fprintln(w, "   ✅ Use beforeEach/setUp to create independent state")
		_, _ = fmt.Fprintln(w, "   ✅ Clean up after tests with afterEach/tearDown")
		_, _ = fmt.Fprintln(w, "")
	}
}

func (r *TerminalReporter) displayCostEstimate(w io.Writer, report *types.FlakeReport) {
	if report.CostEstimate == nil {
		return
	}

	est := report.CostEstimate

	_, _ = fmt.Fprintln(w, "\n💰 CI Cost Impact:")
	_, _ = fmt.Fprintf(w, "   Monthly reruns: %d\n", est.MonthlyReruns)
	_, _ = fmt.Fprintf(w, "   Avg duration: %d minutes\n", est.AvgDuration)
	_, _ = fmt.Fprintf(w, "   CI time wasted: %.2f hours/month\n", est.CIHoursWasted)
	_, _ = fmt.Fprintln(w, "")
	_, _ = fmt.Fprintf(w, "   💵 Estimated cost: $%.2f/month\n", est.CostPerMonth)
	_, _ = fmt.Fprintf(w, "   📊 Yearly projection: $%.2f\n", est.YearlyCost)
	_, _ = fmt.Fprintln(w, "")
}
