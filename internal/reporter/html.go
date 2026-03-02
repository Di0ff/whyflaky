package reporter

import (
	"fmt"
	"html/template"
	"io"
	"os"
	"time"

	"whyflaky/internal/types"
)

type HTMLReporter struct {
	template *template.Template
}

func NewHTMLReporter() (*HTMLReporter, error) {
	tmpl, err := template.New("report").Funcs(templateFuncs()).Parse(htmlTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML template: %w", err)
	}

	return &HTMLReporter{
		template: tmpl,
	}, nil
}

func (r *HTMLReporter) Generate(report *types.FlakeReport) error {
	return r.GenerateToWriter(report, os.Stdout)
}

func (r *HTMLReporter) GenerateToWriter(report *types.FlakeReport, w io.Writer) error {
	data := r.prepareTemplateData(report)

	if err := r.template.Execute(w, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

func (r *HTMLReporter) prepareTemplateData(report *types.FlakeReport) map[string]interface{} {
	return map[string]interface{}{
		"Report":       report,
		"GeneratedAt":  time.Now().Format("2006-01-02 15:04:05"),
		"HasAI":        report.AIAnalysis.Summary != "",
		"PatternCount": len(report.DetectedPatterns),
	}
}

func templateFuncs() template.FuncMap {
	return template.FuncMap{
		"percent": func(f float64) string {
			return fmt.Sprintf("%.0f%%", f*100)
		},
		"duration": func(d time.Duration) string {
			return d.Round(time.Millisecond).String()
		},
		"severityColor": func(severity string) string {
			switch severity {
			case "high":
				return "#dc3545"
			case "medium":
				return "#ffc107"
			case "low":
				return "#28a745"
			default:
				return "#6c757d"
			}
		},
		"severityEmoji": func(severity string) string {
			switch severity {
			case "high":
				return "🔴"
			case "medium":
				return "🟡"
			case "low":
				return "🟢"
			default:
				return "⚠️"
			}
		},
	}
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Flaky Test Report - {{.Report.TestCase.Name}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            line-height: 1.6;
            color: #333;
            background: #f5f7fa;
            padding: 20px;
        }

        .container {
            max-width: 1200px;
            margin: 0 auto;
            background: white;
            border-radius: 8px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.1);
        }

        header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 30px;
            border-radius: 8px 8px 0 0;
        }

        header h1 {
            font-size: 28px;
            margin-bottom: 10px;
        }

        header .meta {
            opacity: 0.9;
            font-size: 14px;
        }

        .content {
            padding: 30px;
        }

        .section {
            margin-bottom: 40px;
        }

        .section-title {
            font-size: 20px;
            font-weight: 600;
            margin-bottom: 15px;
            display: flex;
            align-items: center;
            gap: 8px;
        }

        .pattern-card {
            background: #f8f9fa;
            border-left: 4px solid;
            padding: 15px 20px;
            margin-bottom: 15px;
            border-radius: 4px;
        }

        .pattern-card.high {
            border-left-color: #dc3545;
        }

        .pattern-card.medium {
            border-left-color: #ffc107;
        }

        .pattern-card.low {
            border-left-color: #28a745;
        }

        .pattern-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 10px;
        }

        .pattern-title {
            font-weight: 600;
            font-size: 16px;
        }

        .confidence {
            background: rgba(0,0,0,0.1);
            padding: 4px 12px;
            border-radius: 12px;
            font-size: 14px;
            font-weight: 500;
        }

        .pattern-meta {
            font-size: 14px;
            color: #666;
            margin-bottom: 8px;
        }

        .evidence {
            margin-top: 10px;
        }

        .evidence-item {
            background: white;
            padding: 8px 12px;
            margin-top: 6px;
            border-radius: 4px;
            font-family: 'Monaco', 'Courier New', monospace;
            font-size: 13px;
            overflow-x: auto;
        }

        .suspicious-line {
            background: #fff3cd;
            border-left: 3px solid #ffc107;
            padding: 15px;
            margin-bottom: 12px;
            border-radius: 4px;
        }

        .line-number {
            font-weight: 600;
            color: #856404;
            margin-bottom: 8px;
        }

        .code {
            font-family: 'Monaco', 'Courier New', monospace;
            background: white;
            padding: 10px;
            border-radius: 4px;
            margin: 8px 0;
            overflow-x: auto;
        }

        .reason {
            color: #666;
            font-size: 14px;
            margin-top: 8px;
        }

        .ai-analysis {
            background: linear-gradient(135deg, #667eea15 0%, #764ba215 100%);
            padding: 20px;
            border-radius: 8px;
            margin-top: 20px;
        }

        .ai-section {
            margin-bottom: 15px;
        }

        .ai-section h3 {
            font-size: 16px;
            margin-bottom: 8px;
            color: #667eea;
        }

        .recommendation {
            background: #e7f3ff;
            border-left: 4px solid #0066cc;
            padding: 15px 20px;
            margin-bottom: 12px;
            border-radius: 4px;
        }

        .recommendation-title {
            font-weight: 600;
            margin-bottom: 8px;
            color: #0066cc;
        }

        .metadata {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 8px;
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 15px;
        }

        .metadata-item {
            display: flex;
            flex-direction: column;
        }

        .metadata-label {
            font-size: 12px;
            text-transform: uppercase;
            color: #666;
            margin-bottom: 4px;
        }

        .metadata-value {
            font-size: 16px;
            font-weight: 600;
        }

        footer {
            text-align: center;
            padding: 20px;
            color: #666;
            font-size: 14px;
            border-top: 1px solid #eee;
        }

        .no-data {
            text-align: center;
            padding: 40px;
            color: #999;
        }
    </style>
</head>
<body>
    <div class="container">
        <header>
            <h1>🔍 Flaky Test Diagnostics Report</h1>
            <div class="meta">
                <div><strong>Test:</strong> {{.Report.TestCase.Name}}</div>
                <div><strong>File:</strong> {{.Report.TestCase.FilePath}}:{{.Report.TestCase.LineNumber}}</div>
                <div><strong>Framework:</strong> {{.Report.TestCase.Framework}}</div>
                <div><strong>Generated:</strong> {{.GeneratedAt}}</div>
            </div>
        </header>

        <div class="content">
            <!-- Detected Patterns -->
            <div class="section">
                <div class="section-title">📊 Detected Patterns ({{.PatternCount}})</div>
                {{if .Report.DetectedPatterns}}
                    {{range $index, $pattern := .Report.DetectedPatterns}}
                    <div class="pattern-card {{$pattern.Severity}}">
                        <div class="pattern-header">
                            <div class="pattern-title">
                                {{severityEmoji $pattern.Severity}} {{$pattern.Description}}
                            </div>
                            <div class="confidence">{{percent $pattern.Confidence}}</div>
                        </div>
                        <div class="pattern-meta">
                            Type: {{$pattern.Type}} | Severity: {{$pattern.Severity}}
                            {{if $pattern.LineNumbers}} | Lines: {{$pattern.LineNumbers}}{{end}}
                        </div>
                        {{if $pattern.Evidence}}
                        <div class="evidence">
                            {{range $pattern.Evidence}}
                            <div class="evidence-item">{{.}}</div>
                            {{end}}
                        </div>
                        {{end}}
                    </div>
                    {{end}}
                {{else}}
                    <div class="no-data">✓ No obvious patterns detected</div>
                {{end}}
            </div>

            <!-- Suspicious Lines -->
            {{if .Report.SuspiciousLines}}
            <div class="section">
                <div class="section-title">🎯 Suspicious Code Lines</div>
                {{range .Report.SuspiciousLines}}
                <div class="suspicious-line">
                    <div class="line-number">Line {{.LineNumber}} (Confidence: {{percent .Confidence}})</div>
                    <div class="code">{{.Code}}</div>
                    <div class="reason">→ {{.Reason}}</div>
                </div>
                {{end}}
            </div>
            {{end}}

            <!-- AI Analysis -->
            {{if .HasAI}}
            <div class="section">
                <div class="section-title">🤖 AI Analysis</div>
                <div class="ai-analysis">
                    <div class="ai-section">
                        <h3>💡 Summary</h3>
                        <p>{{.Report.AIAnalysis.Summary}}</p>
                    </div>
                    <div class="ai-section">
                        <h3>🎯 Root Cause</h3>
                        <p>{{.Report.AIAnalysis.RootCause}}</p>
                    </div>
                    {{if .Report.AIAnalysis.Explanation}}
                    <div class="ai-section">
                        <h3>📖 Explanation</h3>
                        <p>{{.Report.AIAnalysis.Explanation}}</p>
                    </div>
                    {{end}}
                    <div class="ai-section">
                        <h3>📊 Confidence</h3>
                        <p>{{percent .Report.AIAnalysis.Confidence}}</p>
                    </div>
                    {{if .Report.AIAnalysis.Model}}
                    <div class="ai-section">
                        <h3>📈 Metrics</h3>
                        <p>Model: {{.Report.AIAnalysis.Model}} | Tokens: {{.Report.AIAnalysis.TokensUsed}} | Cost: ${{printf "%.4f" .Report.AIAnalysis.Cost}}</p>
                    </div>
                    {{end}}
                </div>
            </div>
            {{end}}

            <!-- Recommendations -->
            {{if .Report.Recommendations}}
            <div class="section">
                <div class="section-title">💡 Recommendations</div>
                {{range .Report.Recommendations}}
                <div class="recommendation">
                    <div class="recommendation-title">{{.Priority}}. {{.Title}}</div>
                    <div>{{.Description}}</div>
                </div>
                {{end}}
            </div>
            {{end}}

            <!-- Metadata -->
            <div class="section">
                <div class="section-title">⏱️ Analysis Metadata</div>
                <div class="metadata">
                    <div class="metadata-item">
                        <div class="metadata-label">Duration</div>
                        <div class="metadata-value">{{duration .Report.Metadata.AnalysisDuration}}</div>
                    </div>
                    <div class="metadata-item">
                        <div class="metadata-label">Framework</div>
                        <div class="metadata-value">{{.Report.Metadata.Framework}}</div>
                    </div>
                    <div class="metadata-item">
                        <div class="metadata-label">Version</div>
                        <div class="metadata-value">{{.Report.Metadata.Version}}</div>
                    </div>
                    <div class="metadata-item">
                        <div class="metadata-label">Generated At</div>
                        <div class="metadata-value">{{.Report.Metadata.GeneratedAt.Format "15:04:05"}}</div>
                    </div>
                </div>
            </div>
        </div>

        <footer>
            Generated by <strong>WhyFlaky</strong> - AI-powered flaky test diagnostics
        </footer>
    </div>
</body>
</html>
`
