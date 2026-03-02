package patterns

import (
	"bufio"
	"strings"

	"whyflaky/internal/types"
)

type RandomDetector struct {
	minConfidence float64
	enabled       bool
}

func NewRandomDetector(minConfidence float64) *RandomDetector {
	return &RandomDetector{
		minConfidence: minConfidence,
		enabled:       true,
	}
}

func (d *RandomDetector) Name() string {
	return "Randomness/Non-determinism"
}

func (d *RandomDetector) Enabled() bool {
	return d.enabled
}

func (d *RandomDetector) Detect(code string, _ *types.TestCase) ([]types.Pattern, error) {
	var patterns []types.Pattern

	if pattern := d.detectMathRandom(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectDateNow(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectUUID(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	if pattern := d.detectRandomGenerators(code); pattern != nil {
		patterns = append(patterns, *pattern)
	}

	filtered := make([]types.Pattern, 0)
	for _, p := range patterns {
		if p.Confidence >= d.minConfidence {
			filtered = append(filtered, p)
		}
	}

	return filtered, nil
}

func (d *RandomDetector) detectMathRandom(code string) *types.Pattern {
	if !strings.Contains(code, "Math.random()") {
		return nil
	}

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "Math.random()") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	return &types.Pattern{
		Type:        types.PatternTypeRandom,
		Confidence:  0.95,
		Description: "Math.random() used - generates non-deterministic values",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "high",
	}
}

func (d *RandomDetector) detectDateNow(code string) *types.Pattern {
	if !strings.Contains(code, "Date.now()") && !strings.Contains(code, "new Date()") {
		return nil
	}

	hasFakeTimers := strings.Contains(code, "jest.useFakeTimers") ||
		strings.Contains(code, "sinon.useFakeTimers") ||
		strings.Contains(code, "mockdate")

	var evidence []string
	var lineNumbers []int

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.Contains(line, "Date.now()") || strings.Contains(line, "new Date()") {
			evidence = append(evidence, strings.TrimSpace(line))
			lineNumbers = append(lineNumbers, lineNum)
		}
	}

	if len(evidence) == 0 {
		return nil
	}

	confidence := 0.85
	description := "Date.now() or new Date() without fake timers"

	if hasFakeTimers {
		confidence = 0.3
		description = "Date operations found but fake timers are used"
	}

	return &types.Pattern{
		Type:        types.PatternTypeRandom,
		Confidence:  confidence,
		Description: description,
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}

func (d *RandomDetector) detectUUID(code string) *types.Pattern {
	uuidPatterns := []string{"uuid.v4", "uuidv4", "crypto.randomUUID"}

	var evidence []string
	var lineNumbers []int
	foundUUID := false

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		for _, pattern := range uuidPatterns {
			if strings.Contains(line, pattern) {
				foundUUID = true
				evidence = append(evidence, strings.TrimSpace(line))
				lineNumbers = append(lineNumbers, lineNum)
				break
			}
		}
	}

	if !foundUUID {
		return nil
	}

	return &types.Pattern{
		Type:        types.PatternTypeRandom,
		Confidence:  0.9,
		Description: "UUID generation detected - creates non-deterministic identifiers",
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}

func (d *RandomDetector) detectRandomGenerators(code string) *types.Pattern {
	generators := []string{"faker.", "chance.", "casual."}

	var evidence []string
	var lineNumbers []int
	foundGenerator := false

	scanner := bufio.NewScanner(strings.NewReader(code))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		for _, gen := range generators {
			if strings.Contains(line, gen) {
				foundGenerator = true
				evidence = append(evidence, strings.TrimSpace(line))
				lineNumbers = append(lineNumbers, lineNum)
				break
			}
		}
	}

	if !foundGenerator {
		return nil
	}

	hasSeeding := strings.Contains(code, "seed") || strings.Contains(code, "Seed")

	confidence := 0.8
	description := "Random data generator (faker/chance) without apparent seeding"

	if hasSeeding {
		confidence = 0.4
		description = "Random data generator found but seeding detected"
	}

	return &types.Pattern{
		Type:        types.PatternTypeRandom,
		Confidence:  confidence,
		Description: description,
		Evidence:    evidence,
		LineNumbers: lineNumbers,
		Severity:    "medium",
	}
}
