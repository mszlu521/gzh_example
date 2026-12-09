package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type State int

const (
	Closed   State = iota // 正常，请求通过
	Open                  // 熔断，请求直接拒绝
	HalfOpen              // 冷却结束，放一次探测
)

func (s State) String() string {
	return [...]string{"Closed", "Open", "HalfOpen"}[s]
}

// CircuitBreaker 是线程安全的熔断器。
// failureThreshold：连续失败多少次后开路。
// cooldown：Open 状态持续多久后进入 HalfOpen 探测。
type CircuitBreaker struct {
	mu               sync.Mutex
	state            State
	failureThreshold int
	consecutiveFails int
	cooldown         time.Duration
	openedAt         time.Time
}

func NewCircuitBreaker(failureThreshold int, cooldown time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:            Closed,
		failureThreshold: failureThreshold,
		cooldown:         cooldown,
	}
}

var ErrCircuitOpen = errors.New("熔断器已开路，请求被拒绝")

// Call 通过熔断器执行一次工具调用。
// 返回 ErrCircuitOpen 表示熔断器处于 Open 状态，请求未发出。
// 其他 error 来自 fn 本身的真实失败。
func (cb *CircuitBreaker) Call(fn func() (string, error)) (string, error) {
	cb.mu.Lock()
	// Open 状态：检查冷却时间是否到期
	if cb.state == Open {
		if time.Since(cb.openedAt) < cb.cooldown {
			cb.mu.Unlock()
			return "", ErrCircuitOpen
		}
		// 冷却到期，进入 HalfOpen 放一次探测
		cb.state = HalfOpen
		fmt.Printf("[熔断器] 冷却结束，进入 HalfOpen，发送探测请求\n")
	}
	cb.mu.Unlock()

	// 执行真正的工具调用（锁外执行，避免持锁做IO）
	result, err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		cb.consecutiveFails++
		if cb.state == HalfOpen {
			// 探测失败，重新开路
			cb.state = Open
			cb.openedAt = time.Now()
			fmt.Printf("[熔断器] HalfOpen 探测失败，重新开路，冷却 %v\n", cb.cooldown)
		} else if cb.consecutiveFails >= cb.failureThreshold {
			// 连续失败达到阈值，开路
			cb.state = Open
			cb.openedAt = time.Now()
			fmt.Printf("[熔断器] 连续失败 %d 次，开路，冷却 %v\n", cb.consecutiveFails, cb.cooldown)
		}
		return "", err
	}

	// 调用成功
	if cb.state == HalfOpen {
		fmt.Printf("[熔断器] HalfOpen 探测成功，恢复 Closed\n")
	}
	cb.state = Closed
	cb.consecutiveFails = 0
	return result, nil
}

func (cb *CircuitBreaker) State() State {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

func main() {
	cb := NewCircuitBreaker(3, 1*time.Second)

	callCount := 0
	// unstableTool：前3次真实调用失败，第4次起成功（模拟下游短暂故障后恢复）
	unstableTool := func() (string, error) {
		callCount++
		if callCount <= 3 {
			return "", fmt.Errorf("下游服务不可用（第%d次）", callCount)
		}
		return fmt.Sprintf("工具调用成功（第%d次）", callCount), nil
	}

	for i := 1; i <= 12; i++ {
		result, err := cb.Call(unstableTool)
		state := cb.State()
		if err != nil {
			fmt.Printf("第%2d次请求 → 失败：%v（熔断器：%s）\n", i, err, state)
		} else {
			fmt.Printf("第%2d次请求 → 成功：%s（熔断器：%s）\n", i, result, state)
		}
		time.Sleep(300 * time.Millisecond)
	}
}
