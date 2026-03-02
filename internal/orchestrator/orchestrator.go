package orchestrator

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"whyflaky/internal/analyzer"
	"whyflaky/internal/collector"
	"whyflaky/internal/config"
	"whyflaky/internal/reporter"
	"whyflaky/internal/types"
	"whyflaky/pkg/analysis"
	"whyflaky/pkg/history"
)

var logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
	Level: slog.LevelInfo,
	AddSource: true,
}))

type Orchestrator struct {
	config   *config.Config
	verbose  bool
	progress ProgressReporter
}

type ProgressReporter interface {
	Start(message string)
	Update(message string)
	Success(message string)
	Warn(message string)
	Error(err error)
	Complete()
}

func NewOrchestrator(cfg *config.Config, verbose bool) *Orchestrator {
	return &Orchestrator{
		config:   cfg,
		verbose:  verbose,
		progress: NewTerminalProgress(verbose),
	}
}

func NewSilentOrchestrator(cfg *config.Config) *Orchestrator {
	return &Orchestrator{
		config:   cfg,
		verbose:  false,
		progress: NewSilentProgress(),
	}
}

func (o *Orchestrator) DiagnoseTest(ctx context.Context, testPath string, enableAI bool) (*types.FlakeReport, error) {
	startTime := time.Now()

	logger.Debug("Starting diagnosis", "testPath", testPath, "enableAI", enableAI)

	o.progress.Start("Initializing collector")
	collectorInst, err := o.initializeCollector()
	if err != nil {
		o.progress.Error(err)
		logger.Error("Collector initialization failed", "error", err)
		return nil, fmt.Errorf("collector initialization failed: %w", err)
	}
	o.progress.Success("Collector initialized")
	logger.Debug("Collector initialized successfully")

	o.progress.Start("Collecting test data")
	testCase, err := o.collectTestData(ctx, collectorInst, testPath)
	if err != nil {
		o.progress.Error(err)
		logger.Error("Test collection failed", "error", err, "testPath", testPath)
		return nil, fmt.Errorf("test collection failed: %w", err)
	}
	o.progress.Success(fmt.Sprintf("Found test: %s", testCase.Name))
	logger.Debug("Test collected", "name", testCase.Name, "framework", testCase.Framework)

	o.progress.Start("Collecting logs")
	logs, err := o.collectLogs(ctx, collectorInst, testCase)
	if err != nil {
		o.progress.Warn(fmt.Sprintf("Log collection warning: %v", err))
		logger.Warn("Log collection failed, continuing without logs", "error", err)
		logs = []string{}
	} else if len(logs) > 0 {
		o.progress.Success(fmt.Sprintf("Collected %d log lines", len(logs)))
		logger.Debug("Logs collected", "count", len(logs))
	} else {
		o.progress.Update("No logs found")
		logger.Debug("No logs found for test")
	}

	o.progress.Start("Running pattern detection")
	analysisEngine, err := o.initializeAnalyzer(enableAI)
	if err != nil {
		o.progress.Error(err)
		logger.Error("Analyzer initialization failed", "error", err)
		return nil, fmt.Errorf("analyzer initialization failed: %w", err)
	}
	logger.Debug("Analyzer initialized", "enableAI", enableAI)

	report, err := o.runAnalysis(ctx, analysisEngine, testCase, logs)
	if err != nil {
		o.progress.Error(err)
		logger.Error("Analysis failed", "error", err)
		return nil, fmt.Errorf("analysis failed: %w", err)
	}

	patternsFound := len(report.DetectedPatterns)
	if patternsFound > 0 {
		o.progress.Success(fmt.Sprintf("Detected %d potential issues", patternsFound))
		logger.Info("Patterns detected", "count", patternsFound)
	} else {
		o.progress.Success("Analysis complete - no obvious patterns found")
		logger.Debug("No patterns detected")
	}

	o.progress.Start("Analyzing test execution order dependencies")
	orderDeps, err := o.detectOrderDependencies(ctx, testCase)
	if err != nil {
		o.progress.Warn(fmt.Sprintf("Order dependency detection warning: %v", err))
		logger.Warn("Order dependency detection failed", "error", err)
	} else if len(orderDeps) > 0 {
		report.OrderDependencies = orderDeps
		o.progress.Success(fmt.Sprintf("Found %d order dependencies", len(orderDeps)))
		logger.Info("Order dependencies found", "count", len(orderDeps))
	} else {
		o.progress.Update("No order dependencies detected")
		logger.Debug("No order dependencies detected")
	}

	o.progress.Start("Calculating CI cost impact")
	costEst, err := o.calculateCost(ctx, testCase)
	if err != nil {
		o.progress.Warn(fmt.Sprintf("Cost calculation warning: %v", err))
		logger.Warn("Cost calculation failed", "error", err)
	} else if costEst != nil {
		report.CostEstimate = costEst
		o.progress.Success(fmt.Sprintf("Estimated monthly cost: $%.2f", costEst.CostPerMonth))
		logger.Info("Cost calculated", "costPerMonth", costEst.CostPerMonth)
	} else {
		o.progress.Update("Insufficient data for cost estimation")
		logger.Debug("Insufficient data for cost estimation")
	}

	if err := o.saveToHistory(ctx, testCase, report, time.Since(startTime)); err != nil {
		if o.verbose {
			o.progress.Warn(fmt.Sprintf("Failed to save history: %v", err))
		}
		logger.Warn("Failed to save to history", "error", err)
	}

	elapsed := time.Since(startTime)
	if o.verbose {
		o.progress.Update(fmt.Sprintf("Total analysis time: %v", elapsed.Round(time.Millisecond)))
	}
	logger.Debug("Diagnosis completed", "duration", elapsed.String())

	o.progress.Complete()
	return report, nil
}

