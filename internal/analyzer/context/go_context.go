package context

import (
	"strings"

	"whyflaky/internal/parser/go_parser"
	"whyflaky/internal/types"
)

type GoContextAnalyzer struct {
	testCase *types.TestCase
	parser   *go_parser.GoParser
	ast      *go_parser.GoAST
}

func NewGoContextAnalyzer(testCase *types.TestCase) (*GoContextAnalyzer, error) {
	parser := go_parser.NewGoParser()
	ast, err := parser.Parse([]byte(testCase.Code))
	if err != nil {
		return nil, err
	}

	return &GoContextAnalyzer{
		testCase: testCase,
		parser:   parser,
		ast:      ast,
	}, nil
}

type Context struct {
	MockedImports      map[string]bool
	LocalVars          map[string]bool
	HasSynchronization bool
	IsSetupTeardown    bool
	TestPatterns       []string
}

func (a *GoContextAnalyzer) AnalyzeContext() (*Context, error) {
	ctx := &Context{
		MockedImports: make(map[string]bool),
		LocalVars:     make(map[string]bool),
	}

	imports, err := a.ast.FindImports()
	if err == nil {
		ctx.MockedImports = a.detectMockedImports(imports)
	}

	ctx.HasSynchronization = a.hasSynchronization()
	ctx.TestPatterns = a.detectTestPatterns()

	return ctx, nil
}

func (a *GoContextAnalyzer) detectMockedImports(imports []string) map[string]bool {
	mocked := make(map[string]bool)

	code := a.testCase.Code

	for _, imp := range imports {
		isMocked := false

		if imp == "net/http/httptest" {
			mocked["http"] = true
			mocked["net/http"] = true
			isMocked = true
		}

		if strings.Contains(imp, "testify/mock") || strings.Contains(imp, "gomock") {
			isMocked = true
		}

		if strings.Contains(code, "mock") && strings.Contains(code, imp) {
			isMocked = true
		}

		if isMocked {
			mocked[imp] = true
		}
	}

	return mocked
}

func (a *GoContextAnalyzer) hasSynchronization() bool {
	code := a.testCase.Code

	hasSyncPrimitives := strings.Contains(code, "sync.WaitGroup") ||
		strings.Contains(code, "sync.Mutex") ||
		strings.Contains(code, "sync.RWMutex") ||
		strings.Contains(code, ".Wait()") ||
		strings.Contains(code, ".Lock()") ||
		strings.Contains(code, ".Unlock()")

	hasChannelSync := strings.Contains(code, "<-") &&
		(strings.Contains(code, "chan ") || strings.Contains(code, "make(chan"))

	hasContextSync := strings.Contains(code, "context.") &&
		(strings.Contains(code, "Done()") || strings.Contains(code, "WithTimeout"))

	return hasSyncPrimitives || hasChannelSync || hasContextSync
}

func (a *GoContextAnalyzer) detectTestPatterns() []string {
	var patterns []string
	code := a.testCase.Code

	if strings.Contains(code, "tests := []struct") || strings.Contains(code, "cases := []struct") {
		patterns = append(patterns, "table-driven")
	}

	if strings.Contains(code, "t.Run(") {
		patterns = append(patterns, "subtests")
	}

	if strings.Contains(code, "t.Parallel()") {
		patterns = append(patterns, "parallel")
	}

	if strings.Contains(code, "t.Cleanup(") || strings.Contains(code, "defer ") {
		patterns = append(patterns, "cleanup")
	}

	if strings.Contains(code, "setup(") || strings.Contains(code, "setUp(") ||
		strings.Contains(code, "teardown(") || strings.Contains(code, "tearDown(") {
		patterns = append(patterns, "fixtures")
	}

	return patterns
}

func (ctx *Context) IsMocked(packageName string) bool {
	return ctx.MockedImports[packageName]
}

func (ctx *Context) IsLocalVar(varName string) bool {
	return ctx.LocalVars[varName]
}

func (ctx *Context) ShouldSkipTimingCheck(line string) bool {
	if strings.Contains(line, "defer ") || strings.Contains(line, "t.Cleanup") {
		return true
	}

	if strings.Contains(line, "// test timeout") ||
		strings.Contains(line, "// timing test") ||
		strings.Contains(line, "TestTimeout") {
		return true
	}

	return false
}

func (ctx *Context) ShouldSkipRaceCheck(line string) bool {
	if ctx.HasSynchronization {
		return true
	}

	if strings.Contains(line, "// test race") ||
		strings.Contains(line, "// race detector") {
		return true
	}

	return false
}

func (ctx *Context) IsHTTPMocked() bool {
	return ctx.IsMocked("net/http/httptest") || ctx.IsMocked("http")
}

func (ctx *Context) HasTableDrivenTests() bool {
	for _, pattern := range ctx.TestPatterns {
		if pattern == "table-driven" {
			return true
		}
	}
	return false
}

func (ctx *Context) HasSubtests() bool {
	for _, pattern := range ctx.TestPatterns {
		if pattern == "subtests" {
			return true
		}
	}
	return false
}
