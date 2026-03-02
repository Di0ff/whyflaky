package collector

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type DefaultLogParser struct {
	framework string
}

func NewLogParser(framework string) LogParser {
	return &DefaultLogParser{
		framework: framework,
	}
}

func (p *DefaultLogParser) ParseLogs(logPath, testName string) ([]string, error) {
	var logs []string

	if _, err := os.Stat(logPath); os.IsNotExist(err) {
		return logs, nil
	}

	err := filepath.Walk(logPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		if strings.HasSuffix(path, ".log") || strings.HasSuffix(path, ".txt") {
			content, err := p.readLogFile(path)
			if err != nil {
				_, _ = fmt.Fprintf(os.Stderr, "Warning: failed to read log file %s: %v\n", path, err)
				return nil
			}

			filteredLogs := p.filterLogsForTest(content, testName)
			logs = append(logs, filteredLogs...)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk log directory: %w", err)
	}

	return logs, nil
}

func (p *DefaultLogParser) ParseStackTrace(logs []string) (string, error) {
	var stackTrace []string
	inStackTrace := false

	for _, line := range logs {
		if strings.Contains(line, "Error:") ||
			strings.Contains(line, "at ") ||
			strings.Contains(line, "Traceback") {
			inStackTrace = true
		}

		if inStackTrace {
			stackTrace = append(stackTrace, line)

			if strings.TrimSpace(line) == "" {
				break
			}
		}
	}

	return strings.Join(stackTrace, "\n"), nil
}

func (p *DefaultLogParser) readLogFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: failed to close file: %v\n", closeErr)
		}
	}()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

func (p *DefaultLogParser) filterLogsForTest(logs []string, testName string) []string {
	var filtered []string
	capturing := false
	captureLines := 0

	for _, line := range logs {
		if strings.Contains(line, testName) {
			capturing = true
			captureLines = 0
		}

		if capturing {
			filtered = append(filtered, line)
			captureLines++

			if captureLines > 100 ||
				(captureLines > 5 && (strings.Contains(line, "PASS") ||
					strings.Contains(line, "FAIL") ||
					strings.Contains(line, "✓") ||
					strings.Contains(line, "✗"))) {
				capturing = false
			}
		}
	}

	if len(filtered) == 0 {
		return logs
	}

	return filtered
}
