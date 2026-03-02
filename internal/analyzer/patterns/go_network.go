package patterns

import (
	"bufio"
	"regexp"
	"strings"

	"whyflaky/internal/types"
)

type GoNetworkDetector struct {
	enabled bool
}

func NewGoNetworkDetector() *GoNetworkDetector {
	return &GoNetworkDetector{
		enabled: true,
	}
}

func (d *GoNetworkDetector) Name() string {
	return "Go Network Issues"
}

func (d *GoNetworkDetector) Enabled() bool {
	return d.enabled
}

func (d *GoNetworkDetector) Detect(code string, testCase *types.TestCase) ([]types.Pattern, error) {
	if testCase.Framework != "go" && testCase.Framework != "testing" {
		return nil, nil
	}

	var patterns []types.Pattern

	if pattern := d.detectHTTPWithoutMock(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectNetDial(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectLocalhostConnections(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectExternalURLs(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectMissingHTTPTimeouts(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	return patterns, nil
}

func (d *GoNetworkDetector) detectHTTPWithoutMock(code string) *types.Pattern {
	httpPattern := regexp.MustCompile(`http\.(Get|Post|Put|Delete|Head)\s*\(`)

	if !httpPattern.MatchString(code) {
		return nil
	}

	isMocked := strings.Contains(code, "httptest") ||
		strings.Contains(code, "mockhttp") ||
		strings.Contains(code, "httpmock") ||
		strings.Contains(code, "gock") ||
		strings.Contains(code, "RoundTripperFunc")

	if isMocked {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if httpPattern.MatchString(line) {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeNetwork,
		Confidence:  0.92,
		Description: "Test makes real HTTP requests without mocking (http.Get/Post) - network flakiness inevitable. Use httptest.Server or mock transport.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "critical",
	}
}

func (d *GoNetworkDetector) detectNetDial(code string) *types.Pattern {
	dialPattern := regexp.MustCompile(`net\.Dial\s*\(`)

	if !dialPattern.MatchString(code) {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if strings.Contains(line, "net.Dial") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeNetwork,
		Confidence:  0.90,
		Description: "Test uses net.Dial for real network connections - highly flaky. Consider using net.Pipe or mock connections.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *GoNetworkDetector) detectLocalhostConnections(code string) *types.Pattern {
	localhostPattern := regexp.MustCompile(`(localhost|127\.0\.0\.1|::1):\d+`)

	if !localhostPattern.MatchString(code) {
		return nil
	}

	if strings.Contains(code, "httptest.NewServer") || strings.Contains(code, "httptest.NewTLSServer") {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if localhostPattern.MatchString(line) {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeNetwork,
		Confidence:  0.85,
		Description: "Test connects to hard-coded localhost ports - port may be in use or service not running. Use httptest.Server instead.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *GoNetworkDetector) detectExternalURLs(code string) *types.Pattern {
	urlPattern := regexp.MustCompile(`https?://([a-zA-Z0-9.-]+)`)

	matches := urlPattern.FindAllStringSubmatch(code, -1)
	if len(matches) == 0 {
		return nil
	}

	if strings.Contains(code, "// example") || strings.Contains(code, "// Example") {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.HasPrefix(strings.TrimSpace(line), "//") {
			continue
		}

		if strings.Contains(line, "localhost") || strings.Contains(line, "127.0.0.1") {
			continue
		}

		if urlPattern.MatchString(line) {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeNetwork,
		Confidence:  0.95,
		Description: "Test makes requests to external URLs - extreme network flakiness. Mock all external dependencies.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "critical",
	}
}

func (d *GoNetworkDetector) detectMissingHTTPTimeouts(code string) *types.Pattern {
	clientPattern := regexp.MustCompile(`&?http\.Client\s*\{`)

	if !clientPattern.MatchString(code) {
		return nil
	}

	hasTimeout := strings.Contains(code, "Timeout:") || strings.Contains(code, "context.WithTimeout")

	if hasTimeout {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if strings.Contains(line, "http.Client") && strings.Contains(line, "{") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeNetwork,
		Confidence:  0.80,
		Description: "http.Client created without timeout - test can hang indefinitely on slow/failed connections",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}
