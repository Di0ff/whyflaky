package ai

import (
	"sync"
	"testing"
	"time"
)

func TestRateLimiterWait(t *testing.T) {
	limiter := NewRateLimiter(50 * time.Millisecond)

	limiter.Wait()

	start := time.Now()
	limiter.Wait()
	elapsed := time.Since(start)

	if elapsed < 40*time.Millisecond {
		t.Errorf("Expected Wait to take at least 40ms, got %v", elapsed)
	}
}

func TestRateLimiterMultipleCalls(t *testing.T) {
	limiter := NewRateLimiter(50 * time.Millisecond)

	start := time.Now()

	limiter.Wait()
	limiter.Wait()
	limiter.Wait()

	elapsed := time.Since(start)

	if elapsed < 100*time.Millisecond {
		t.Errorf("Expected 3 calls to take at least 100ms, got %v", elapsed)
	}
}

func TestRateLimiterSetInterval(t *testing.T) {
	limiter := NewRateLimiter(100 * time.Millisecond)

	limiter.Wait()

	start := time.Now()
	limiter.Wait()
	elapsed1 := time.Since(start)

	limiter.SetInterval(10 * time.Millisecond)

	start = time.Now()
	limiter.Wait()
	elapsed2 := time.Since(start)

	if elapsed1 < 90*time.Millisecond {
		t.Errorf("First wait should take at least 90ms, got %v", elapsed1)
	}

	if elapsed2 >= 50*time.Millisecond {
		t.Errorf("Second wait should take less than 50ms after interval change, got %v", elapsed2)
	}
}

func TestRateLimiterConcurrent(t *testing.T) {
	limiter := NewRateLimiter(10 * time.Millisecond)

	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			limiter.Wait()
		}()
	}

	wg.Wait()

	elapsed := time.Since(start)

	if elapsed < 40*time.Millisecond {
		t.Errorf("Expected concurrent waits to take at least 40ms, got %v", elapsed)
	}
}

func TestGetRateLimiter(t *testing.T) {
	tests := []struct {
		provider string
		expect   *RateLimiter
	}{
		{"anthropic", anthropicRateLimiter},
		{"openai", openAIRateLimiter},
		{"ollama", ollamaRateLimiter},
		{"openrouter", openRouterRateLimiter},
		{"unknown", anthropicRateLimiter},
	}

	for _, tt := range tests {
		t.Run(tt.provider, func(t *testing.T) {
			got := GetRateLimiter(tt.provider)
			if got != tt.expect {
				t.Errorf("GetRateLimiter(%s) returned wrong limiter", tt.provider)
			}
		})
	}
}

func TestRateLimiterNoWaitAfterInterval(t *testing.T) {
	limiter := NewRateLimiter(10 * time.Millisecond)

	limiter.Wait()

	time.Sleep(50 * time.Millisecond)

	start := time.Now()
	limiter.Wait()
	elapsed := time.Since(start)

	if elapsed >= 5*time.Millisecond {
		t.Errorf("Expected no wait after interval passed, got %v", elapsed)
	}
}
