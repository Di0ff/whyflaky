package playwright_parser

import (
	"context"
	"fmt"
	"math"
	"os"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/typescript/tsx"
)

type PlaywrightParser struct {
	parser *sitter.Parser
}

func NewPlaywrightParser() *PlaywrightParser {
	parser := sitter.NewParser()
	parser.SetLanguage(tsx.GetLanguage())
	return &PlaywrightParser{
		parser: parser,
	}
}

func (p *PlaywrightParser) Parse(code []byte) (*PlaywrightAST, error) {
	tree, err := p.parser.ParseCtx(context.TODO(), nil, code)
	if err != nil {
		return nil, fmt.Errorf("failed to parse playwright code: %w", err)
	}
	if tree == nil {
		return nil, fmt.Errorf("parsing returned nil tree")
	}
	return &PlaywrightAST{root: tree.RootNode(), code: code}, nil
}

func (p *PlaywrightParser) ParseFile(path string) (*PlaywrightAST, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	return p.Parse(content)
}

type PlaywrightAST struct {
	root *sitter.Node
	code []byte
}

func (a *PlaywrightAST) RootNode() *sitter.Node {
	return a.root
}

func (a *PlaywrightAST) FindTestFunctions() ([]*TestFunction, error) {
	var tests []*TestFunction

	query, err := sitter.NewQuery([]byte(`
		(call_expression
			function: (identifier) @testFunc
			arguments: (arguments
				(string) @name
				(arrow_function
					body: (statement_block) @body)))
	`), tsx.GetLanguage())
	if err != nil {
		return nil, fmt.Errorf("failed to create query: %w", err)
	}
	defer query.Close()

	cursor := sitter.NewQueryCursor()
	defer cursor.Close()
	cursor.Exec(query, a.root)

	for {
		match, ok := cursor.NextMatch()
		if !ok {
			break
		}

		var funcName string
		var testName string
		var bodyNode *sitter.Node

		for _, capture := range match.Captures {
			switch query.CaptureNameForId(capture.Index) {
			case "testFunc":
				funcName = capture.Node.Content(a.code)
			case "name":
				testName = capture.Node.Content(a.code)
			case "body":
				bodyNode = capture.Node
			}
		}

		if (funcName == "test" || funcName == "it") && bodyNode != nil {
			testName = strings.Trim(testName, `"'`)
			tests = append(tests, &TestFunction{
				Name:       testName,
				Body:       bodyNode.Content(a.code),
				LineNumber: int(bodyNode.StartPoint().Row) + 1,
			})
		}
	}

	describeQuery, err := sitter.NewQuery([]byte(`
		(call_expression
			function: (identifier) @describeFunc
			arguments: (arguments
				(string) @describeName
				(arrow_function
					body: (statement_block) @body)))
	`), tsx.GetLanguage())
	if err != nil {
		return nil, fmt.Errorf("failed to create describe query: %w", err)
	}
	defer describeQuery.Close()

	cursor.Exec(describeQuery, a.root)

	for {
		match, ok := cursor.NextMatch()
		if !ok {
			break
		}

		var funcName string
		var describeName string
		var bodyNode *sitter.Node

		for _, capture := range match.Captures {
			switch query.CaptureNameForId(capture.Index) {
			case "describeFunc":
				funcName = capture.Node.Content(a.code)
			case "describeName":
				describeName = capture.Node.Content(a.code)
			case "body":
				bodyNode = capture.Node
			}
		}

		if funcName == "describe" && bodyNode != nil {
			nestedTests, err := a.findNestedTests(bodyNode, describeName)
			if err != nil {
				continue
			}
			tests = append(tests, nestedTests...)
		}
	}

	return tests, nil
}

