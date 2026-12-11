package main

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

type CacheEntry struct {
	Result   string
	CachedAt time.Time
	TTL      time.Duration
}

func (e *CacheEntry) IsExpired() bool {
	if e.TTL <= 0 {
		return false
	}
	return time.Since(e.CachedAt) > e.TTL
}

type ToolCache struct {
	mu      sync.Mutex
	entries map[string]*CacheEntry
	hits    int
	misses  int
}

func NewToolCache() *ToolCache {
	return &ToolCache{entries: make(map[string]*CacheEntry)}
}

func cacheKey(toolName string, params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := []string{toolName}
	for _, k := range keys {
		parts = append(parts, k+"="+params[k])
	}
	return strings.Join(parts, "|")
}

func (c *ToolCache) Get(toolName string, params map[string]string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := cacheKey(toolName, params)
	entry, ok := c.entries[key]
	if !ok || entry.IsExpired() {
		c.misses++
		return "", false
	}
	c.hits++
	return entry.Result, true
}

func (c *ToolCache) Set(toolName string, params map[string]string, result string, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := cacheKey(toolName, params)
	c.entries[key] = &CacheEntry{Result: result, CachedAt: time.Now(), TTL: ttl}
}

func (c *ToolCache) Stats() (hits, misses int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits, c.misses
}

type CachedToolCaller struct {
	cache      *ToolCache
	defaultTTL time.Duration
	callCount  int
}

func NewCachedToolCaller(ttl time.Duration) *CachedToolCaller {
	return &CachedToolCaller{cache: NewToolCache(), defaultTTL: ttl}
}

func (c *CachedToolCaller) Call(toolName string, params map[string]string, realCall func() string) string {
	if result, ok := c.cache.Get(toolName, params); ok {
		fmt.Printf("  [缓存命中] %s(%v)\n", toolName, params)
		return result
	}
	fmt.Printf("  [真实调用] %s(%v)\n", toolName, params)
	c.callCount++
	result := realCall()
	c.cache.Set(toolName, params, result, c.defaultTTL)
	return result
}

func main() {
	caller := NewCachedToolCaller(5 * time.Second)

	searchTool := func(query string) func() string {
		return func() string {
			time.Sleep(80 * time.Millisecond)
			return fmt.Sprintf("search result for [%s]", query)
		}
	}
	weatherTool := func(city string) func() string {
		return func() string {
			time.Sleep(60 * time.Millisecond)
			return fmt.Sprintf("weather in [%s]: sunny 25°C", city)
		}
	}

	fmt.Println("=== Agent 多步任务模拟（共10次工具调用）===")
	start := time.Now()

	calls := []struct {
		tool   string
		params map[string]string
		fn     func() string
	}{
		{"search", map[string]string{"q": "RAG原理"}, searchTool("RAG原理")},
		{"search", map[string]string{"q": "向量数据库对比"}, searchTool("向量数据库对比")},
		{"weather", map[string]string{"city": "北京"}, weatherTool("北京")},
		{"search", map[string]string{"q": "RAG原理"}, searchTool("RAG原理")},
		{"search", map[string]string{"q": "RAG原理"}, searchTool("RAG原理")},
		{"weather", map[string]string{"city": "北京"}, weatherTool("北京")},
		{"search", map[string]string{"q": "向量数据库对比"}, searchTool("向量数据库对比")},
		{"search", map[string]string{"q": "Rerank方案"}, searchTool("Rerank方案")},
		{"weather", map[string]string{"city": "上海"}, weatherTool("上海")},
		{"search", map[string]string{"q": "Rerank方案"}, searchTool("Rerank方案")},
	}

	for i, c := range calls {
		result := caller.Call(c.tool, c.params, c.fn)
		fmt.Printf("  第%2d次结果: %s\n", i+1, result)
	}

	elapsed := time.Since(start)
	hits, misses := caller.cache.Stats()
	fmt.Printf("\n=== 统计 ===\n")
	fmt.Printf("总调用次数：%d，真实下游调用：%d，缓存命中：%d，命中率：%.0f%%\n",
		len(calls), caller.callCount, hits, float64(hits)/float64(len(calls))*100)
	fmt.Printf("总耗时：%v（无缓存预估耗时：%v）\n", elapsed, time.Duration(len(calls))*70*time.Millisecond)
	_ = misses
}
