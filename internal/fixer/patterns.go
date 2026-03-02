package fixer

import (
	"fmt"
	"regexp"
	"strings"
)

func GetAllPatterns() []TransformPattern {
	return []TransformPattern{
		setTimeoutToWaitForPattern(),
		mathRandomToSeededPattern(),
		dateNowToFixedTimePattern(),
		newDateToFixedDatePattern(),
		sleepToWaitPattern(),
		randomToSeededPythonPattern(),
		timeSleepToFixedTimePattern(),
	}
}

func setTimeoutToWaitForPattern() TransformPattern {
	return TransformPattern{
		Name:        "setTimeout-to-waitFor",
		PatternType: "timing",
		Detect: func(code string, framework string) []Match {
			var matches []Match
			re := regexp.MustCompile(`setTimeout\s*\(\s*\(\s*\)\s*=>\s*\{[^}]*\}\s*,\s*(\d+)\s*\)`)

			found := re.FindAllStringSubmatchIndex(code, -1)
			for _, loc := range found {
				matches = append(matches, Match{
					Start:       loc[0],
					End:         loc[1],
					MatchedCode: code[loc[0]:loc[1]],
					Context: map[string]string{
						"timeout": code[loc[2]:loc[3]],
					},
				})
			}
			return matches
		},
		Transform: func(match Match, framework string) (string, error) {
			timeout := match.Context["timeout"]

			switch framework {
			case "jest", "playwright", "mocha", "vitest":
				return fmt.Sprintf("await new Promise(resolve => setTimeout(resolve, %s))", timeout), nil
			default:
				return "", fmt.Errorf("unsupported framework: %s", framework)
			}
		},
		Confidence: 0.85,
		Frameworks: []string{"jest", "playwright", "mocha", "vitest"},
	}
}

func mathRandomToSeededPattern() TransformPattern {
	return TransformPattern{
		Name:        "math-random-to-seeded",
		PatternType: "random",
		Detect: func(code string, framework string) []Match {
			var matches []Match
			re := regexp.MustCompile(`Math\.random\(\)`)

			found := re.FindAllStringIndex(code, -1)
			for _, loc := range found {
				matches = append(matches, Match{
					Start:       loc[0],
					End:         loc[1],
					MatchedCode: code[loc[0]:loc[1]],
					Context:     map[string]string{},
				})
			}
			return matches
		},
		Transform: func(match Match, framework string) (string, error) {
			switch framework {
			case "jest", "mocha", "vitest":
				return "0.5", nil
			case "playwright":
				return "0.5", nil
			default:
				return "0.5", nil
			}
		},
		Confidence: 0.9,
		Frameworks: []string{"jest", "playwright", "mocha", "vitest"},
	}
}

func dateNowToFixedTimePattern() TransformPattern {
	return TransformPattern{
		Name:        "date-now-to-fixed",
		PatternType: "timing",
		Detect: func(code string, framework string) []Match {
			var matches []Match
			re := regexp.MustCompile(`Date\.now\(\)`)

			found := re.FindAllStringIndex(code, -1)
			for _, loc := range found {
				matches = append(matches, Match{
					Start:       loc[0],
					End:         loc[1],
					MatchedCode: code[loc[0]:loc[1]],
					Context:     map[string]string{},
				})
			}
			return matches
		},
		Transform: func(match Match, framework string) (string, error) {
			switch framework {
			case "jest":
				return "1609459200000", nil
			case "playwright":
				return "1609459200000", nil
			default:
				return "1609459200000", nil
			}
		},
		Confidence: 0.88,
		Frameworks: []string{"jest", "playwright", "mocha", "vitest"},
	}
}

func newDateToFixedDatePattern() TransformPattern {
	return TransformPattern{
		Name:        "new-date-to-fixed",
		PatternType: "timing",
		Detect: func(code string, framework string) []Match {
			var matches []Match
			re := regexp.MustCompile(`new\s+Date\(\s*\)`)

			found := re.FindAllStringIndex(code, -1)
			for _, loc := range found {
				matches = append(matches, Match{
					Start:       loc[0],
					End:         loc[1],
					MatchedCode: code[loc[0]:loc[1]],
					Context:     map[string]string{},
				})
			}
			return matches
		},
		Transform: func(match Match, framework string) (string, error) {
			switch framework {
			case "jest":
				return "new Date('2021-01-01T00:00:00.000Z')", nil
			case "playwright":
				return "new Date('2021-01-01T00:00:00.000Z')", nil
			default:
				return "new Date('2021-01-01T00:00:00.000Z')", nil
			}
		},
		Confidence: 0.88,
		Frameworks: []string{"jest", "playwright", "mocha", "vitest"},
	}
}

func sleepToWaitPattern() TransformPattern {
	return TransformPattern{
		Name:        "sleep-to-wait",
		PatternType: "timing",
		Detect: func(code string, framework string) []Match {
			var matches []Match

			if !strings.Contains(framework, "go") {
				return matches
			}

			re := regexp.MustCompile(`time\.Sleep\s*\(\s*(\d+)\s*\*\s*time\.(\w+)\s*\)`)

			found := re.FindAllStringSubmatchIndex(code, -1)
			for _, loc := range found {
				matches = append(matches, Match{
					Start:       loc[0],
					End:         loc[1],
					MatchedCode: code[loc[0]:loc[1]],
					Context: map[string]string{
						"duration": code[loc[2]:loc[3]],
						"unit":     code[loc[4]:loc[5]],
					},
				})
			}
			return matches
		},
		Transform: func(match Match, framework string) (string, error) {
			return "", fmt.Errorf("manual fix required for time.Sleep in Go tests")
		},
		Confidence: 0.7,
		Frameworks: []string{"go"},
	}
}

func randomToSeededPythonPattern() TransformPattern {
	return TransformPattern{
		Name:        "python-random-to-seeded",
		PatternType: "random",
		Detect: func(code string, framework string) []Match {
			var matches []Match

			if framework != "pytest" {
				return matches
			}

			re := regexp.MustCompile(`random\.random\(\)`)

			found := re.FindAllStringIndex(code, -1)
			for _, loc := range found {
				matches = append(matches, Match{
					Start:       loc[0],
					End:         loc[1],
					MatchedCode: code[loc[0]:loc[1]],
					Context:     map[string]string{},
				})
			}
			return matches
		},
		Transform: func(match Match, framework string) (string, error) {
			return "0.5", nil
		},
		Confidence: 0.9,
		Frameworks: []string{"pytest"},
	}
}

func timeSleepToFixedTimePattern() TransformPattern {
	return TransformPattern{
		Name:        "python-time-sleep-to-wait",
		PatternType: "timing",
		Detect: func(code string, framework string) []Match {
			var matches []Match

			if framework != "pytest" {
				return matches
			}

			re := regexp.MustCompile(`time\.sleep\s*\(\s*([0-9.]+)\s*\)`)

			found := re.FindAllStringSubmatchIndex(code, -1)
			for _, loc := range found {
				matches = append(matches, Match{
					Start:       loc[0],
					End:         loc[1],
					MatchedCode: code[loc[0]:loc[1]],
					Context: map[string]string{
						"duration": code[loc[2]:loc[3]],
					},
				})
			}
			return matches
		},
		Transform: func(match Match, framework string) (string, error) {
			duration := match.Context["duration"]
			return fmt.Sprintf("time.sleep(%s)", duration), nil
		},
		Confidence: 0.75,
		Frameworks: []string{"pytest"},
	}
}