func (a *PlaywrightAST) findNestedTests(node *sitter.Node, describeName string) ([]*TestFunction, error) {
	var tests []*TestFunction

	query, err := sitter.NewQuery([]byte(`
		(call_expression
			function: (identifier) @testFunc
			arguments: (arguments
				(string) @name
				(arrow_function
					body: (statement_block) @body)))
	`), tsx.GetLanguage())
	if err != nil {
		return nil, fmt.Errorf("failed to create nested query: %w", err)
	}
	defer query.Close()

	cursor := sitter.NewQueryCursor()
	defer cursor.Close()
	cursor.Exec(query, node)

	for {
		match, ok := cursor.NextMatch()
		if !ok {
			break
		}

		var funcName string
		var testName string
		var bodyNode *sitter.Node

		for _, capture := range match.Captures {
			switch query.CaptureNameForId(capture.Index) {
			case "testFunc":
				funcName = capture.Node.Content(a.code)
			case "name":
				testName = capture.Node.Content(a.code)
			case "body":
				bodyNode = capture.Node
			}
		}

		if (funcName == "test" || funcName == "it") && bodyNode != nil {
			testName = strings.Trim(testName, `"'`)
			fullName := testName
			if describeName != "" {
				fullName = describeName + " > " + testName
			}
			tests = append(tests, &TestFunction{
				Name:       fullName,
				Body:       bodyNode.Content(a.code),
				LineNumber: int(bodyNode.StartPoint().Row) + 1,
			})
		}
	}

	return tests, nil
}

func (a *PlaywrightAST) FindPageInteractions() ([]PageInteraction, error) {
	var interactions []PageInteraction

	patterns := []string{"click", "fill", "type", "check", "uncheck", "selectOption", "hover", "dblclick"}

	for _, pattern := range patterns {
		queryStr := `
			(call_expression
				function: (member_expression
					object: (identifier) @obj
					property: (property_identifier) @prop)
				arguments: (arguments) @args)
		`

		query, err := sitter.NewQuery([]byte(queryStr), tsx.GetLanguage())
		if err != nil {
			continue
		}

		cursor := sitter.NewQueryCursor()
		cursor.Exec(query, a.root)

		for {
			match, ok := cursor.NextMatch()
			if !ok {
				break
			}

			var objNode *sitter.Node
			var propNode *sitter.Node
			var argsNode *sitter.Node

			for _, capture := range match.Captures {
				switch query.CaptureNameForId(capture.Index) {
				case "obj":
					objNode = capture.Node
				case "prop":
					propNode = capture.Node
				case "args":
					argsNode = capture.Node
				}
			}

			if objNode != nil && propNode != nil {
				obj := objNode.Content(a.code)
				prop := propNode.Content(a.code)

				if obj == "page" && prop == pattern {
					interactions = append(interactions, PageInteraction{
						Method:     prop,
						Arguments:  argsNode.Content(a.code),
						LineNumber: int(propNode.StartPoint().Row) + 1,
					})
				}
			}
		}

		query.Close()
	}

	return interactions, nil
}

func (a *PlaywrightAST) FindWaitOperations() ([]WaitOperation, error) {
	var waits []WaitOperation

	patterns := []string{"waitForSelector", "waitForLoadState", "waitForNavigation", "waitForFunction", "waitForTimeout", "waitForResponse", "waitForRequest"}

	for _, pattern := range patterns {
		queryStr := `
			(call_expression
				function: (member_expression
					object: (identifier) @obj
					property: (property_identifier) @prop)
				arguments: (arguments) @args)
		`

		query, err := sitter.NewQuery([]byte(queryStr), tsx.GetLanguage())
		if err != nil {
			continue
		}

		cursor := sitter.NewQueryCursor()
		cursor.Exec(query, a.root)

		for {
			match, ok := cursor.NextMatch()
			if !ok {
				break
			}

			var objNode *sitter.Node
			var propNode *sitter.Node
			var argsNode *sitter.Node

			for _, capture := range match.Captures {
				switch query.CaptureNameForId(capture.Index) {
				case "obj":
					objNode = capture.Node
				case "prop":
					propNode = capture.Node
				case "args":
					argsNode = capture.Node
				}
			}

			if objNode != nil && propNode != nil {
				obj := objNode.Content(a.code)
				prop := propNode.Content(a.code)

				if obj == "page" && prop == pattern {
					waits = append(waits, WaitOperation{
						Method:     prop,
						Arguments:  argsNode.Content(a.code),
						LineNumber: int(propNode.StartPoint().Row) + 1,
					})
				}
			}
		}

		query.Close()
	}

	return waits, nil
}

