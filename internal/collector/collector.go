package collector

import (
	"context"
	"fmt"
	"whyflaky/internal/config"
	"whyflaky/internal/types"
)

type Collector interface {
	CollectTest(ctx context.Context, testPath string) (*types.TestCase, error)
	CollectLogs(ctx context.Context, testCase *types.TestCase) ([]string, error)
	CollectHistory(ctx context.Context, testCase *types.TestCase) ([]types.TestRun, error)
}

type DefaultCollector struct {
	config     *config.Config
	testParser TestParser
	logParser  LogParser
}

func NewCollector(cfg *config.Config) (*DefaultCollector, error) {
	var testParser TestParser
	switch cfg.Project.Framework {
	case "jest":
		testParser = NewJestParser()
	case "pytest":
		testParser = NewPytestParser()
	case "go", "testing":
		testParser = NewGoParser()
	case "playwright":
		testParser = NewPlaywrightParser()
	default:
		return nil, fmt.Errorf("unsupported framework: %s", cfg.Project.Framework)
	}

	logParser := NewLogParser(cfg.Project.Framework)

	return &DefaultCollector{
		config:     cfg,
		testParser: testParser,
		logParser:  logParser,
	}, nil
}

func (c *DefaultCollector) CollectTest(_ context.Context, testPath string) (*types.TestCase, error) {
	testCase, err := c.testParser.ParseTestFile(testPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse test file: %w", err)
	}

	return testCase, nil
}

func (c *DefaultCollector) CollectLogs(_ context.Context, testCase *types.TestCase) ([]string, error) {
	logs, err := c.logParser.ParseLogs(c.config.Collector.LogPath, testCase.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to parse logs: %w", err)
	}

	return logs, nil
}

func (c *DefaultCollector) CollectHistory(_ context.Context, _ *types.TestCase) ([]types.TestRun, error) {
	return []types.TestRun{}, nil
}

type TestParser interface {
	ParseTestFile(path string) (*types.TestCase, error)
	FindTests(path string) ([]*types.TestCase, error)
}

type LogParser interface {
	ParseLogs(logPath, testName string) ([]string, error)
	ParseStackTrace(logs []string) (string, error)
}
