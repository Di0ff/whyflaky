package playwright_parser

import (
	"testing"
)

func TestParse(t *testing.T) {
	parser := NewPlaywrightParser()

	code := []byte(`
import { test, expect } from '@playwright/test';

test('example test', async ({ page }) => {
	await page.goto('https://example.com');
});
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
	parser := NewPlaywrightParser()

	code := []byte(`
import { test, expect } from '@playwright/test';

test('login test', async ({ page }) => {
	await page.goto('/login');
});

test('signup test', async ({ page }) => {
	await page.goto('/signup');
});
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
		"login test":  true,
		"signup test": true,
	}

	for _, test := range tests {
		if !expectedNames[test.Name] {
			t.Errorf("Unexpected test function: %s", test.Name)
		}
	}
}

func TestFindTestFunctionsInDescribe(t *testing.T) {
	parser := NewPlaywrightParser()

	code := []byte(`
import { test, expect } from '@playwright/test';

test.describe('Auth', () => {
	test('login', async ({ page }) => {
		await page.goto('/login');
	});

	test('logout', async ({ page }) => {
		await page.click('button');
	});
});
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	tests, err := ast.FindTestFunctions()
	if err != nil {
		t.Fatalf("FindTestFunctions failed: %v", err)
	}

	if len(tests) < 1 {
		t.Errorf("Expected at least 1 test function, got %d", len(tests))
	}

	hasLogin := false
	hasLogout := false

	for _, test := range tests {
		if test.Name == "login" || test.Name == "Auth > login" {
			hasLogin = true
		}
		if test.Name == "logout" || test.Name == "Auth > logout" {
			hasLogout = true
		}
	}

	if !hasLogin {
		t.Error("Expected to find 'login' test")
	}
	if !hasLogout {
		t.Error("Expected to find 'logout' test")
	}
}

func TestFindPageInteractions(t *testing.T) {
	parser := NewPlaywrightParser()

	code := []byte(`
import { test } from '@playwright/test';

test('interaction test', async ({ page }) => {
	await page.click('button');
	await page.fill('input', 'text');
	await page.type('textarea', 'more text');
});
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	interactions, err := ast.FindPageInteractions()
	if err != nil {
		t.Fatalf("FindPageInteractions failed: %v", err)
	}

	if len(interactions) != 3 {
		t.Errorf("Expected 3 interactions, got %d", len(interactions))
	}

	methods := make(map[string]bool)
	for _, interaction := range interactions {
		methods[interaction.Method] = true
	}

	if !methods["click"] {
		t.Error("Expected click interaction")
	}
	if !methods["fill"] {
		t.Error("Expected fill interaction")
	}
	if !methods["type"] {
		t.Error("Expected type interaction")
	}
}

func TestFindWaitOperations(t *testing.T) {
	parser := NewPlaywrightParser()

	code := []byte(`
import { test } from '@playwright/test';

test('wait test', async ({ page }) => {
	await page.waitForSelector('.element');
	await page.waitForLoadState('networkidle');
	await page.waitForTimeout(1000);
});
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	waits, err := ast.FindWaitOperations()
	if err != nil {
		t.Fatalf("FindWaitOperations failed: %v", err)
	}

	if len(waits) != 3 {
		t.Errorf("Expected 3 wait operations, got %d", len(waits))
	}

	methods := make(map[string]bool)
	for _, wait := range waits {
		methods[wait.Method] = true
	}

	if !methods["waitForSelector"] {
		t.Error("Expected waitForSelector")
	}
	if !methods["waitForLoadState"] {
		t.Error("Expected waitForLoadState")
	}
	if !methods["waitForTimeout"] {
		t.Error("Expected waitForTimeout")
	}
}

func TestFindLocators(t *testing.T) {
	parser := NewPlaywrightParser()

	code := []byte(`
import { test } from '@playwright/test';

test('locator test', async ({ page }) => {
	await page.locator('[data-testid="button"]').click();
	await page.locator('.class-name').fill('text');
});
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	locators, err := ast.FindLocators()
	if err != nil {
		t.Fatalf("FindLocators failed: %v", err)
	}

	if len(locators) != 2 {
		t.Errorf("Expected 2 locators, got %d", len(locators))
	}
}

func TestFindNetworkRequests(t *testing.T) {
	parser := NewPlaywrightParser()

	code := []byte(`
import { test } from '@playwright/test';

test('network test', async ({ page }) => {
	await page.goto('https://example.com');
	await page.route('**/api/*', route => route.fulfill({ json: {} }));
});
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	requests, err := ast.FindNetworkRequests()
	if err != nil {
		t.Fatalf("FindNetworkRequests failed: %v", err)
	}

	if len(requests) < 1 {
		t.Errorf("Expected at least 1 network request, got %d", len(requests))
	}

	hasGoto := false
	hasRoute := false

	for _, req := range requests {
		if req.Method == "goto" {
			hasGoto = true
		}
		if req.Method == "route" {
			hasRoute = true
		}
	}

	if !hasGoto {
		t.Error("Expected goto request")
	}
	if !hasRoute {
		t.Error("Expected route request")
	}
}

func TestFindSelectors(t *testing.T) {
	parser := NewPlaywrightParser()

	code := []byte(`
import { test } from '@playwright/test';

test('selector test', async ({ page }) => {
	await page.locator('[data-testid="submit"]').click();
	await page.locator('#my-id').fill('text');
	await page.locator('.my-class').click();
	await page.locator('text=Submit').click();
});
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	selectors, err := ast.FindSelectors()
	if err != nil {
		t.Fatalf("FindSelectors failed: %v", err)
	}

	if len(selectors) != 4 {
		t.Errorf("Expected 4 selectors, got %d", len(selectors))
	}

	typeCounts := make(map[string]int)
	for _, sel := range selectors {
		typeCounts[sel.Type]++
	}

	if typeCounts["testid"] < 1 {
		t.Error("Expected at least 1 testid selector")
	}
	if typeCounts["id"] < 1 {
		t.Error("Expected at least 1 id selector")
	}
	if typeCounts["class"] < 1 {
		t.Error("Expected at least 1 class selector")
	}
}

func TestClassifySelector(t *testing.T) {
	parser := NewPlaywrightParser()

	code := []byte(`
import { test } from '@playwright/test';

test('selector test', async ({ page }) => {
	await page.locator('[data-testid="btn"]').click();
});
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	selectors, err := ast.FindSelectors()
	if err != nil {
		t.Fatalf("FindSelectors failed: %v", err)
	}

	if len(selectors) != 1 {
		t.Fatalf("Expected 1 selector")
	}

	if selectors[0].Type != "testid" {
		t.Errorf("Expected testid type, got %s", selectors[0].Type)
	}
}

func TestFindAsyncOperations(t *testing.T) {
	parser := NewPlaywrightParser()

	code := []byte(`
import { test } from '@playwright/test';

test('async test', async ({ page }) => {
	await page.click('button');
	await page.fill('input', 'text');
});
`)

	ast, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	ops, err := ast.FindAsyncOperations()
	if err != nil {
		t.Fatalf("FindAsyncOperations failed: %v", err)
	}

	if len(ops) != 2 {
		t.Errorf("Expected 2 async operations, got %d", len(ops))
	}
}

func TestGetCode(t *testing.T) {
	parser := NewPlaywrightParser()

	code := []byte(`
import { test } from '@playwright/test';
test('example', async () => {});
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

func TestParseFile(t *testing.T) {
	parser := NewPlaywrightParser()

	ast, err := parser.ParseFile("../../examples/jest-example/login.test.js")
	if err != nil {
		t.Skipf("ParseFile skipped: example file not available: %v", err)
	}

	if ast == nil {
		t.Fatal("Expected non-nil AST")
	}
}