func (a *PlaywrightAST) FindLocators() ([]LocatorInfo, error) {
	var locators []LocatorInfo

	query, err := sitter.NewQuery([]byte(`
		(call_expression
			function: (member_expression
				object: (identifier) @obj
				property: (property_identifier) @prop)
			arguments: (arguments (string) @selector))
	`), tsx.GetLanguage())
	if err != nil {
		return nil, fmt.Errorf("failed to create locator query: %w", err)
	}
	defer query.Close()

	cursor := sitter.NewQueryCursor()
	defer cursor.Close()
	cursor.Exec(query, a.root)

	for {
		match, ok := cursor.NextMatch()
		if !ok {
			break
		}

		var objNode *sitter.Node
		var propNode *sitter.Node
		var selectorNode *sitter.Node

		for _, capture := range match.Captures {
			switch query.CaptureNameForId(capture.Index) {
			case "obj":
				objNode = capture.Node
			case "prop":
				propNode = capture.Node
			case "selector":
				selectorNode = capture.Node
			}
		}

		if objNode != nil && propNode != nil {
			obj := objNode.Content(a.code)
			prop := propNode.Content(a.code)

			if obj == "page" && (prop == "locator" || prop == "$" || prop == "$$") {
				selector := strings.Trim(selectorNode.Content(a.code), `"'`)
				locators = append(locators, LocatorInfo{
					Method:     prop,
					Selector:   selector,
					LineNumber: int(propNode.StartPoint().Row) + 1,
				})
			}
		}
	}

	return locators, nil
}

func (a *PlaywrightAST) FindNetworkRequests() ([]NetworkRequest, error) {
	var requests []NetworkRequest

	query, err := sitter.NewQuery([]byte(`
		(call_expression
			function: (member_expression
				object: (identifier) @obj
				property: (property_identifier) @prop)
			arguments: (arguments (string) @url))
	`), tsx.GetLanguage())
	if err != nil {
		return nil, fmt.Errorf("failed to create network query: %w", err)
	}
	defer query.Close()

	cursor := sitter.NewQueryCursor()
	defer cursor.Close()
	cursor.Exec(query, a.root)

	for {
		match, ok := cursor.NextMatch()
		if !ok {
			break
		}

		var objNode *sitter.Node
		var propNode *sitter.Node
		var urlNode *sitter.Node

		for _, capture := range match.Captures {
			switch query.CaptureNameForId(capture.Index) {
			case "obj":
				objNode = capture.Node
			case "prop":
				propNode = capture.Node
			case "url":
				urlNode = capture.Node
			}
		}

		if objNode != nil && propNode != nil {
			obj := objNode.Content(a.code)
			prop := propNode.Content(a.code)

			if obj == "page" && (prop == "goto" || prop == "route") {
				url := strings.Trim(urlNode.Content(a.code), `"'`)
				requests = append(requests, NetworkRequest{
					Method:     prop,
					URL:        url,
					LineNumber: int(propNode.StartPoint().Row) + 1,
				})
			}
		}
	}

	fetchQuery, err := sitter.NewQuery([]byte(`
		(await_expression
			(call_expression
				function: (identifier) @fetchFunc
				arguments: (arguments (string) @url)))
	`), tsx.GetLanguage())
	if err != nil {
		return nil, fmt.Errorf("failed to create fetch query: %w", err)
	}
	defer fetchQuery.Close()

	cursor.Exec(fetchQuery, a.root)

	for {
		match, ok := cursor.NextMatch()
		if !ok {
			break
		}

		var fetchNode *sitter.Node
		var urlNode *sitter.Node

		for _, capture := range match.Captures {
			switch fetchQuery.CaptureNameForId(capture.Index) {
			case "fetchFunc":
				fetchNode = capture.Node
			case "url":
				urlNode = capture.Node
			}
		}

		if fetchNode != nil {
			funcName := fetchNode.Content(a.code)
			if funcName == "fetch" {
				url := strings.Trim(urlNode.Content(a.code), `"'`)
				requests = append(requests, NetworkRequest{
					Method:     "fetch",
					URL:        url,
					LineNumber: int(fetchNode.StartPoint().Row) + 1,
				})
			}
		}
	}

	return requests, nil
}

