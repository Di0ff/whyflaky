package patterns

import (
	"strings"

	"whyflaky/internal/parser/playwright_parser"
	"whyflaky/internal/types"
)

type PlaywrightContext struct {
	testCase           *types.TestCase
	parser             *playwright_parser.PlaywrightParser
	ast                *playwright_parser.PlaywrightAST
	Interactions       []playwright_parser.PageInteraction
	Waits              []playwright_parser.WaitOperation
	Locators           []playwright_parser.LocatorInfo
	NetworkRequests    []playwright_parser.NetworkRequest
	Selectors          []playwright_parser.SelectorInfo
	AsyncOperations    []playwright_parser.AsyncOperation
	HasBrowserFixture  bool
	HasContextFixture  bool
	HasRoute           bool
	HasWaitFor         bool
	HasMocking         bool
}

func BuildPlaywrightContext(code string, testCase *types.TestCase) (*PlaywrightContext, error) {
	parser := playwright_parser.NewPlaywrightParser()
	ast, err := parser.Parse([]byte(code))
	if err != nil {
		return nil, err
	}

	ctx := &PlaywrightContext{
		testCase: testCase,
		parser:   parser,
		ast:      ast,
	}

	ctx.Interactions, _ = ast.FindPageInteractions()
	ctx.Waits, _ = ast.FindWaitOperations()
	ctx.Locators, _ = ast.FindLocators()
	ctx.NetworkRequests, _ = ast.FindNetworkRequests()
	ctx.Selectors, _ = ast.FindSelectors()
	ctx.AsyncOperations, _ = ast.FindAsyncOperations()

	for _, wait := range ctx.Waits {
		if wait.Method != "waitForTimeout" {
			ctx.HasWaitFor = true
			break
		}
	}

	for _, req := range ctx.NetworkRequests {
		if req.Method == "route" {
			ctx.HasRoute = true
			break
		}
	}

	ctx.HasBrowserFixture = strings.Contains(code, "browser")
	ctx.HasContextFixture = strings.Contains(code, "context")
	ctx.HasMocking = strings.Contains(code, "mock") || strings.Contains(code, "route")

	return ctx, nil
}

func (c *PlaywrightContext) IsUsingBestPractices() bool {
	hasGoodWait := false
	for _, wait := range c.Waits {
		if wait.Method == "waitForSelector" || wait.Method == "waitForLoadState" {
			hasGoodWait = true
			break
		}
	}

	hasGoodSelectors := false
	for _, sel := range c.Selectors {
		if sel.Type == "testid" || sel.Type == "role" {
			hasGoodSelectors = true
			break
		}
	}

	return hasGoodWait && hasGoodSelectors
}

func (c *PlaywrightContext) GetTestComplexity() string {
	interactionCount := len(c.Interactions)
	waitCount := len(c.Waits)
	networkCount := len(c.NetworkRequests)

	score := interactionCount + networkCount*2

	if score < 5 {
		return "low"
	} else if score < 15 {
		return "medium"
	}

	if waitCount < interactionCount/3 {
		return "high"
	}

	return "medium"
}

func (c *PlaywrightContext) GetSelectorQuality() string {
	if len(c.Selectors) == 0 {
		return "good"
	}

	goodCount := 0
	badCount := 0

	for _, sel := range c.Selectors {
		if sel.Type == "testid" || sel.Type == "role" {
			goodCount++
		} else if sel.Type == "positional" || sel.Type == "xpath" {
			badCount++
		}
	}

	if badCount > goodCount {
		return "needs-improvement"
	}

	if goodCount > 0 && badCount == 0 {
		return "good"
	}

	return "acceptable"
}

func (c *PlaywrightContext) HasInteractionWithoutWait() bool {
	if len(c.Interactions) == 0 {
		return false
	}

	interactionLines := make(map[int]bool)
	for _, interaction := range c.Interactions {
		interactionLines[interaction.LineNumber] = true
	}

	waitLines := make(map[int]bool)
	for _, wait := range c.Waits {
		waitLines[wait.LineNumber] = true
	}

	for line := range interactionLines {
		hasWaitBefore := false
		for waitLine := range waitLines {
			if waitLine < line {
				hasWaitBefore = true
				break
			}
		}
		if !hasWaitBefore {
			return true
		}
	}

	return false
}

func (c *PlaywrightContext) ShouldUseMocking(code string) bool {
	hasNetworkCall := len(c.NetworkRequests) > 0
	hasRealURL := false

	for _, req := range c.NetworkRequests {
		if req.URL != "" && !strings.Contains(req.URL, "localhost") && !strings.Contains(req.URL, "127.0.0.1") {
			hasRealURL = true
			break
		}
	}

	return hasNetworkCall && hasRealURL && !c.HasMocking
}

func (c *PlaywrightContext) GetMissingWaits() []int {
	var missing []int

	interactionLines := make(map[int]int)
	for _, interaction := range c.Interactions {
		interactionLines[interaction.LineNumber] = interaction.LineNumber
	}

	waitLines := make(map[int]bool)
	for _, wait := range c.Waits {
		waitLines[wait.LineNumber] = true
	}

	for line := range interactionLines {
		hasWaitNearby := false
		for waitLine := range waitLines {
			diff := waitLine - line
			if diff > 0 && diff <= 3 {
				hasWaitNearby = true
				break
			}
		}
		if !hasWaitNearby {
			missing = append(missing, line)
		}
	}

	return missing
}

func (c *PlaywrightContext) GetFragileSelectors() []playwright_parser.SelectorInfo {
	var fragile []playwright_parser.SelectorInfo

	for _, sel := range c.Selectors {
		if sel.Type == "positional" || sel.Type == "xpath" {
			fragile = append(fragile, sel)
		}
	}

	return fragile
}

func (c *PlaywrightContext) HasUnmockedAPICalls() bool {
	if !c.HasRoute && !c.HasMocking {
		for _, req := range c.NetworkRequests {
			if req.Method == "goto" && req.URL != "" {
				if !strings.Contains(req.URL, "localhost") && !strings.Contains(req.URL, "127.0.0.1") {
					return true
				}
			}
		}
	}
	return false
}

func (c *PlaywrightContext) GetAPICallLines() []int {
	var lines []int

	for _, req := range c.NetworkRequests {
		if req.Method == "goto" && req.URL != "" {
			if !strings.Contains(req.URL, "localhost") && !strings.Contains(req.URL, "127.0.0.1") {
				lines = append(lines, req.LineNumber)
			}
		}
	}

	return lines
}