func (o *Orchestrator) initializeCollector() (*collector.DefaultCollector, error) {
	return collector.NewCollector(o.config)
}

func (o *Orchestrator) collectTestData(ctx context.Context, c *collector.DefaultCollector, testPath string) (*types.TestCase, error) {
	testCase, err := c.CollectTest(ctx, testPath)
	if err != nil {
		return nil, err
	}

	if o.verbose {
		o.progress.Update(fmt.Sprintf("File: %s (line %d)", testCase.FilePath, testCase.LineNumber))
		o.progress.Update(fmt.Sprintf("Framework: %s", testCase.Framework))
	}

	return testCase, nil
}

func (o *Orchestrator) collectLogs(ctx context.Context, c *collector.DefaultCollector, testCase *types.TestCase) ([]string, error) {
	return c.CollectLogs(ctx, testCase)
}

func (o *Orchestrator) initializeAnalyzer(enableAI bool) (*analyzer.Analyzer, error) {
	return analyzer.NewAnalyzer(o.config, enableAI)
}

func (o *Orchestrator) runAnalysis(ctx context.Context, engine *analyzer.Analyzer, testCase *types.TestCase, logs []string) (*types.FlakeReport, error) {
	report, err := engine.Analyze(ctx, testCase, logs)
	if err != nil {
		if isRetryableError(err) {
			o.progress.Warn("Retrying analysis due to transient error")
			time.Sleep(2 * time.Second)
			return engine.Analyze(ctx, testCase, logs)
		}
		return nil, err
	}

	return report, nil
}

func (o *Orchestrator) GenerateReport(report *types.FlakeReport) error {
	o.progress.Start("Generating report")

	reportManager := reporter.NewReporterManager(o.config)
	if err := reportManager.GenerateAll(report); err != nil {
		o.progress.Error(err)
		return fmt.Errorf("report generation failed: %w", err)
	}

	o.progress.Success("Report generated successfully")
	return nil
}

func isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	errMsg := err.Error()

	if strings.Contains(errMsg, "timeout") || strings.Contains(errMsg, "connection refused") ||
		strings.Contains(errMsg, "temporary failure") || strings.Contains(errMsg, "EOF") {
		return true
	}

	if strings.Contains(errMsg, "rate limit") || strings.Contains(errMsg, "429") {
		return true
	}

	return false
}

func (o *Orchestrator) detectOrderDependencies(_ context.Context, testCase *types.TestCase) ([]analysis.OrderDependency, error) {
	historyPath, err := o.getHistoryPath()
	if err != nil {
		return nil, err
	}

	storage, err := history.NewLocalStorage(historyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open history: %w", err)
	}
	defer func() { _ = storage.Close() }()

	projectID := o.config.Project.Name
	dependencies, err := analysis.DetectOrderDependencies(projectID, storage, 0.7)
	if err != nil {
		return nil, err
	}

	var relevantDeps []analysis.OrderDependency
	for _, dep := range dependencies {
		if dep.TestName == testCase.Name {
			relevantDeps = append(relevantDeps, dep)
		}
	}

	return relevantDeps, nil
}

func (o *Orchestrator) calculateCost(_ context.Context, testCase *types.TestCase) (*analysis.CostEstimate, error) {
	historyPath, err := o.getHistoryPath()
	if err != nil {
		return nil, err
	}

	storage, err := history.NewLocalStorage(historyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open history: %w", err)
	}
	defer func() { _ = storage.Close() }()

	projectID := o.config.Project.Name
	runs, err := storage.GetRuns(projectID, testCase.Name, 100)
	if err != nil {
		return nil, err
	}

	return analysis.CalculateCost(runs, 0), nil
}

func (o *Orchestrator) saveToHistory(_ context.Context, testCase *types.TestCase, report *types.FlakeReport, duration time.Duration) error {
	historyPath, err := o.getHistoryPath()
	if err != nil {
		return err
	}

	storage, err := history.NewLocalStorage(historyPath)
	if err != nil {
		return fmt.Errorf("failed to open history: %w", err)
	}
	defer func() { _ = storage.Close() }()

	status := "pass"
	if report.HasCriticalIssues() {
		status = "fail"
	}

	commitSHA, branch := o.getGitInfo()

	osName := os.Getenv("RUNNER_OS")
	if osName == "" {
		osName = "local"
	}

	run := &history.TestRun{
		ProjectID:    o.config.Project.Name,
		TestName:     testCase.Name,
		Status:       status,
		CommitSHA:    commitSHA,
		Branch:       branch,
		OS:           osName,
		Framework:    testCase.Framework,
		DurationMs:   int(duration.Milliseconds()),
		ErrorMessage: "",
		Timestamp:    time.Now(),
	}

	if err := storage.Save(run); err != nil {
		return fmt.Errorf("failed to save test run: %w", err)
	}

	return nil
}

func (o *Orchestrator) getGitInfo() (commitSHA string, branch string) {
	commitSHA = os.Getenv("GITHUB_SHA")
	branch = os.Getenv("GITHUB_REF_NAME")

	if commitSHA != "" && branch != "" {
		return commitSHA, branch
	}

	cmd := exec.Command("git", "rev-parse", "HEAD")
	if out, err := cmd.Output(); err == nil {
		commitSHA = strings.TrimSpace(string(out))
	}

	cmd = exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	if out, err := cmd.Output(); err == nil {
		branch = strings.TrimSpace(string(out))
	}

	return commitSHA, branch
}

func (o *Orchestrator) getHistoryPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(homeDir, ".whyflaky", "history.db"), nil
}
