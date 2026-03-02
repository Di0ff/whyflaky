package patterns

import (
	"bufio"
	"regexp"
	"strings"

	"whyflaky/internal/types"
)

type GoRaceDetector struct {
	enabled bool
}

func NewGoRaceDetector() *GoRaceDetector {
	return &GoRaceDetector{
		enabled: true,
	}
}

func (d *GoRaceDetector) Name() string {
	return "Go Race Conditions"
}

func (d *GoRaceDetector) Enabled() bool {
	return d.enabled
}

func (d *GoRaceDetector) Detect(code string, testCase *types.TestCase) ([]types.Pattern, error) {
	if testCase.Framework != "go" && testCase.Framework != "testing" {
		return nil, nil
	}

	var patterns []types.Pattern

	if pattern := d.detectUnsyncedGoroutines(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectSharedStateWithoutLock(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectMissingWaitGroupWait(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectChannelIssues(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectMapRace(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	return patterns, nil
}

func (d *GoRaceDetector) detectUnsyncedGoroutines(code string) *types.Pattern {
	goroutinePattern := regexp.MustCompile(`go\s+(func\s*\(|[a-zA-Z_][a-zA-Z0-9_]*\s*\()`)

	if !goroutinePattern.MatchString(code) {
		return nil
	}

	hasSyncMechanisms := strings.Contains(code, "WaitGroup") ||
		strings.Contains(code, "sync.Mutex") ||
		strings.Contains(code, "sync.RWMutex") ||
		strings.Contains(code, "<-") && strings.Contains(code, "chan") ||
		strings.Contains(code, "context.Done")

	if hasSyncMechanisms {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if strings.Contains(line, "go func") || (strings.HasPrefix(strings.TrimSpace(line), "go ") && strings.Contains(line, "(")) {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRace,
		Confidence:  0.90,
		Description: "Goroutines launched without apparent synchronization (WaitGroup, channels, or mutexes) - likely race condition",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "critical",
	}
}

func (d *GoRaceDetector) detectSharedStateWithoutLock(code string) *types.Pattern {
	hasGoroutines := strings.Contains(code, "go func") || strings.Contains(code, "go ")
	if !hasGoroutines {
		return nil
	}

	sharedVarPattern := regexp.MustCompile(`(counter|count|result|data|state|cache|map\[)`)
	if !sharedVarPattern.MatchString(code) {
		return nil
	}

	hasMutex := strings.Contains(code, "sync.Mutex") ||
		strings.Contains(code, "sync.RWMutex") ||
		strings.Contains(code, ".Lock()") ||
		strings.Contains(code, ".RLock()")

	if hasMutex {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if (strings.Contains(line, "counter++") ||
			strings.Contains(line, "counter--") ||
			strings.Contains(line, "count++") ||
			strings.Contains(line, "result =") ||
			strings.Contains(line, "data[") ||
			strings.Contains(line, "map[")) && !strings.Contains(line, "//") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRace,
		Confidence:  0.85,
		Description: "Shared state accessed from goroutines without mutex protection - data race detected",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "critical",
	}
}

func (d *GoRaceDetector) detectMissingWaitGroupWait(code string) *types.Pattern {
	hasWaitGroupAdd := strings.Contains(code, ".Add(")
	if !hasWaitGroupAdd {
		return nil
	}

	hasWait := strings.Contains(code, ".Wait()")
	if hasWait {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if strings.Contains(line, ".Add(") && strings.Contains(line, "wg") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRace,
		Confidence:  0.95,
		Description: "WaitGroup.Add() called but no Wait() found - test may exit before goroutines complete, causing race conditions",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "critical",
	}
}

func (d *GoRaceDetector) detectChannelIssues(code string) *types.Pattern {
	hasChanSend := strings.Contains(code, "<-")
	if !hasChanSend {
		return nil
	}

	unbufferedPattern := regexp.MustCompile(`make\s*\(\s*chan\s+\w+\s*\)`)
	hasUnbuffered := unbufferedPattern.MatchString(code)

	if !hasUnbuffered {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if strings.Contains(line, "make(chan") && !strings.Contains(line, ",") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRace,
		Confidence:  0.70,
		Description: "Unbuffered channel created - can cause goroutine deadlock if send/receive not properly synchronized",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}

func (d *GoRaceDetector) detectMapRace(code string) *types.Pattern {
	hasGoroutines := strings.Contains(code, "go func") || strings.Contains(code, "go ")
	if !hasGoroutines {
		return nil
	}

	hasMapAccess := strings.Contains(code, "map[") || strings.Contains(code, "make(map")
	if !hasMapAccess {
		return nil
	}

	hasSyncMap := strings.Contains(code, "sync.Map")
	hasMutex := strings.Contains(code, "sync.Mutex") || strings.Contains(code, "Lock()")

	if hasSyncMap || hasMutex {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if (strings.Contains(line, "map[") || strings.Contains(line, "make(map")) && !strings.Contains(line, "//") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRace,
		Confidence:  0.88,
		Description: "Map accessed from goroutines without sync.Map or mutex - concurrent map read/write will panic",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "critical",
	}
}
