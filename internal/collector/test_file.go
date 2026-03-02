package collector

import (
	"whyflaky/internal/collector/parsers"
)

func NewJestParser() TestParser {
	return parsers.NewJestParser()
}

func NewPytestParser() TestParser {
	return parsers.NewPytestParser()
}

func NewGoParser() TestParser {
	return parsers.NewGoParser()
}

func NewPlaywrightParser() TestParser {
	return parsers.NewPlaywrightParser()
}
