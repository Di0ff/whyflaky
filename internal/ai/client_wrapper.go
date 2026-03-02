package ai

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"whyflaky/internal/config"
	"whyflaky/internal/types"
)

type CacheEntry struct {
	Analysis  *types.AIAnalysis
	Timestamp time.Time
	Cost      float64
}

type AIClient struct {
	primary     Client
	fallback    Client
	cache       map[string]*CacheEntry
	cacheDir    string
	cacheMu     sync.RWMutex
	cacheTTL    time.Duration
	maxRetries  int
	retryDelay  time.Duration
	stats       *ClientStats
	statsMu     sync.Mutex
}

type ClientStats struct {
	TotalRequests   int
	CacheHits       int
	CacheMisses     int
	Retries         int
	Fallbacks       int
	TotalTokens     int
	TotalCost       float64
	AvgLatencyMs    float64
	LastError       string
	LastRequestTime time.Time
}

func NewAIClient(cfg *config.Config) (*AIClient, error) {
	primary, err := NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create primary client: %w", err)
	}

	var fallback Client
	if cfg.AI.FallbackModel != "" {
		fallbackCfg := *cfg
		fallbackCfg.AI.Model = cfg.AI.FallbackModel
		fallback, _ = NewClient(&fallbackCfg)
	}

	cacheDir := filepath.Join(os.TempDir(), "whyflaky-ai-cache")
	if err := os.MkdirAll(cacheDir, 0750); err != nil {
		return nil, fmt.Errorf("failed to create cache dir: %w", err)
	}

	client := &AIClient{
		primary:    primary,
		fallback:   fallback,
		cache:      make(map[string]*CacheEntry),
		cacheDir:   cacheDir,
		cacheTTL:   24 * time.Hour,
		maxRetries: 3,
		retryDelay: 100 * time.Millisecond,
		stats: &ClientStats{
			TotalRequests: 0,
		},
	}

	client.loadCacheFromDisk()

	return client, nil
}

func (c *AIClient) AnalyzeFlake(ctx context.Context, input *Input) (*types.AIAnalysis, *Metrics, error) {
	c.statsMu.Lock()
	c.stats.TotalRequests++
	c.stats.LastRequestTime = time.Now()
	c.statsMu.Unlock()

	cacheKey := c.getCacheKey(input)

	if cached := c.getCached(cacheKey); cached != nil {
		c.statsMu.Lock()
		c.stats.CacheHits++
		c.statsMu.Unlock()

		metrics := &Metrics{
			Model:      "cache",
			TokensUsed: 0,
			Cost:       0,
			Duration:   0,
			CacheHit:   true,
		}
		return cached.Analysis, metrics, nil
	}

	c.statsMu.Lock()
	c.stats.CacheMisses++
	c.statsMu.Unlock()

	result, metrics, err := c.analyzeWithRetry(ctx, input)
	if err != nil {
		if c.fallback != nil {
			c.statsMu.Lock()
			c.stats.Fallbacks++
			c.statsMu.Unlock()

			result, metrics, err = c.fallback.AnalyzeFlake(ctx, input)
			if err == nil {
				c.setCached(cacheKey, result, metrics)
				return result, metrics, nil
			}
		}
		return nil, nil, fmt.Errorf("analysis failed after all retries and fallback: %w", err)
	}

	c.setCached(cacheKey, result, metrics)

	return result, metrics, nil
}

func (c *AIClient) analyzeWithRetry(ctx context.Context, input *Input) (*types.AIAnalysis, *Metrics, error) {
	var lastErr error

	for attempt := 0; attempt < c.maxRetries; attempt++ {
		startTime := time.Now()

		result, metrics, err := c.primary.AnalyzeFlake(ctx, input)
		if err == nil {
			latency := float64(time.Since(startTime).Milliseconds())
			c.updateStats(metrics, latency, "")
			return result, metrics, nil
		}

		lastErr = err

		if !isRetryableError(err) {
			c.updateStats(nil, 0, err.Error())
			return nil, nil, err
		}

		c.statsMu.Lock()
		c.stats.Retries++
		c.statsMu.Unlock()

		if attempt < c.maxRetries-1 {
			backoff := time.Duration(int(c.retryDelay.Milliseconds()) * (1 << attempt))
			select {
			case <-ctx.Done():
				return nil, nil, ctx.Err()
			case <-time.After(backoff):
			}
		}
	}

	c.updateStats(nil, 0, lastErr.Error())
	return nil, nil, lastErr
}

