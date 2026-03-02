package ai

import (
	"sync"
	"time"
)

type RateLimiter struct {
	mu         sync.Mutex
	lastCall   time.Time
	minInterval time.Duration
}

func NewRateLimiter(minInterval time.Duration) *RateLimiter {
	return &RateLimiter{
		minInterval: minInterval,
	}
}

func (r *RateLimiter) Wait() {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(r.lastCall)

	if elapsed < r.minInterval {
		time.Sleep(r.minInterval - elapsed)
	}

	r.lastCall = time.Now()
}

func (r *RateLimiter) SetInterval(interval time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.minInterval = interval
}

var (
	anthropicRateLimiter = NewRateLimiter(100 * time.Millisecond)
	openAIRateLimiter    = NewRateLimiter(100 * time.Millisecond)
	ollamaRateLimiter    = NewRateLimiter(50 * time.Millisecond)
	openRouterRateLimiter = NewRateLimiter(100 * time.Millisecond)
)

func GetRateLimiter(provider string) *RateLimiter {
	switch provider {
	case "anthropic":
		return anthropicRateLimiter
	case "openai":
		return openAIRateLimiter
	case "ollama":
		return ollamaRateLimiter
	case "openrouter":
		return openRouterRateLimiter
	default:
		return anthropicRateLimiter
	}
}
