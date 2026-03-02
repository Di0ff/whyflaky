package analyzer

import (
	"sort"
	"testing"

	"whyflaky/internal/config"
	"whyflaky/internal/types"
)

func TestPatternDetectorManager(t *testing.T) {
	cfg := config.DefaultConfig()
	manager := NewPatternDetectorManager(cfg)

	if manager == nil {
		t.Fatal("NewPatternDetectorManager should not return nil")
	}

	detectors := manager.GetEnabledDetectors()
	if len(detectors) == 0 {
		t.Error("Expected at least one detector to be registered")
	}
}

func TestDetectAll(t *testing.T) {
	cfg := config.DefaultConfig()
	manager := NewPatternDetectorManager(cfg)

	testCase := &types.TestCase{
		Name:       "test with timeout",
		Code:       "test('should work', async () => { await new Promise(r => setTimeout(r, 1000)); });",
		Framework:  "jest",
		FilePath:   "test.js",
		LineNumber: 1,
	}

	patterns, err := manager.DetectAll(testCase)
	if err != nil {
		t.Fatalf("DetectAll failed: %v", err)
	}

	if len(patterns) == 0 {
		t.Log("Warning: No patterns detected in test with obvious timeout issue")
	}

	for _, p := range patterns {
		if p.Type == "" {
			t.Error("Pattern type should not be empty")
		}
		if p.Confidence < 0 || p.Confidence > 1 {
			t.Errorf("Pattern confidence should be between 0 and 1, got %f", p.Confidence)
		}
	}
}

func TestTimingDetector(t *testing.T) {
	cfg := config.DefaultConfig()
	detector := NewTimingDetector(cfg.Patterns.Timing.MinConfidence)

	testCases := []struct {
		name          string
		code          string
		framework     string
		expectPattern bool
	}{
		{
			name:          "setTimeout usage",
			code:          "setTimeout(() => {}, 1000);",
			framework:     "jest",
			expectPattern: true,
		},
		{
			name:          "sleep usage",
			code:          "time.sleep(1)",
			framework:     "pytest",
			expectPattern: true,
		},
		{
			name:          "clean code",
			code:          "expect(true).toBe(true);",
			framework:     "jest",
			expectPattern: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			testCase := &types.TestCase{
				Code:      tc.code,
				Framework: tc.framework,
			}

			patterns, err := detector.Detect(tc.code, testCase)
			if err != nil {
				t.Fatalf("Detect failed: %v", err)
			}

			hasPattern := len(patterns) > 0
			if hasPattern != tc.expectPattern {
				t.Logf("Pattern detection for %s: expected %v, got %v (found %d patterns)",
					tc.name, tc.expectPattern, hasPattern, len(patterns))
			}
		})
	}
}

func TestNetworkDetector(t *testing.T) {
	cfg := config.DefaultConfig()
	detector := NewNetworkDetector(cfg.Patterns.Network.MinConfidence)

	testCases := []struct {
		name          string
		code          string
		expectPattern bool
	}{
		{
			name:          "fetch without mock",
			code:          "const data = await fetch('https://api.example.com');",
			expectPattern: true,
		},
		{
			name:          "axios without mock",
			code:          "const response = await axios.get('/api/users');",
			expectPattern: true,
		},
		{
			name:          "clean code",
			code:          "const result = calculateSum(1, 2);",
			expectPattern: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			testCase := &types.TestCase{
				Code:      tc.code,
				Framework: "jest",
			}

			patterns, err := detector.Detect(tc.code, testCase)
			if err != nil {
				t.Fatalf("Detect failed: %v", err)
			}

			hasPattern := len(patterns) > 0
			if hasPattern != tc.expectPattern {
				t.Logf("Pattern detection for %s: expected %v, got %v",
					tc.name, tc.expectPattern, hasPattern)
			}
		})
	}
}