func (a *PlaywrightAST) FindSelectors() ([]SelectorInfo, error) {
	var selectors []SelectorInfo

	locators, err := a.FindLocators()
	if err != nil {
		return nil, err
	}

	for _, loc := range locators {
		selectors = append(selectors, SelectorInfo{
			Selector:   loc.Selector,
			Method:     loc.Method,
			LineNumber: loc.LineNumber,
			Type:       a.classifySelector(loc.Selector),
		})
	}

	return selectors, nil
}

func (a *PlaywrightAST) classifySelector(selector string) string {
	if strings.HasPrefix(selector, "[data-testid=") || strings.Contains(selector, "data-testid") {
		return "testid"
	}
	if strings.HasPrefix(selector, "[role=") || strings.HasPrefix(selector, "role=") {
		return "role"
	}
	if strings.HasPrefix(selector, "#") {
		return "id"
	}
	if strings.HasPrefix(selector, ".") {
		return "class"
	}
	if strings.Contains(selector, ":nth-child") || strings.Contains(selector, ":first-child") || strings.Contains(selector, ":last-child") {
		return "positional"
	}
	if strings.HasPrefix(selector, "//") {
		return "xpath"
	}
	if strings.HasPrefix(selector, "text=") {
		return "text"
	}
	return "css"
}

func (a *PlaywrightAST) FindAsyncOperations() ([]AsyncOperation, error) {
	var ops []AsyncOperation

	query, err := sitter.NewQuery([]byte(`
		(await_expression
			(call_expression) @call)
	`), tsx.GetLanguage())
	if err != nil {
		return nil, fmt.Errorf("failed to create async query: %w", err)
	}
	defer query.Close()

	cursor := sitter.NewQueryCursor()
	defer cursor.Close()
	cursor.Exec(query, a.root)

	for {
		match, ok := cursor.NextMatch()
		if !ok {
			break
		}

		for _, capture := range match.Captures {
			if query.CaptureNameForId(capture.Index) == "call" {
				ops = append(ops, AsyncOperation{
					Call:       capture.Node.Content(a.code),
					LineNumber: int(capture.Node.StartPoint().Row) + 1,
				})
			}
		}
	}

	return ops, nil
}

func (a *PlaywrightAST) GetCode() string {
	return string(a.code)
}

type TestFunction struct {
	Name       string
	Body       string
	LineNumber int
}

func (t *TestFunction) GetBody() string {
	return t.Body
}

func (t *TestFunction) GetLineNumber() uint32 {
	if t.LineNumber < 0 || t.LineNumber > math.MaxUint32 {
		return 0
	}
	return uint32(t.LineNumber)
}

type PageInteraction struct {
	Method     string
	Arguments  string
	LineNumber int
}

type WaitOperation struct {
	Method     string
	Arguments  string
	LineNumber int
}

type LocatorInfo struct {
	Method     string
	Selector   string
	LineNumber int
}

type NetworkRequest struct {
	Method     string
	URL        string
	LineNumber int
}

type SelectorInfo struct {
	Selector   string
	Method     string
	LineNumber int
	Type       string
}

type AsyncOperation struct {
	Call       string
	LineNumber int
}
