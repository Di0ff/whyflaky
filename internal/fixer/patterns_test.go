package fixer

import (
	"testing"

	"whyflaky/internal/types"
)

func TestGetAllPatterns(t *testing.T) {
	patterns := GetAllPatterns()

	if len(patterns) == 0 {
		t.Fatal("Expected at least one pattern")
	}

	for i, pattern := range patterns {
		if pattern.Name == "" {
			t.Errorf("Pattern %d has empty name", i)
		}

		if pattern.PatternType == "" {
			t.Errorf("Pattern %d has empty type", i)
		}

		if pattern.Detect == nil {
			t.Errorf("Pattern %d has nil Detect function", i)
		}

		if pattern.Transform == nil {
			t.Errorf("Pattern %d has nil Transform function", i)
		}

		if pattern.Confidence <= 0 || pattern.Confidence > 1 {
			t.Errorf("Pattern %d has invalid confidence: %f", i, pattern.Confidence)
		}
	}
}

func TestSetTimeoutToWaitForPattern(t *testing.T) {
	pattern := setTimeoutToWaitForPattern()

	code := `setTimeout(() => { console.log('test'); }, 1000);`

	matches := pattern.Detect(code, "jest")

	if len(matches) == 0 {
		t.Error("Expected to detect setTimeout pattern")
	}

	if len(matches) > 0 {
		transformed, err := pattern.Transform(matches[0], "jest")
		if err != nil {
			t.Errorf("Transform failed: %v", err)
		}

		if transformed == "" {
			t.Error("Expected non-empty transformed code")
		}
	}
}

func TestMathRandomToSeededPattern(t *testing.T) {
	pattern := mathRandomToSeededPattern()

	tests := []struct {
		name          string
		code          string
		expectMatch   bool
		framework     string
	}{
		{
			name:        "Math.random",
			code:        "const x = Math.random();",
			expectMatch: true,
			framework:   "jest",
		},
		{
			name:        "No random",
			code:        "const x = 42;",
			expectMatch: false,
			framework:   "jest",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := pattern.Detect(tt.code, tt.framework)
			hasMatch := len(matches) > 0

			if hasMatch != tt.expectMatch {
				t.Errorf("Expected match=%v, got %v", tt.expectMatch, hasMatch)
			}

			if hasMatch {
				transformed, err := pattern.Transform(matches[0], tt.framework)
				if err != nil {
					t.Errorf("Transform failed: %v", err)
				}

				if transformed != "0.5" {
					t.Errorf("Expected '0.5', got '%s'", transformed)
				}
			}
		})
	}
}

func TestDateNowToFixedTimePattern(t *testing.T) {
	pattern := dateNowToFixedTimePattern()

	code := `const now = Date.now();`

	matches := pattern.Detect(code, "jest")

	if len(matches) == 0 {
		t.Error("Expected to detect Date.now pattern")
	}

	if len(matches) > 0 {
		transformed, err := pattern.Transform(matches[0], "jest")
		if err != nil {
			t.Errorf("Transform failed: %v", err)
		}

		if transformed == "" {
			t.Error("Expected non-empty transformed code")
		}
	}
}

func TestNewDateToFixedDatePattern(t *testing.T) {
	pattern := newDateToFixedDatePattern()

	code := `const date = new Date();`

	matches := pattern.Detect(code, "jest")

	if len(matches) == 0 {
		t.Error("Expected to detect new Date pattern")
	}

	if len(matches) > 0 {
		transformed, err := pattern.Transform(matches[0], "jest")
		if err != nil {
			t.Errorf("Transform failed: %v", err)
		}

		if transformed == "" {
			t.Error("Expected non-empty transformed code")
		}
	}
}

func TestRandomToSeededPythonPattern(t *testing.T) {
	pattern := randomToSeededPythonPattern()

	code := `import random
value = random.random()`

	matches := pattern.Detect(code, "pytest")

	if len(matches) == 0 {
		t.Error("Expected to detect random.random pattern")
	}

	if len(matches) > 0 {
		transformed, err := pattern.Transform(matches[0], "pytest")
		if err != nil {
			t.Errorf("Transform failed: %v", err)
		}

		if transformed != "0.5" {
			t.Errorf("Expected '0.5', got '%s'", transformed)
		}
	}
}

func TestTimeSleepToFixedTimePattern(t *testing.T) {
	pattern := timeSleepToFixedTimePattern()

	code := `time.sleep(1.5)`

	matches := pattern.Detect(code, "pytest")

	if len(matches) == 0 {
		t.Error("Expected to detect time.sleep pattern")
	}
}

func TestPatternFrameworkFiltering(t *testing.T) {
	pythonPattern := randomToSeededPythonPattern()

	jsCode := `const x = Math.random();`

	matches := pythonPattern.Detect(jsCode, "jest")

	if len(matches) != 0 {
		t.Error("Python pattern should not match JavaScript code")
	}
}

func TestPatternConfidenceLevels(t *testing.T) {
	patterns := GetAllPatterns()

	for _, pattern := range patterns {
		testCase := &types.TestCase{
			Code:      "test code",
			Framework: "jest",
		}

		_ = testCase

		if pattern.Confidence < 0.5 {
			t.Errorf("Pattern %s has low confidence: %f", pattern.Name, pattern.Confidence)
		}

		if pattern.Confidence > 1.0 {
			t.Errorf("Pattern %s has invalid confidence: %f", pattern.Name, pattern.Confidence)
		}
	}
}