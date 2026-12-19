package main

import (
	"context"
	"fmt"
	"time"
)

// simulateTool 模拟一个需要耗时的工具调用
func simulateTool(ctx context.Context, name string, workDuration time.Duration) (string, error) {
	done := make(chan struct{})
	var result string

	go func() {
		time.Sleep(workDuration)
		result = fmt.Sprintf("[%s] 执行完成，耗时 %v", name, workDuration)
		close(done)
	}()

	select {
	case <-done:
		return result, nil
	case <-ctx.Done():
		return "", fmt.Errorf("[%s] 被取消: %w", name, ctx.Err())
	}
}

// runTask 整体任务：用同一个 Deadline context 串行调用三个工具
func runTask(deadline time.Duration, toolDurations []time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), deadline)
	defer cancel()

	fmt.Printf("\n--- 整体 Deadline: %v ---\n", deadline)
	start := time.Now()

	for i, d := range toolDurations {
		name := fmt.Sprintf("tool-%d", i+1)

		if dl, ok := ctx.Deadline(); ok {
			remaining := time.Until(dl)
			fmt.Printf("[%s] 剩余时间: %v，预计耗时: %v\n", name, remaining.Round(time.Millisecond), d)
		}

		result, err := simulateTool(ctx, name, d)
		if err != nil {
			fmt.Printf("[%s] 失败: %v（总耗时 %v）\n", name, err, time.Since(start).Round(time.Millisecond))
			return
		}
		fmt.Println(result)
	}

	fmt.Printf("任务完成，总耗时: %v\n", time.Since(start).Round(time.Millisecond))
}

func main() {
	// 场景一：整体 Deadline 充足，三个工具全部完成
	runTask(
		3*time.Second,
		[]time.Duration{300 * time.Millisecond, 400 * time.Millisecond, 300 * time.Millisecond},
	)

	// 场景二：整体 Deadline 不足，第三个工具被截断
	runTask(
		800*time.Millisecond,
		[]time.Duration{300 * time.Millisecond, 300 * time.Millisecond, 400 * time.Millisecond},
	)

	// 场景三：工具2 给自己加了更紧的子超时（200ms），工具本身需要 500ms，子超时先到
	fmt.Println("\n--- 整体 Deadline: 2s，工具2 子超时: 200ms ---")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	r1, _ := simulateTool(ctx, "tool-1", 200*time.Millisecond)
	fmt.Println(r1)

	ctx2, cancel2 := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel2()
	r2, err2 := simulateTool(ctx2, "tool-2(子超时200ms)", 500*time.Millisecond)
	if err2 != nil {
		fmt.Printf("tool-2 失败: %v\n", err2)
	} else {
		fmt.Println(r2)
	}

	r3, _ := simulateTool(ctx, "tool-3", 200*time.Millisecond)
	fmt.Println(r3)
}
