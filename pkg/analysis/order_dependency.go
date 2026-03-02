package analysis

import (
	"fmt"
	"math"
	"slices"
	"sort"

	"whyflaky/pkg/history"
)

type OrderDependency struct {
	TestName      string  `json:"test_name"`
	DependsOn     string  `json:"depends_on"`
	Confidence    float64 `json:"confidence"`
	Evidence      string  `json:"evidence"`
	FailWithout   int     `json:"fail_without"`
	PassWith      int     `json:"pass_with"`
	TotalAnalyzed int     `json:"total_analyzed"`
}

func DetectOrderDependencies(projectID string, storage *history.LocalStorage, minConfidence float64) ([]OrderDependency, error) {
	suiteIDs, err := storage.GetAllSuiteIDs(projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get suite IDs: %w", err)
	}

	if len(suiteIDs) < 5 {
		return nil, nil
	}

	type SuiteData struct {
		SuiteID string
		Runs    []history.TestRun
	}

	var allSuites []SuiteData
	for _, suiteID := range suiteIDs {
		runs, err := storage.GetSuiteRuns(projectID, suiteID)
		if err != nil {
			continue
		}
		if len(runs) > 0 {
			allSuites = append(allSuites, SuiteData{
				SuiteID: suiteID,
				Runs:    runs,
			})
		}
	}

	if len(allSuites) < 5 {
		return nil, nil
	}

	testGroups := make(map[string][]RunWithContext)
	for _, suite := range allSuites {
		for i, run := range suite.Runs {
			var previousTests []string
			for j := 0; j < i; j++ {
				previousTests = append(previousTests, suite.Runs[j].TestName)
			}

			testGroups[run.TestName] = append(testGroups[run.TestName], RunWithContext{
				Run:           run,
				PreviousTests: previousTests,
				SuiteID:       suite.SuiteID,
			})
		}
	}

	var dependencies []OrderDependency

	for testName, runs := range testGroups {
		if len(runs) < 5 {
			continue
		}

		deps := findDependencies(testName, runs, minConfidence)
		dependencies = append(dependencies, deps...)
	}

	sort.Slice(dependencies, func(i, j int) bool {
		return dependencies[i].Confidence > dependencies[j].Confidence
	})

	return dependencies, nil
}

type RunWithContext struct {
	Run           history.TestRun
	PreviousTests []string
	SuiteID       string
}

func findDependencies(testName string, runs []RunWithContext, minConfidence float64) []OrderDependency {
	potentialDeps := make(map[string]bool)
	for _, run := range runs {
		for _, prevTest := range run.PreviousTests {
			potentialDeps[prevTest] = true
		}
	}

	var dependencies []OrderDependency

	for depTest := range potentialDeps {
		dep := analyzeCorrelation(testName, depTest, runs)
		if dep != nil && dep.Confidence >= minConfidence {
			dependencies = append(dependencies, *dep)
		}
	}

	return dependencies
}

func analyzeCorrelation(testName, potentialDep string, runs []RunWithContext) *OrderDependency {
	var withDep, withoutDep int
	var failsWithDep, failsWithoutDep int
	var passWithDep, passWithoutDep int

	for _, run := range runs {
		hasDep := slices.Contains(run.PreviousTests, potentialDep)

		if hasDep {
			withDep++
			if run.Run.Status == "fail" {
				failsWithDep++
			} else if run.Run.Status == "pass" {
				passWithDep++
			}
		} else {
			withoutDep++
			if run.Run.Status == "fail" {
				failsWithoutDep++
			} else if run.Run.Status == "pass" {
				passWithoutDep++
			}
		}
	}

	if withDep == 0 || withoutDep == 0 {
		return nil
	}

	failRateWith := float64(failsWithDep) / float64(withDep)
	failRateWithout := float64(failsWithoutDep) / float64(withoutDep)

	if failRateWithout < 0.3 || failRateWith > 0.3 {
		return nil
	}

	difference := failRateWithout - failRateWith
	if difference < 0.2 {
		return nil
	}

	sampleSizeConfidence := math.Min(float64(withDep+withoutDep)/20.0, 1.0)
	differenceConfidence := math.Min(difference*2.0, 1.0)
	confidence := (sampleSizeConfidence + differenceConfidence) / 2.0

	evidence := fmt.Sprintf(
		"Fails %d/%d times (%.0f%%) without '%s', but only %d/%d times (%.0f%%) when it runs first",
		failsWithoutDep, withoutDep, failRateWithout*100,
		potentialDep,
		failsWithDep, withDep, failRateWith*100,
	)

	return &OrderDependency{
		TestName:      testName,
		DependsOn:     potentialDep,
		Confidence:    confidence,
		Evidence:      evidence,
		FailWithout:   failsWithoutDep,
		PassWith:      passWithDep,
		TotalAnalyzed: len(runs),
	}
}
