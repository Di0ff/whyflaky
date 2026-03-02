package go_parser

import (
	"context"
	"fmt"
	"math"
	"os"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
)

type GoParser struct {
	parser *sitter.Parser
}

func NewGoParser() *GoParser {
	parser := sitter.NewParser()
	parser.SetLanguage(golang.GetLanguage())
	return &GoParser{
		parser: parser,
	}
}

func (p *GoParser) Parse(code []byte) (*GoAST, error) {
	tree, err := p.parser.ParseCtx(context.TODO(), nil, code)
	if err != nil {
		return nil, fmt.Errorf("failed to parse go code: %w", err)
	}
	if tree == nil {
		return nil, fmt.Errorf("parsing returned nil tree")
	}
	return &GoAST{root: tree.RootNode(), code: code}, nil
}

func (p *GoParser) ParseFile(path string) (*GoAST, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	return p.Parse(content)
}

type GoAST struct {
	root *sitter.Node
	code []byte
}

func (a *GoAST) RootNode() *sitter.Node {
	return a.root
}

func (a *GoAST) FindTestFunctions() ([]*TestFunction, error) {
	var tests []*TestFunction

	code := string(a.code)
	lines := strings.Split(code, "\n")

	inFunction := false
	var currentFunc *TestFunction
	braceCount := 0

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "func Test") && strings.Contains(trimmed, "*testing.T") {
			parts := strings.Fields(trimmed)
			if len(parts) >= 2 {
				funcName := parts[1]
				if idx := strings.Index(funcName, "("); idx > 0 {
					funcName = funcName[:idx]
				}
				currentFunc = &TestFunction{
					Name:       funcName,
					LineNumber: i + 1,
					StartByte:  0,
					EndByte:    0,
				}
				inFunction = true
				braceCount = 0
			}
		}

		if inFunction {
			braceCount += strings.Count(line, "{")
			braceCount -= strings.Count(line, "}")

			if currentFunc != nil {
				if currentFunc.Body == "" {
					currentFunc.Body = line
				} else {
					currentFunc.Body += "\n" + line
				}
			}

			if braceCount == 0 && strings.Contains(line, "}") {
				tests = append(tests, currentFunc)
				inFunction = false
				currentFunc = nil
			}
		}
	}

	return tests, nil
}

func (a *GoAST) FindImports() ([]string, error) {
	var imports []string

	code := string(a.code)
	lines := strings.Split(code, "\n")

	inImportBlock := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "import ") || strings.HasPrefix(trimmed, "import(") {
			inImportBlock = true
			if strings.Contains(trimmed, "\"") {
				parts := strings.Split(trimmed, "\"")
				if len(parts) >= 2 {
					imports = append(imports, parts[1])
				}
			}
			if strings.Contains(trimmed, ")") {
				inImportBlock = false
			}
			continue
		}

		if inImportBlock {
			if strings.HasPrefix(trimmed, ")") {
				inImportBlock = false
				continue
			}
			if strings.Contains(trimmed, "\"") {
				parts := strings.Split(trimmed, "\"")
				if len(parts) >= 2 {
					imports = append(imports, parts[1])
				}
			}
		}
	}

	return imports, nil
}

func (a *GoAST) FindFunctionCalls(funcName string) ([]FunctionCall, error) {
	var calls []FunctionCall

	code := string(a.code)
	lines := strings.Split(code, "\n")
	for i, line := range lines {
		if strings.Contains(line, funcName+"(") || strings.Contains(line, "."+funcName+"(") {
			calls = append(calls, FunctionCall{
				FunctionName: funcName,
				Arguments:    line,
				LineNumber:   i + 1,
			})
		}
	}

	return calls, nil
}

func (a *GoAST) FindGoroutines() ([]Goroutine, error) {
	var goroutines []Goroutine

	code := string(a.code)
	lines := strings.Split(code, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "go ") || strings.Contains(line, "go func") {
			goroutines = append(goroutines, Goroutine{
				Call:       trimmed,
				LineNumber: i + 1,
			})
		}
	}

	return goroutines, nil
}

func (a *GoAST) FindChannelOperations() ([]ChannelOp, error) {
	var ops []ChannelOp

	code := string(a.code)
	lines := strings.Split(code, "\n")
	for i, line := range lines {
		if strings.Contains(line, "<-") {
			opType := "send"
			if strings.Contains(line, "= <-") {
				opType = "receive"
			}
			ops = append(ops, ChannelOp{
				Channel:    line,
				Value:      line,
				LineNumber: i + 1,
				Type:       opType,
			})
		}
	}

	return ops, nil
}

func (a *GoAST) FindMapAccess() ([]MapAccess, error) {
	var accesses []MapAccess

	code := string(a.code)
	lines := strings.Split(code, "\n")
	for i, line := range lines {
		if strings.Contains(line, "map[") || (strings.Contains(line, "[") && strings.Contains(line, "]")) {
			accesses = append(accesses, MapAccess{
				MapName:    "map",
				Key:        line,
				LineNumber: i + 1,
			})
		}
	}

	return accesses, nil
}

func (a *GoAST) FindWaitGroups() ([]WaitGroupInfo, error) {
	var wgs []WaitGroupInfo

	code := string(a.code)
	lines := strings.Split(code, "\n")
	for i, line := range lines {
		if strings.Contains(line, ".Add(") {
			wgs = append(wgs, WaitGroupInfo{
				Operation:  "Add",
				Arguments:  line,
				LineNumber: i + 1,
			})
		}
		if strings.Contains(line, ".Wait(") {
			wgs = append(wgs, WaitGroupInfo{
				Operation:  "Wait",
				LineNumber: i + 1,
			})
		}
		if strings.Contains(line, ".Done(") {
			wgs = append(wgs, WaitGroupInfo{
				Operation:  "Done",
				LineNumber: i + 1,
			})
		}
	}

	return wgs, nil
}

func (a *GoAST) FindMutexOperations() ([]MutexOp, error) {
	var ops []MutexOp

	code := string(a.code)
	lines := strings.Split(code, "\n")
	for i, line := range lines {
		if strings.Contains(line, ".Lock(") {
			ops = append(ops, MutexOp{
				Operation:  "Lock",
				LineNumber: i + 1,
			})
		}
		if strings.Contains(line, ".Unlock(") {
			ops = append(ops, MutexOp{
				Operation:  "Unlock",
				LineNumber: i + 1,
			})
		}
	}

	return ops, nil
}

func (a *GoAST) GetCode() string {
	return string(a.code)
}

type TestFunction struct {
	Name       string
	Body       string
	LineNumber int
	StartByte  int
	EndByte    int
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

type FunctionCall struct {
	FunctionName string
	Arguments    string
	LineNumber   int
}

type Goroutine struct {
	Call       string
	LineNumber int
}

type ChannelOp struct {
	Channel    string
	Value      string
	LineNumber int
	Type       string
}

type MapAccess struct {
	MapName    string
	Key        string
	LineNumber int
}

type WaitGroupInfo struct {
	Operation  string
	Arguments  string
	LineNumber int
}

type MutexOp struct {
	Operation  string
	LineNumber int
}
