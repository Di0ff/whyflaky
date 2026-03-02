package analysis

import (
	"path/filepath"
	"testing"
	"time"

	"whyflaky/pkg/history"
)

func TestCalculateCost(t *testing.T) {
	tests := []struct {
		name            string
		runs            []history.TestRun
		ciCostPerMinute float64
		wantNil         bool
	}{
		{
			name: "failures in last 30 days",
			runs: []history.TestRun{
				{TestName: "test1", Status: "fail", DurationMs: 120000, Timestamp: time.Now()},
				{TestName: "test1", Status: "fail", DurationMs: 180000, Timestamp: time.Now().AddDate(0, 0, -5)},
				{TestName: "test1", Status: "pass", DurationMs: 100000, Timestamp: time.Now().AddDate(0, 0, -10)},
			},
			ciCostPerMinute: 0.008,
			wantNil:         false,
		},
		{
			name: "no failures",
			runs: []history.TestRun{
				{TestName: "test1", Status: "pass", DurationMs: 100000, Timestamp: time.Now()},
				{TestName: "test1", Status: "pass", DurationMs: 110000, Timestamp: time.Now()},
			},
			ciCostPerMinute: 0.008,
			wantNil:         true,
		},
		{
			name:            "empty runs",
			runs:            []history.TestRun{},
			ciCostPerMinute: 0.008,
			wantNil:         true,
		},
		{
			name: "all runs older than 30 days",
			runs: []history.TestRun{
				{TestName: "test1", Status: "fail", DurationMs: 120000, Timestamp: time.Now().AddDate(0, 0, -40)},
			},
			ciCostPerMinute: 0.008,
			wantNil:         true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cost := CalculateCost(tt.runs, tt.ciCostPerMinute)

			if tt.wantNil {
				if cost != nil {
					t.Errorf("Expected nil cost, got %+v", cost)
				}
				return
			}

			if cost == nil {
				t.Fatal("Expected non-nil cost")
			}

			if cost.CostPerMonth < 0 {
				t.Errorf("CostPerMonth should be non-negative, got %f", cost.CostPerMonth)
			}

			if cost.MonthlyReruns < 0 {
				t.Errorf("MonthlyReruns should be non-negative, got %d", cost.MonthlyReruns)
			}

			if cost.CIHoursWasted < 0 {
				t.Errorf("CIHoursWasted should be non-negative, got %f", cost.CIHoursWasted)
			}

			if cost.YearlyCost != cost.CostPerMonth*12 {
				t.Errorf("YearlyCost should be CostPerMonth * 12")
			}
		})
	}
}

func TestCalculateCostDefaultCIRate(t *testing.T) {
	runs := []history.TestRun{
		{TestName: "test1", Status: "fail", DurationMs: 60000, Timestamp: time.Now()},
	}

	cost := CalculateCost(runs, 0)

	if cost == nil {
		t.Fatal("Expected non-nil cost")
	}

	expectedCost := 1.0 * DefaultCIPerMin
	if cost.CostPerMonth != expectedCost {
		t.Errorf("Expected cost %f with default CI rate, got %f", expectedCost, cost.CostPerMonth)
	}
}

func TestCalculateProjectCost(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	storage, err := history.NewLocalStorage(dbPath)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}
	defer func() { _ = storage.Close() }()

	projectID := "test-project"

	runs := []history.TestRun{
		{ProjectID: projectID, TestName: "test1", Status: "fail", DurationMs: 60000, Timestamp: time.Now()},
		{ProjectID: projectID, TestName: "test1", Status: "fail", DurationMs: 60000, Timestamp: time.Now()},
		{ProjectID: projectID, TestName: "test2", Status: "fail", DurationMs: 120000, Timestamp: time.Now()},
	}

	for i := range runs {
		if err := storage.Save(&runs[i]); err != nil {
			t.Fatalf("Failed to save run: %v", err)
		}
	}

	projectCost, err := CalculateProjectCost(projectID, storage, 0.008)
	if err != nil {
		t.Fatalf("Failed to calculate project cost: %v", err)
	}

	if projectCost.TotalTests == 0 {
		t.Error("Expected at least one test with failures")
	}

	if projectCost.TotalMonthlyCost <= 0 {
		t.Error("Expected positive total monthly cost")
	}

	if projectCost.TotalYearlyCost != projectCost.TotalMonthlyCost*12 {
		t.Error("Yearly cost should be monthly cost * 12")
	}

	if projectCost.WhyFlakyCost != 0 {
		t.Errorf("Expected WhyFlaky cost 0 (free), got %f", projectCost.WhyFlakyCost)
	}

	if projectCost.Savings != projectCost.TotalMonthlyCost {
		t.Error("Savings should equal total monthly cost (free tool)")
	}
}

func TestCalculateProjectCostNoFailures(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	storage, err := history.NewLocalStorage(dbPath)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}
	defer func() { _ = storage.Close() }()

	projectID := "test-project"

	runs := []history.TestRun{
		{ProjectID: projectID, TestName: "test1", Status: "pass", DurationMs: 60000, Timestamp: time.Now()},
	}

	for i := range runs {
		if err := storage.Save(&runs[i]); err != nil {
			t.Fatalf("Failed to save run: %v", err)
		}
	}

	projectCost, err := CalculateProjectCost(projectID, storage, 0.008)
	if err != nil {
		t.Fatalf("Failed to calculate project cost: %v", err)
	}

	if projectCost.TotalTests != 0 {
		t.Error("Expected no tests with failures")
	}

	if projectCost.TotalMonthlyCost != 0 {
		t.Error("Expected zero monthly cost for passing tests")
	}
}
