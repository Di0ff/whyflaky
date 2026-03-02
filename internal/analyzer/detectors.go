package analyzer

import (
	"whyflaky/internal/analyzer/patterns"
)

func NewTimingDetector(minConfidence float64) PatternDetector {
	return patterns.NewTimingDetector(minConfidence)
}

func NewRaceDetector(minConfidence float64) PatternDetector {
	return patterns.NewRaceDetector(minConfidence)
}

func NewNetworkDetector(minConfidence float64) PatternDetector {
	return patterns.NewNetworkDetector(minConfidence)
}

func NewRandomDetector(minConfidence float64) PatternDetector {
	return patterns.NewRandomDetector(minConfidence)
}

func NewPythonTimingDetector() PatternDetector {
	return patterns.NewPythonTimingDetector()
}

func NewPythonRandomDetector() PatternDetector {
	return patterns.NewPythonRandomDetector()
}

func NewPythonNetworkDetector() PatternDetector {
	return patterns.NewPythonNetworkDetector()
}

func NewGoTimingDetector() PatternDetector {
	return patterns.NewGoTimingDetector()
}

func NewGoTimingDetectorAST(minConfidence float64) PatternDetector {
	return patterns.NewGoTimingDetectorAST(minConfidence)
}

func NewGoRaceDetector() PatternDetector {
	return patterns.NewGoRaceDetector()
}

func NewGoNetworkDetector() PatternDetector {
	return patterns.NewGoNetworkDetector()
}

func NewGoRandomDetector() PatternDetector {
	return patterns.NewGoRandomDetector()
}

func NewPlaywrightTimingDetector() PatternDetector {
	return patterns.NewPlaywrightTimingDetector()
}

func NewPlaywrightTimingDetectorAST(minConfidence float64) PatternDetector {
	return patterns.NewPlaywrightTimingDetectorAST(minConfidence)
}

func NewPlaywrightSelectorDetector() PatternDetector {
	return patterns.NewPlaywrightSelectorDetector()
}

func NewPlaywrightNetworkDetector() PatternDetector {
	return patterns.NewPlaywrightNetworkDetector()
}

func NewPlaywrightRaceDetector() PatternDetector {
	return patterns.NewPlaywrightRaceDetector()
}
