package main

import (
	"fmt"
	"math"
	"sort"
	"sync"
	"time"
)

// TokenBucket 是一个线程安全的令牌桶限流器。
// capacity：桶最多能攒多少个令牌（决定允许的突发量）。
// refillRate：每秒补充多少个令牌（决定长期稳定的调用速率）。
type TokenBucket struct {
	mu         sync.Mutex
	capacity   float64
	tokens     float64
	refillRate float64
	lastRefill time.Time
}

func NewTokenBucket(capacity int, refillRatePerSecond float64) *TokenBucket {
	return &TokenBucket{
		capacity:   float64(capacity),
		tokens:     float64(capacity), // 初始桶是满的，允许第一波突发
		refillRate: refillRatePerSecond,
		lastRefill: time.Now(),
	}
}

// refill 按经过的时间补充令牌，补到桶满为止。调用前必须已持有锁。
func (tb *TokenBucket) refill() {
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tb.tokens = math.Min(tb.capacity, tb.tokens+elapsed*tb.refillRate)
	tb.lastRefill = now
}

// Allow 尝试立即拿一个令牌：拿到返回true，桶里没有令牌返回false，绝不等待。
func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	tb.refill()
	if tb.tokens >= 1 {
		tb.tokens--
		return true
	}
	return false
}

// Wait 阻塞直到拿到一个令牌，用轮询代替真正的事件通知（demo简化写法，
// 生产代码里建议换成 time.Timer 或 channel 通知，减少空转）。
func (tb *TokenBucket) Wait(pollInterval time.Duration) {
	for {
		if tb.Allow() {
			return
		}
		time.Sleep(pollInterval)
	}
}

// callTool 模拟真正的下游工具调用：瞬间返回，不做网络IO，
// demo只关心限流本身有没有生效，不关心工具调用细节。
func callTool(id int) string {
	return fmt.Sprintf("工具调用#%d完成", id)
}

type arrival struct {
	id      int
	elapsed float64
}

// runWithoutLimiter：n个并发的Agent任务同时直接调用工具，完全不限速。
func runWithoutLimiter(n int) {
	start := time.Now()
	var wg sync.WaitGroup
	var mu sync.Mutex
	var results []arrival
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			callTool(id)
			mu.Lock()
			results = append(results, arrival{id, time.Since(start).Seconds()})
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	sort.Slice(results, func(a, b int) bool { return results[a].elapsed < results[b].elapsed })
	for _, r := range results {
		fmt.Printf("[无限流] 第%d个请求 耗时%.3fs 到达下游\n", r.id, r.elapsed)
	}
}

// runWithLimiter：同样n个并发任务，先经过令牌桶限流，拿到令牌才真正调用工具。
func runWithLimiter(n int, bucket *TokenBucket) {
	start := time.Now()
	var wg sync.WaitGroup
	var mu sync.Mutex
	var results []arrival
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			bucket.Wait(10 * time.Millisecond)
			callTool(id)
			mu.Lock()
			results = append(results, arrival{id, time.Since(start).Seconds()})
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	sort.Slice(results, func(a, b int) bool { return results[a].elapsed < results[b].elapsed })
	for _, r := range results {
		fmt.Printf("[限流后] 第%d个请求 耗时%.3fs 到达下游\n", r.id, r.elapsed)
	}
}

func main() {
	fmt.Println("== 场景一：10个并发请求，完全不限流 ==")
	runWithoutLimiter(10)

	fmt.Println()
	fmt.Println("== 场景二：10个并发请求，令牌桶容量3、每秒补充2个令牌 ==")
	bucket := NewTokenBucket(3, 2.0)
	runWithLimiter(10, bucket)
}
