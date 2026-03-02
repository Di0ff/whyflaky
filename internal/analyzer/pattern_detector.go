package analyzer

import (
	"sort"

	"whyflaky/internal/config"
	"whyflaky/internal/types"
)

type PatternDetector interface {
	Detect(code string, testCase *types.TestCase) ([]types.Pattern, error)
	Name() string
	Enabled() bool
}

type PatternDetectorManager struct {
	detectors []PatternDetector
	config    *config.Config
}

func NewPatternDetectorManager(cfg *config.Config) *PatternDetectorManager {
	manager := &PatternDetectorManager{
		config:    cfg,
		detectors: make([]PatternDetector, 0),
	}

	if cfg.Patterns.Timing.Enabled {
		manager.AddDetector(NewTimingDetector(cfg.Patterns.Timing.MinConfidence))
	}

	if cfg.Patterns.Race.Enabled {
		manager.AddDetector(NewRaceDetector(cfg.Patterns.Race.MinConfidence))
	}

	if cfg.Patterns.Network.Enabled {
		manager.AddDetector(NewNetworkDetector(cfg.Patterns.Network.MinConfidence))
	}

	if cfg.Patterns.Random.Enabled {
		manager.AddDetector(NewRandomDetector(cfg.Patterns.Random.MinConfidence))
	}

	manager.AddDetector(NewPythonTimingDetector())
	manager.AddDetector(NewPythonRandomDetector())
	manager.AddDetector(NewPythonNetworkDetector())

	manager.AddDetector(NewGoTimingDetector())
	manager.AddDetector(NewGoTimingDetectorAST(cfg.Patterns.Timing.MinConfidence))
	manager.AddDetector(NewGoRaceDetector())
	manager.AddDetector(NewGoNetworkDetector())
	manager.AddDetector(NewGoRandomDetector())

	manager.AddDetector(NewPlaywrightTimingDetector())
	manager.AddDetector(NewPlaywrightTimingDetectorAST(cfg.Patterns.Timing.MinConfidence))
	manager.AddDetector(NewPlaywrightSelectorDetector())
	manager.AddDetector(NewPlaywrightNetworkDetector())
	manager.AddDetector(NewPlaywrightRaceDetector())

	return manager
}

func (m *PatternDetectorManager) AddDetector(detector PatternDetector) {
	m.detectors = append(m.detectors, detector)
}

func (m *PatternDetectorManager) DetectAll(testCase *types.TestCase) ([]types.Pattern, error) {
	var allPatterns []types.Pattern

	for _, detector := range m.detectors {
		if !detector.Enabled() {
			continue
		}

		patterns, err := detector.Detect(testCase.Code, testCase)
		if err != nil {
			continue
		}

		allPatterns = append(allPatterns, patterns...)
	}

	sort.Slice(allPatterns, func(i, j int) bool {
		return allPatterns[i].Confidence > allPatterns[j].Confidence
	})

	return allPatterns, nil
}

func (m *PatternDetectorManager) GetEnabledDetectors() []string {
	var names []string
	for _, detector := range m.detectors {
		if detector.Enabled() {
			names = append(names, detector.Name())
		}
	}
	return names
}
