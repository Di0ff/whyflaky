package analysis

import (
	"fmt"
	"time"

	"whyflaky/pkg/history"
)

type CostEstimate struct {
	TestName      string  `json:"test_name"`
	MonthlyReruns int     `json:"monthly_reruns"`
	AvgDuration   int     `json:"avg_duration_min"`
	CIHoursWasted float64 `json:"ci_hours_wasted"`
	EstimatedCost float64 `json:"estimated_cost"`
	CostPerMonth  float64 `json:"cost_per_month"`
	YearlyCost    float64 `json:"yearly_cost"`
}

type ProjectCostEstimate struct {
	TotalTests       int             `json:"total_tests"`
	TestEstimates    []CostEstimate  `json:"test_estimates"`
	TotalMonthlyCost float64         `json:"total_monthly_cost"`
	TotalYearlyCost  float64         `json:"total_yearly_cost"`
	WhyFlakyCost     float64         `json:"whyflaky_cost"`
	Savings          float64         `json:"savings"`
	ROI              float64         `json:"roi"`
}

const (
	DefaultCIPerMin = 0.008
)

func CalculateCost(runs []history.TestRun, ciCostPerMinute float64) *CostEstimate {
	if len(runs) == 0 {
		return nil
	}

	if ciCostPerMinute == 0 {
		ciCostPerMinute = DefaultCIPerMin
	}

	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	var recentRuns []history.TestRun
	for _, run := range runs {
		if run.Timestamp.After(thirtyDaysAgo) {
			recentRuns = append(recentRuns, run)
		}
	}

	if len(recentRuns) == 0 {
		return nil
	}

	failures := 0
	totalDuration := 0

	for _, run := range recentRuns {
		if run.Status == "fail" {
			failures++
			totalDuration += run.DurationMs
		}
	}

	if failures == 0 {
		return nil
	}

	avgDuration := totalDuration / failures / 60000
	ciHoursWasted := float64(totalDuration) / 3600000.0
	cost := float64(totalDuration) / 60000.0 * ciCostPerMinute
	yearlyCost := cost * 12

	return &CostEstimate{
		TestName:      runs[0].TestName,
		MonthlyReruns: failures,
		AvgDuration:   avgDuration,
		CIHoursWasted: ciHoursWasted,
		EstimatedCost: cost,
		CostPerMonth:  cost,
		YearlyCost:    yearlyCost,
	}
}

func CalculateProjectCost(projectID string, storage *history.LocalStorage, ciCostPerMinute float64) (*ProjectCostEstimate, error) {
	if ciCostPerMinute == 0 {
		ciCostPerMinute = DefaultCIPerMin
	}

	testNames, err := storage.GetAllTestNames(projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get test names: %w", err)
	}

	var testEstimates []CostEstimate
	totalMonthlyCost := 0.0

	for _, testName := range testNames {
		runs, err := storage.GetRuns(projectID, testName, 100)
		if err != nil {
			continue
		}

		estimate := CalculateCost(runs, ciCostPerMinute)
		if estimate != nil && estimate.CostPerMonth > 0 {
			testEstimates = append(testEstimates, *estimate)
			totalMonthlyCost += estimate.CostPerMonth
		}
	}

	return &ProjectCostEstimate{
		TotalTests:       len(testEstimates),
		TestEstimates:    testEstimates,
		TotalMonthlyCost: totalMonthlyCost,
		TotalYearlyCost:  totalMonthlyCost * 12,
		WhyFlakyCost:     0,
		Savings:          totalMonthlyCost,
		ROI:              0,
	}, nil
}
