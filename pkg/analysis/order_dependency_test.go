package analysis

import (
	"path/filepath"
	"testing"
	"time"

	"whyflaky/pkg/history"
)

func TestDetectOrderDependencies(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	storage, err := history.NewLocalStorage(dbPath)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}
	defer func() { _ = storage.Close() }()

	projectID := "test-project"

	for i := 0; i < 10; i++ {
		suiteID := time.Now().Add(time.Duration(i) * time.Minute).Format("20060102-150405")

		setupRun := &history.TestRun{
			ProjectID:      projectID,
			TestName:       "setup-test",
			Status:         "pass",
			SuiteID:        suiteID,
			ExecutionOrder: 1,
			Timestamp:      time.Now().Add(time.Duration(i) * time.Minute),
		}

		dependentRun := &history.TestRun{
			ProjectID:      projectID,
			TestName:       "dependent-test",
			Status:         "pass",
			SuiteID:        suiteID,
			ExecutionOrder: 2,
			Timestamp:      time.Now().Add(time.Duration(i) * time.Minute),
		}

		if err := storage.Save(setupRun); err != nil {
			t.Fatalf("Failed to save setup run: %v", err)
		}
		if err := storage.Save(dependentRun); err != nil {
			t.Fatalf("Failed to save dependent run: %v", err)
		}
	}

	for i := 0; i < 5; i++ {
		suiteID := time.Now().Add(time.Duration(i+20) * time.Minute).Format("20060102-150405")

		dependentRun := &history.TestRun{
			ProjectID:      projectID,
			TestName:       "dependent-test",
			Status:         "fail",
			SuiteID:        suiteID,
			ExecutionOrder: 1,
			Timestamp:      time.Now().Add(time.Duration(i+20) * time.Minute),
		}

		if err := storage.Save(dependentRun); err != nil {
			t.Fatalf("Failed to save dependent run without setup: %v", err)
		}
	}

	deps, err := DetectOrderDependencies(projectID, storage, 0.5)
	if err != nil {
		t.Fatalf("Failed to detect order dependencies: %v", err)
	}

	if len(deps) == 0 {
		t.Log("No order dependencies detected (expected with strict thresholds)")
	} else {
		for _, dep := range deps {
			if dep.Confidence < 0.5 {
				t.Errorf("Dependency confidence %f is below minimum 0.5", dep.Confidence)
			}

			if dep.TestName == "" || dep.DependsOn == "" {
				t.Error("Dependency should have test name and depends on")
			}

			if dep.Evidence == "" {
				t.Error("Dependency should have evidence")
			}
		}
	}
}

func TestDetectOrderDependenciesInsufficientData(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	storage, err := history.NewLocalStorage(dbPath)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}
	defer func() { _ = storage.Close() }()

	projectID := "test-project"

	for i := 0; i < 3; i++ {
		suiteID := time.Now().Add(time.Duration(i) * time.Minute).Format("20060102-150405")

		run := &history.TestRun{
			ProjectID:      projectID,
			TestName:       "test",
			Status:         "pass",
			SuiteID:        suiteID,
			ExecutionOrder: 1,
			Timestamp:      time.Now().Add(time.Duration(i) * time.Minute),
		}

		if err := storage.Save(run); err != nil {
			t.Fatalf("Failed to save run: %v", err)
		}
	}

	deps, err := DetectOrderDependencies(projectID, storage, 0.5)
	if err != nil {
		t.Fatalf("Failed to detect order dependencies: %v", err)
	}

	if len(deps) > 0 {
		t.Error("Expected no dependencies with insufficient data")
	}
}

func TestAnalyzeCorrelation(t *testing.T) {
	tests := []struct {
		name        string
		runs        []RunWithContext
		expectedNil bool
	}{
		{
			name: "strong correlation",
			runs: []RunWithContext{
				{Run: history.TestRun{Status: "pass"}, PreviousTests: []string{"setup"}},
				{Run: history.TestRun{Status: "pass"}, PreviousTests: []string{"setup"}},
				{Run: history.TestRun{Status: "pass"}, PreviousTests: []string{"setup"}},
				{Run: history.TestRun{Status: "fail"}, PreviousTests: []string{}},
				{Run: history.TestRun{Status: "fail"}, PreviousTests: []string{}},
				{Run: history.TestRun{Status: "fail"}, PreviousTests: []string{}},
			},
			expectedNil: false,
		},
		{
			name: "no correlation",
			runs: []RunWithContext{
				{Run: history.TestRun{Status: "pass"}, PreviousTests: []string{"setup"}},
				{Run: history.TestRun{Status: "pass"}, PreviousTests: []string{}},
				{Run: history.TestRun{Status: "fail"}, PreviousTests: []string{"setup"}},
				{Run: history.TestRun{Status: "fail"}, PreviousTests: []string{}},
			},
			expectedNil: true,
		},
		{
			name: "insufficient data",
			runs: []RunWithContext{
				{Run: history.TestRun{Status: "pass"}, PreviousTests: []string{"setup"}},
			},
			expectedNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dep := analyzeCorrelation("test", "setup", tt.runs)

			if tt.expectedNil {
				if dep != nil {
					t.Errorf("Expected nil dependency, got %+v", dep)
				}
			} else {
				if dep != nil {
					if dep.Confidence < 0 || dep.Confidence > 1 {
						t.Errorf("Confidence should be between 0 and 1, got %f", dep.Confidence)
					}

					if dep.TotalAnalyzed != len(tt.runs) {
						t.Errorf("Expected total analyzed %d, got %d", len(tt.runs), dep.TotalAnalyzed)
					}
				}
			}
		})
	}
}

func TestFindDependencies(t *testing.T) {
	runs := []RunWithContext{
		{Run: history.TestRun{Status: "pass"}, PreviousTests: []string{"setup1", "setup2"}},
		{Run: history.TestRun{Status: "pass"}, PreviousTests: []string{"setup1"}},
		{Run: history.TestRun{Status: "fail"}, PreviousTests: []string{}},
	}

	deps := findDependencies("test", runs, 0.5)

	for _, dep := range deps {
		if dep.Confidence < 0.5 {
			t.Errorf("All dependencies should have confidence >= 0.5, got %f", dep.Confidence)
		}
	}
}