func (c *AIClient) getCacheKey(input *Input) string {
	data := struct {
		Code     string
		Framework string
		Patterns  int
	}{
		Code:      input.TestCode,
		Framework: input.Framework,
		Patterns:  len(input.DetectedPatterns),
	}

	jsonData, _ := json.Marshal(data)
	hash := sha256.Sum256(jsonData)
	return hex.EncodeToString(hash[:])
}

func (c *AIClient) getCached(key string) *CacheEntry {
	c.cacheMu.RLock()
	defer c.cacheMu.RUnlock()

	entry, exists := c.cache[key]
	if !exists {
		return nil
	}

	if time.Since(entry.Timestamp) > c.cacheTTL {
		return nil
	}

	return entry
}

func (c *AIClient) setCached(key string, analysis *types.AIAnalysis, metrics *Metrics) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()

	c.cache[key] = &CacheEntry{
		Analysis:  analysis,
		Timestamp: time.Now(),
		Cost:      metrics.Cost,
	}

	c.saveCacheToDisk(key, c.cache[key])
}

func (c *AIClient) saveCacheToDisk(key string, entry *CacheEntry) {
	cacheFile := filepath.Join(c.cacheDir, key+".json")

	data, err := json.Marshal(entry)
	if err != nil {
		return
	}

	_ = os.WriteFile(cacheFile, data, 0600)
}

func (c *AIClient) loadCacheFromDisk() {
	entries, err := os.ReadDir(c.cacheDir)
	if err != nil {
		return
	}

	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()

	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		cacheFile := filepath.Join(c.cacheDir, entry.Name())
		data, err := os.ReadFile(cacheFile)
		if err != nil {
			continue
		}

		var cached CacheEntry
		if err := json.Unmarshal(data, &cached); err != nil {
			continue
		}

		if time.Since(cached.Timestamp) < c.cacheTTL {
			key := entry.Name()[:len(entry.Name())-5]
			c.cache[key] = &cached
		}
	}
}

func (c *AIClient) updateStats(metrics *Metrics, latencyMs float64, lastError string) {
	c.statsMu.Lock()
	defer c.statsMu.Unlock()

	if metrics != nil {
		c.stats.TotalTokens += metrics.TokensUsed
		c.stats.TotalCost += metrics.Cost
	}

	if lastError != "" {
		c.stats.LastError = lastError
	}

	if c.stats.AvgLatencyMs == 0 {
		c.stats.AvgLatencyMs = latencyMs
	} else {
		c.stats.AvgLatencyMs = (c.stats.AvgLatencyMs + latencyMs) / 2
	}
}

func (c *AIClient) GetStats() *ClientStats {
	c.statsMu.Lock()
	defer c.statsMu.Unlock()

	stats := *c.stats
	return &stats
}

func (c *AIClient) ClearCache() {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()

	c.cache = make(map[string]*CacheEntry)

	_ = os.RemoveAll(c.cacheDir)
	_ = os.MkdirAll(c.cacheDir, 0750)
}

func (c *AIClient) GetCacheSize() int {
	c.cacheMu.RLock()
	defer c.cacheMu.RUnlock()
	return len(c.cache)
}

func NewAIClientForStats() (*AIClient, error) {
	cfg := config.DefaultConfig()
	return NewAIClient(cfg)
}

func isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	errMsg := err.Error()

	retryableKeywords := []string{
		"timeout",
		"rate limit",
		"429",
		"503",
		"502",
		"connection refused",
		"temporary failure",
		"EOF",
		"network",
	}

	for _, keyword := range retryableKeywords {
		if containsIgnoreCase(errMsg, keyword) {
			return true
		}
	}

	return false
}

func containsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			len(s) > len(substr) &&
				(findSubstring(s, substr) >= 0))
}

func findSubstring(s, substr string) int {
	sLower := toLower(s)
	substrLower := toLower(substr)

	for i := 0; i <= len(sLower)-len(substrLower); i++ {
		if sLower[i:i+len(substrLower)] == substrLower {
			return i
		}
	}
	return -1
}

func toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c = c + ('a' - 'A')
		}
		result[i] = c
	}
	return string(result)
}
