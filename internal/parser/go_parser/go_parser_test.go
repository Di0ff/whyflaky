package go_parser

import (
	"testing"
)

func TestParse(t *testing.T) {
	parser := NewGoParser()

	code := []byte(`
package main

import "testing"

func TestExample(t *testing.T) {
	if true != true {
		t.Error("failed")
	}
}
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if ast == nil {
		t.Fatal("Expected non-nil AST")
	}
}

func TestFindTestFunctions(t *testing.T) {
	parser := NewGoParser()

	code := []byte(`
package main

import "testing"

func TestExample(t *testing.T) {
	t.Log("test")
}

func TestAnother(t *testing.T) {
	t.Log("another")
}

func NotATest() {
}
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	tests, err := ast.FindTestFunctions()
	if err != nil {
		t.Fatalf("FindTestFunctions failed: %v", err)
	}

	if len(tests) != 2 {
		t.Errorf("Expected 2 test functions, got %d", len(tests))
	}

	expectedNames := map[string]bool{
		"TestExample": true,
		"TestAnother": true,
	}

	for _, test := range tests {
		if !expectedNames[test.Name] {
			t.Errorf("Unexpected test function: %s", test.Name)
		}
	}
}

func TestFindImports(t *testing.T) {
	parser := NewGoParser()

	code := []byte(`
package main

import (
	"fmt"
	"testing"
	"net/http"
)

func TestExample(t *testing.T) {
}
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	imports, err := ast.FindImports()
	if err != nil {
		t.Fatalf("FindImports failed: %v", err)
	}

	expectedImports := map[string]bool{
		"fmt":        true,
		"testing":    true,
		"net/http":   true,
	}

	for _, imp := range imports {
		if !expectedImports[imp] {
			t.Errorf("Unexpected import: %s", imp)
		}
	}

	if len(imports) != 3 {
		t.Errorf("Expected 3 imports, got %d", len(imports))
	}
}

func TestFindGoroutines(t *testing.T) {
	parser := NewGoParser()

	code := []byte(`
package main

import "testing"

func TestGoroutine(t *testing.T) {
	go func() {
		t.Log("async")
	}()
}
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	goroutines, err := ast.FindGoroutines()
	if err != nil {
		t.Fatalf("FindGoroutines failed: %v", err)
	}

	if len(goroutines) != 1 {
		t.Errorf("Expected 1 goroutine, got %d", len(goroutines))
	}
}

func TestFindFunctionCalls(t *testing.T) {
	parser := NewGoParser()

	code := []byte(`
package main

import "testing"

func TestCalls(t *testing.T) {
	t.Log("message")
	t.Errorf("error")
}
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	calls, err := ast.FindFunctionCalls("Log")
	if err != nil {
		t.Fatalf("FindFunctionCalls failed: %v", err)
	}

	if len(calls) < 1 {
		t.Errorf("Expected at least 1 Log call, got %d", len(calls))
	}
}

func TestFindWaitGroups(t *testing.T) {
	parser := NewGoParser()

	code := []byte(`
package main

import (
	"sync"
	"testing"
)

func TestWaitGroup(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
	}()
	wg.Wait()
}
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	wgs, err := ast.FindWaitGroups()
	if err != nil {
		t.Fatalf("FindWaitGroups failed: %v", err)
	}

	hasAdd := false
	hasDone := false
	hasWait := false

	for _, wg := range wgs {
		switch wg.Operation {
		case "Add":
			hasAdd = true
		case "Done":
			hasDone = true
		case "Wait":
			hasWait = true
		}
	}

	if !hasAdd {
		t.Error("Expected Add operation")
	}
	if !hasDone {
		t.Error("Expected Done operation")
	}
	if !hasWait {
		t.Error("Expected Wait operation")
	}
}

func TestFindMutexOperations(t *testing.T) {
	parser := NewGoParser()

	code := []byte(`
package main

import (
	"sync"
	"testing"
)

func TestMutex(t *testing.T) {
	var mu sync.Mutex
	mu.Lock()
	defer mu.Unlock()
}
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	ops, err := ast.FindMutexOperations()
	if err != nil {
		t.Fatalf("FindMutexOperations failed: %v", err)
	}

	if len(ops) < 2 {
		t.Errorf("Expected at least 2 mutex operations, got %d", len(ops))
	}

	hasLock := false
	hasUnlock := false

	for _, op := range ops {
		switch op.Operation {
		case "Lock":
			hasLock = true
		case "Unlock":
			hasUnlock = true
		}
	}

	if !hasLock {
		t.Error("Expected Lock operation")
	}
	if !hasUnlock {
		t.Error("Expected Unlock operation")
	}
}

func TestFindMapAccess(t *testing.T) {
	parser := NewGoParser()

	code := []byte(`
package main

import "testing"

func TestMap(t *testing.T) {
	m := make(map[string]int)
	m["key"] = 42
	_ = m["key"]
}
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	accesses, err := ast.FindMapAccess()
	if err != nil {
		t.Fatalf("FindMapAccess failed: %v", err)
	}

	if len(accesses) < 1 {
		t.Errorf("Expected at least 1 map access, got %d", len(accesses))
	}
}

func TestParseFile(t *testing.T) {
	parser := NewGoParser()

	ast, err := parser.ParseFile("go_parser.go")
	if err != nil {
		t.Skipf("ParseFile skipped: %v", err)
	}

	if ast == nil {
		t.Fatal("Expected non-nil AST")
	}

	imports, err := ast.FindImports()
	if err != nil {
		t.Fatalf("FindImports failed: %v", err)
	}

	if len(imports) == 0 {
		t.Error("Expected to find imports in go_parser.go")
	}
}

func TestGetCode(t *testing.T) {
	parser := NewGoParser()

	code := []byte(`
package main

func TestExample() {}
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	result := ast.GetCode()
	if result != string(code) {
		t.Error("GetCode returned different code than original")
	}
}
