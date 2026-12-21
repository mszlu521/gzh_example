package main

import (
	"container/heap"
	"context"
	"fmt"
	"sync"
	"time"
)

// Priority 优先级常量，数值越大越优先
type Priority int

const (
	PriorityLow    Priority = 1
	PriorityNormal Priority = 5
	PriorityHigh   Priority = 10
)

func (p Priority) String() string {
	switch p {
	case PriorityLow:
		return "Low"
	case PriorityNormal:
		return "Normal"
	case PriorityHigh:
		return "High"
	default:
		return fmt.Sprintf("Priority(%d)", int(p))
	}
}

// ToolRequest 工具调用请求
type ToolRequest struct {
	ID         int
	Name       string
	Priority   Priority
	Work       time.Duration
	Result     chan string
	EnqueuedAt time.Time
}

// priorityQueue 实现 heap.Interface（最大堆）
type priorityQueue []*ToolRequest

func (pq priorityQueue) Len() int            { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool  { return pq[i].Priority > pq[j].Priority }
func (pq priorityQueue) Swap(i, j int)       { pq[i], pq[j] = pq[j], pq[i] }
func (pq *priorityQueue) Push(x any)         { *pq = append(*pq, x.(*ToolRequest)) }
func (pq *priorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*pq = old[:n-1]
	return item
}

// Dispatcher 优先级队列调度器
type Dispatcher struct {
	pq      priorityQueue
	mu      sync.Mutex
	cond    *sync.Cond
	workers int
	stopped bool
}

func NewDispatcher(workers int) *Dispatcher {
	d := &Dispatcher{
		pq:      make(priorityQueue, 0),
		workers: workers,
	}
	d.cond = sync.NewCond(&d.mu)
	heap.Init(&d.pq)
	return d
}

func (d *Dispatcher) Submit(req *ToolRequest) {
	d.mu.Lock()
	req.EnqueuedAt = time.Now()
	heap.Push(&d.pq, req)
	d.cond.Signal()
	d.mu.Unlock()
}

func (d *Dispatcher) Start(ctx context.Context) {
	for i := 0; i < d.workers; i++ {
		workerID := i + 1
		go func() {
			for {
				d.mu.Lock()
				for d.pq.Len() == 0 && !d.stopped {
					d.cond.Wait()
				}
				if d.stopped && d.pq.Len() == 0 {
					d.mu.Unlock()
					return
				}
				req := heap.Pop(&d.pq).(*ToolRequest)
				d.mu.Unlock()

				waitTime := time.Since(req.EnqueuedAt).Round(time.Millisecond)
				fmt.Printf("[Worker%d] 开始处理 #%d %s (priority=%s, 等待=%v)\n",
					workerID, req.ID, req.Name, req.Priority, waitTime)

				select {
				case <-time.After(req.Work):
					result := fmt.Sprintf("#%d %s 完成 (耗时%v)", req.ID, req.Name, req.Work)
					req.Result <- result
				case <-ctx.Done():
					req.Result <- fmt.Sprintf("#%d %s 被取消", req.ID, req.Name)
				}
			}
		}()
	}
}

func (d *Dispatcher) Stop() {
	d.mu.Lock()
	d.stopped = true
	d.cond.Broadcast()
	d.mu.Unlock()
}

func main() {
	ctx := context.Background()
	dispatcher := NewDispatcher(2)
	dispatcher.Start(ctx)

	start := time.Now()

	requests := []struct {
		name     string
		priority Priority
		work     time.Duration
	}{
		{"批量分析-1", PriorityLow, 300 * time.Millisecond},
		{"批量分析-2", PriorityLow, 300 * time.Millisecond},
		{"批量分析-3", PriorityLow, 300 * time.Millisecond},
		{"常规查询-1", PriorityNormal, 200 * time.Millisecond},
		{"常规查询-2", PriorityNormal, 200 * time.Millisecond},
		{"实时对话-1", PriorityHigh, 150 * time.Millisecond},
		{"实时对话-2", PriorityHigh, 150 * time.Millisecond},
		{"紧急告警-1", PriorityHigh, 100 * time.Millisecond},
	}

	results := make([]chan string, len(requests))
	for i, r := range requests {
		results[i] = make(chan string, 1)
		req := &ToolRequest{
			ID:       i + 1,
			Name:     r.name,
			Priority: r.priority,
			Work:     r.work,
			Result:   results[i],
		}
		dispatcher.Submit(req)
		fmt.Printf("[提交] #%d %s (priority=%s)\n", i+1, r.name, r.priority)
		time.Sleep(10 * time.Millisecond)
	}

	fmt.Println("\n--- 等待所有结果 ---")
	for _, ch := range results {
		result := <-ch
		fmt.Printf("[完成] %s (距提交 %v)\n", result, time.Since(start).Round(time.Millisecond))
	}

	dispatcher.Stop()
	fmt.Printf("\n全部完成，总耗时: %v\n", time.Since(start).Round(time.Millisecond))
}