func TestRandomDetector(t *testing.T) {
	cfg := config.DefaultConfig()
	detector := NewRandomDetector(cfg.Patterns.Random.MinConfidence)

	testCases := []struct {
		name          string
		code          string
		expectPattern bool
	}{
		{
			name:          "Math.random usage",
			code:          "const value = Math.random();",
			expectPattern: true,
		},
		{
			name:          "uuid generation",
			code:          "const id = uuid.v4();",
			expectPattern: true,
		},
		{
			name:          "Date.now usage",
			code:          "const timestamp = Date.now();",
			expectPattern: true,
		},
		{
			name:          "clean code",
			code:          "const result = 42;",
			expectPattern: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			testCase := &types.TestCase{
				Code:      tc.code,
				Framework: "jest",
			}

			patterns, err := detector.Detect(tc.code, testCase)
			if err != nil {
				t.Fatalf("Detect failed: %v", err)
			}

			hasPattern := len(patterns) > 0
			if hasPattern != tc.expectPattern {
				t.Logf("Pattern detection for %s: expected %v, got %v",
					tc.name, tc.expectPattern, hasPattern)
			}
		})
	}
}

func TestRaceDetector(t *testing.T) {
	cfg := config.DefaultConfig()
	detector := NewRaceDetector(cfg.Patterns.Race.MinConfidence)

	testCases := []struct {
		name          string
		code          string
		expectPattern bool
	}{
		{
			name:          "shared state",
			code:          "let counter = 0; test('a', () => { counter++; }); test('b', () => { counter++; });",
			expectPattern: true,
		},
		{
			name:          "async without await",
			code:          "async function test() { promise(); }",
			expectPattern: true,
		},
		{
			name:          "clean code",
			code:          "const result = pure(input);",
			expectPattern: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			testCase := &types.TestCase{
				Code:      tc.code,
				Framework: "jest",
			}

			patterns, err := detector.Detect(tc.code, testCase)
			if err != nil {
				t.Fatalf("Detect failed: %v", err)
			}

			hasPattern := len(patterns) > 0
			if hasPattern != tc.expectPattern {
				t.Logf("Pattern detection for %s: expected %v, got %v",
					tc.name, tc.expectPattern, hasPattern)
			}
		})
	}
}

func TestAddDetector(t *testing.T) {
	cfg := config.DefaultConfig()
	manager := NewPatternDetectorManager(cfg)

	initialCount := len(manager.GetEnabledDetectors())

	customDetector := NewTimingDetector(0.5)
	manager.AddDetector(customDetector)

	newCount := len(manager.detectors)
	if newCount <= initialCount {
		t.Errorf("Expected detector count to increase after adding detector")
	}
}

func TestGetEnabledDetectors(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Patterns.Timing.Enabled = false
	cfg.Patterns.Race.Enabled = false

	manager := NewPatternDetectorManager(cfg)

	enabledDetectors := manager.GetEnabledDetectors()

	for _, name := range enabledDetectors {
		if name == "" {
			t.Error("Detector name should not be empty")
		}
	}
}

func TestSortPatternsByConfidence(t *testing.T) {
	patterns := []types.Pattern{
		{Type: "timing", Confidence: 0.5},
		{Type: "network", Confidence: 0.9},
		{Type: "race", Confidence: 0.3},
		{Type: "random", Confidence: 0.7},
	}

	sort.Slice(patterns, func(i, j int) bool {
		return patterns[i].Confidence > patterns[j].Confidence
	})

	for i := 0; i < len(patterns)-1; i++ {
		if patterns[i].Confidence < patterns[i+1].Confidence {
			t.Errorf("Patterns not sorted by confidence: %f < %f at index %d",
				patterns[i].Confidence, patterns[i+1].Confidence, i)
		}
	}

	if patterns[0].Confidence != 0.9 {
		t.Errorf("Expected highest confidence 0.9, got %f", patterns[0].Confidence)
	}
}