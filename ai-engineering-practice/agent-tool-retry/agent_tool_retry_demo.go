// 给 AI Agent 的工具调用加上超时、重试（指数退避）和兜底。
//
// 场景：Agent 要调用一个外部检索工具，这个工具不稳定——偶尔超时，
// 偶尔返回格式不对的结果。目标是让 callToolWithRetry 这层把这些
// 波动挡住，返回给上层（负责决策的大模型）的永远是一个结构清楚的
// 结果：成功就是成功，失败就明确说失败并给兜底内容，不能让一个
// 原始 error 直接往上抛。
package main

import (
	"fmt"
	"time"
)

type attemptState struct {
	count int
}

type toolResult struct {
	Status string
	Data   string
}

// flakySearchTool 模拟一个不稳定的外部检索工具：
// 第1、2次调用超时，第3次返回结构不对的结果，第4次才成功。
func flakySearchTool(query string, state *attemptState) (toolResult, error) {
	state.count++
	switch state.count {
	case 1, 2:
		return toolResult{}, fmt.Errorf("工具调用超时（模拟网络延迟）")
	case 3:
		return toolResult{Status: "error"}, nil
	default:
		return toolResult{Status: "ok", Data: fmt.Sprintf("关于『%s』检索到 3 条结果", query)}, nil
	}
}

type callOutcome struct {
	OK           bool
	Attempts     int
	Result       string
	UsedFallback bool
	Log          []string
}

// callToolWithRetry：maxRetries=3 表示首次调用失败后最多再重试3次，
// 总共给够4次机会；每次重试前的等待时间按2的幂次翻倍（指数退避）。
// 全程不向外返回裸 error，所有情况最后都收口成同一种结构。
func callToolWithRetry(
	toolFn func(string, *attemptState) (toolResult, error),
	query string,
	maxRetries int,
	baseDelay time.Duration,
	fallback string,
) callOutcome {
	state := &attemptState{}
	var log []string
	for attempt := 1; attempt <= maxRetries+1; attempt++ {
		start := time.Now()
		result, err := toolFn(query, state)
		elapsed := time.Since(start)
		switch {
		case err != nil:
			log = append(log, fmt.Sprintf("第%d次调用超时：%v", attempt, err))
		case result.Status == "ok":
			log = append(log, fmt.Sprintf("第%d次调用成功，耗时%.3fs", attempt, elapsed.Seconds()))
			return callOutcome{OK: true, Attempts: attempt, Result: result.Data, UsedFallback: false, Log: log}
		default:
			log = append(log, fmt.Sprintf("第%d次调用返回异常结构：%+v", attempt, result))
		}
		if attempt <= maxRetries {
			delay := baseDelay * time.Duration(1<<(attempt-1))
			log = append(log, fmt.Sprintf("等待%.2fs后重试", delay.Seconds()))
			time.Sleep(delay)
		}
	}
	log = append(log, "已达最大重试次数，启用兜底返回")
	return callOutcome{OK: false, Attempts: maxRetries + 1, Result: fallback, UsedFallback: true, Log: log}
}

func printOutcome(o callOutcome) {
	for _, line := range o.Log {
		fmt.Println(line)
	}
	fmt.Println("ok =", o.OK, "/ 使用兜底 =", o.UsedFallback)
	fmt.Println("返回给上层(大模型)的内容：", o.Result)
}

func main() {
	fallback := "工具暂不可用，请改用人工检索或稍后重试"

	fmt.Println("== 场景一：重试次数够用（maxRetries=3） ==")
	printOutcome(callToolWithRetry(flakySearchTool, "RAG 召回率低怎么排查", 3, 200*time.Millisecond, fallback))

	fmt.Println()
	fmt.Println("== 场景二：重试次数不够（maxRetries=2，工具第4次才成功） ==")
	printOutcome(callToolWithRetry(flakySearchTool, "RAG 召回率低怎么排查", 2, 200*time.Millisecond, fallback))
}
