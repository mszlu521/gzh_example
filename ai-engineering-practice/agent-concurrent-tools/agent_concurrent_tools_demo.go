package main

import (
	"context"
	"fmt"
	"time"
)

type ToolCall struct {
	Name   string
	Params map[string]string
}

type ToolResult struct {
	Name    string
	Result  string
	Err     error
	Elapsed time.Duration
}

func callToolsConcurrently(ctx context.Context, calls []ToolCall, executor func(ctx context.Context, call ToolCall) (string, error)) []ToolResult {
	resultCh := make(chan ToolResult, len(calls))

	for _, call := range calls {
		call := call
		go func() {
			start := time.Now()
			result, err := executor(ctx, call)
			resultCh <- ToolResult{
				Name:    call.Name,
				Result:  result,
				Err:     err,
				Elapsed: time.Since(start),
			}
		}()
	}

	results := make([]ToolResult, 0, len(calls))
	for range calls {
		results = append(results, <-resultCh)
	}
	return results
}

func mockExecutor(ctx context.Context, call ToolCall) (string, error) {
	delays := map[string]time.Duration{
		"search":  120 * time.Millisecond,
		"weather": 80 * time.Millisecond,
		"news":    200 * time.Millisecond,
		"stock":   150 * time.Millisecond,
	}
	delay, ok := delays[call.Name]
	if !ok {
		delay = 100 * time.Millisecond
	}

	select {
	case <-time.After(delay):
		return fmt.Sprintf("[%s] result for params=%v", call.Name, call.Params), nil
	case <-ctx.Done():
		return "", fmt.Errorf("%s: timeout", call.Name)
	}
}

func main() {
	calls := []ToolCall{
		{Name: "search", Params: map[string]string{"q": "Go并发模型"}},
		{Name: "weather", Params: map[string]string{"city": "北京"}},
		{Name: "news", Params: map[string]string{"topic": "AI"}},
		{Name: "stock", Params: map[string]string{"symbol": "NVDA"}},
	}

	// 场景一：超时充足，所有工具都能完成
	fmt.Println("=== 场景一：超时500ms（所有工具均可完成）===")
	ctx1, cancel1 := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel1()
	start1 := time.Now()
	results1 := callToolsConcurrently(ctx1, calls, mockExecutor)
	fmt.Printf("总耗时：%v（串行预估：%v）\n", time.Since(start1).Round(time.Millisecond), 550*time.Millisecond)
	for _, r := range results1 {
		if r.Err != nil {
			fmt.Printf("  %-8s 失败: %v\n", r.Name, r.Err)
		} else {
			fmt.Printf("  %-8s 完成(%v): %s\n", r.Name, r.Elapsed.Round(time.Millisecond), r.Result)
		}
	}

	fmt.Println()

	// 场景二：超时过短，慢工具超时失败
	fmt.Println("=== 场景二：超时100ms（news/stock超时）===")
	ctx2, cancel2 := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel2()
	start2 := time.Now()
	results2 := callToolsConcurrently(ctx2, calls, mockExecutor)
	fmt.Printf("总耗时：%v\n", time.Since(start2).Round(time.Millisecond))
	for _, r := range results2 {
		if r.Err != nil {
			fmt.Printf("  %-8s 失败: %v\n", r.Name, r.Err)
		} else {
			fmt.Printf("  %-8s 完成(%v): %s\n", r.Name, r.Elapsed.Round(time.Millisecond), r.Result)
		}
	}
}
