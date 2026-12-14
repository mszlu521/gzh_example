package main

import (
	"fmt"
	"sync"
	"time"
)

// ---- 状态定义 ----

type State string

const (
	StateProcessing State = "PROCESSING"
	StateDone       State = "DONE"
	StateFailed     State = "FAILED"
)

// ---- 幂等存储 ----

type Record struct {
	Key       string
	State     State
	Result    interface{}
	Err       string
	StartedAt time.Time
}

type IdempotencyStore struct {
	mu      sync.Mutex
	records map[string]*Record
}

func NewStore() *IdempotencyStore {
	return &IdempotencyStore{records: make(map[string]*Record)}
}

// Acquire 尝试获取执行权：返回 (record, 是否获得执行权)
func (s *IdempotencyStore) Acquire(key string) (*Record, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.records[key]; ok {
		return r, false
	}
	r := &Record{Key: key, State: StateProcessing, StartedAt: time.Now()}
	s.records[key] = r
	return r, true
}

func (s *IdempotencyStore) Finish(r *Record, result interface{}, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		r.State = StateFailed
		r.Err = err.Error()
	} else {
		r.State = StateDone
		r.Result = result
	}
}

// ---- 幂等调用包装 ----

func CallWithIdempotency(store *IdempotencyStore, key string, fn func() (interface{}, error)) (interface{}, error) {
	record, acquired := store.Acquire(key)

	if !acquired {
		// 等待 PROCESSING 完成（最多等 2 秒）
		deadline := time.Now().Add(2 * time.Second)
		for record.State == StateProcessing && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		if record.State == StateDone {
			fmt.Printf("  [幂等命中] key=%s，直接返回缓存结果\n", key)
			return record.Result, nil
		}
		return nil, fmt.Errorf("previous attempt failed: %s", record.Err)
	}

	// 获得执行权，真正执行工具
	result, err := fn()
	store.Finish(record, result, err)
	return result, err
}

// ---- 模拟工具 ----

func sendMessage(content string) (interface{}, error) {
	fmt.Printf("  [执行] 发送消息: %q\n", content)
	time.Sleep(50 * time.Millisecond)
	result := map[string]string{"msg_id": "m-20241214-001", "status": "sent"}
	fmt.Printf("  [完成] result=%v\n", result)
	return result, nil
}

func deductPayment(amount float64) (interface{}, error) {
	fmt.Printf("  [执行] 扣款: %.2f元\n", amount)
	time.Sleep(80 * time.Millisecond)
	result := map[string]interface{}{"txn_id": "txn-888", "amount": amount, "status": "success"}
	fmt.Printf("  [完成] result=%v\n", result)
	return result, nil
}

func createOrder(item string) (interface{}, error) {
	fmt.Printf("  [执行] 创建订单: %s\n", item)
	time.Sleep(30 * time.Millisecond)
	return map[string]string{"order_id": "oid-" + item, "item": item}, nil
}

// ---- 场景演示 ----

func main() {
	store := NewStore()

	// 场景一：同一幂等键重复调用（发送消息）
	fmt.Println("=== 场景一：同一幂等键重复调用（发送消息） ===")
	results := make([]interface{}, 3)
	for i := 0; i < 3; i++ {
		r, _ := CallWithIdempotency(store, "msg-001", func() (interface{}, error) {
			return sendMessage("订单已确认，请尽快发货")
		})
		results[i] = r
	}
	fmt.Printf("\n调用 3 次，实际执行 1 次，返回结果均相同: %v\n\n", results[0])

	// 场景二：并发重复触发（扣款操作）
	fmt.Println("=== 场景二：并发重复触发（扣款操作） ===")
	store2 := NewStore()
	var wg sync.WaitGroup
	var mu sync.Mutex
	execCount := 0
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			CallWithIdempotency(store2, "pay-888", func() (interface{}, error) {
				mu.Lock()
				execCount++
				mu.Unlock()
				return deductPayment(99.00)
			})
		}()
	}
	wg.Wait()
	fmt.Printf("\n5个并发请求，实际扣款 %d 次\n\n", execCount)

	// 场景三：不同幂等键各自独立执行
	fmt.Println("=== 场景三：不同幂等键各自独立执行 ===")
	store3 := NewStore()
	var wg2 sync.WaitGroup
	for _, item := range []string{"A", "B"} {
		wg2.Add(1)
		item := item
		go func() {
			defer wg2.Done()
			r, _ := CallWithIdempotency(store3, "order-"+item, func() (interface{}, error) {
				return createOrder("item" + item)
			})
			fmt.Printf("  [完成] key=order-%s result=%v\n", item, r)
		}()
	}
	wg2.Wait()
	fmt.Println("\n两个不同键各自执行一次，互不干扰")
}
