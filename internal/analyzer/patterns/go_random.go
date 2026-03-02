package patterns

import (
	"bufio"
	"regexp"
	"strings"

	"whyflaky/internal/types"
)

type GoRandomDetector struct {
	enabled bool
}

func NewGoRandomDetector() *GoRandomDetector {
	return &GoRandomDetector{
		enabled: true,
	}
}

func (d *GoRandomDetector) Name() string {
	return "Go Randomness/Non-Determinism"
}

func (d *GoRandomDetector) Enabled() bool {
	return d.enabled
}

func (d *GoRandomDetector) Detect(code string, testCase *types.TestCase) ([]types.Pattern, error) {
	if testCase.Framework != "go" && testCase.Framework != "testing" {
		return nil, nil
	}

	var patterns []types.Pattern

	if pattern := d.detectMathRandWithoutSeed(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectCryptoRand(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectMapIterationOrder(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectUUIDGeneration(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectNonDeterministicSelect(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	return patterns, nil
}

func (d *GoRandomDetector) detectMathRandWithoutSeed(code string) *types.Pattern {
	randPattern := regexp.MustCompile(`rand\.(Int|Float|Intn|Float64|Float32)\s*\(`)

	if !randPattern.MatchString(code) {
		return nil
	}

	hasSeed := strings.Contains(code, "rand.Seed") || strings.Contains(code, "rand.New")

	if hasSeed {
		isDeterministic := strings.Contains(code, "rand.Seed(1)") ||
			strings.Contains(code, "rand.Seed(42)") ||
			strings.Contains(code, "rand.NewSource(1)")

		if isDeterministic {
			return nil
		}

		var evidence []string
		var lineNumbers []int

		scanner := bufio.NewScanner(strings.NewReader(code))
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := scanner.Text()
			if strings.Contains(line, "rand.Seed") && strings.Contains(line, "time.Now") {
				evidence = append(evidence, strings.TrimSpace(line))
				lineNumbers = append(lineNumbers, lineNum)
			}
		}

		if len(evidence) > 0 {
			return &types.Pattern{
				Type:        types.PatternTypeRandom,
				Confidence:  0.85,
				Description: "rand.Seed() with time.Now() makes test non-deterministic. Use constant seed for tests.",
				Evidence:    evidence,
				LineNumbers: lineNumbers,
				Severity:    "medium",
			}
		}

		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if randPattern.MatchString(line) {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRandom,
		Confidence:  0.90,
		Description: "math/rand used without seed or with time-based seed - non-deterministic test results. Use fixed seed or testify/mock.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *GoRandomDetector) detectCryptoRand(code string) *types.Pattern {
	if !strings.Contains(code, "crypto/rand") {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if strings.Contains(line, "rand.Read") || strings.Contains(line, "rand.Int") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRandom,
		Confidence:  0.88,
		Description: "crypto/rand used in test - cryptographically random values are non-deterministic. Use fixed test data.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *GoRandomDetector) detectMapIterationOrder(code string) *types.Pattern {
	mapRangePattern := regexp.MustCompile(`for\s+\w+(?:,\s*\w+)?\s*:=\s*range\s+\w*[mM]ap`)

	if !mapRangePattern.MatchString(code) {
		return nil
	}

	dependsOnOrder := strings.Contains(code, "append(") ||
		strings.Contains(code, "[0]") ||
		strings.Contains(code, "[1]") ||
		strings.Contains(code, "assert.Equal") ||
		strings.Contains(code, "assert.DeepEqual")

	if !dependsOnOrder {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if strings.Contains(line, "range") && (strings.Contains(line, "map") || strings.Contains(line, "Map")) {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRandom,
		Confidence:  0.82,
		Description: "Map iteration order is non-deterministic in Go. Test may depend on iteration order causing flakiness.",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *GoRandomDetector) detectUUIDGeneration(code string) *types.Pattern {
	uuidPattern := regexp.MustCompile(`uuid\.(New|NewV4|NewRandom)`)

	if !uuidPattern.MatchString(code) {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if uuidPattern.MatchString(line) {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRandom,
		Confidence:  0.85,
		Description: "UUID generated randomly in test - use fixed UUIDs or uuid.MustParse() for deterministic tests",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}

func (d *GoRandomDetector) detectNonDeterministicSelect(code string) *types.Pattern {
	selectPattern := regexp.MustCompile(`select\s*\{`)

	if !selectPattern.MatchString(code) {
		return nil
	}

	caseCount := strings.Count(code, "case ")
	if caseCount < 2 {
		return nil
	}

	hasDefault := strings.Contains(code, "default:")

	if hasDefault {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	inSelect := false
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "select {") {
			inSelect = true
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		} else if inSelect && strings.Contains(line, "case ") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		} else if inSelect && strings.Contains(line, "}") {
			inSelect = false
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRace,
		Confidence:  0.75,
		Description: "select statement with multiple cases - if multiple channels are ready, choice is random causing non-deterministic behavior",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}
