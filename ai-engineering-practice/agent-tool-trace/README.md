package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"
)

// ---- TraceID/SpanID 管理 ----

type ctxKey string

const traceIDKey ctxKey = "trace_id"

func withTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey, traceID)
}

func traceIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(traceIDKey).(string); ok {
		return v
	}
	return "unknown"
}

func newTraceID() string {
	b := make([]byte, 4)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func newSpanID() string {
	b := make([]byte, 2)
	rand.Read(b)
	return fmt.Sprintf("s%x", b)
}

// ---- 结构化日志记录 ----

type ToolCallRecord struct {
	TraceID   string
	SpanID    string
	Tool      string
	Input     interface{}
	Output    interface{}
	StartTime time.Time
	Duration  time.Duration
	Err       error
	Extra     map[string]interface{}
}

type Tracer struct {
	mu      sync.Mutex
	records map[string][]ToolCallRecord // traceID -> records
}

func NewTracer() *Tracer {
	return &Tracer{records: make(map[string][]ToolCallRecord)}
}

func truncateJSON(v interface{}, maxLen int) string {
	b, _ := json.Marshal(v)
	s := string(b)
	if len(s) > maxLen {
		return s[:maxLen] + "...(truncated)"
	}
	return s
}

func (t *Tracer) log(event string, r ToolCallRecord) {
	status := "✓"
	detail := ""
	if r.Err != nil {
		status = "✗"
		detail = fmt.Sprintf(" error=%q", r.Err.Error())
	} else if r.Output != nil {
		detail = fmt.Sprintf(" output=%s", truncateJSON(r.Output, 80))
	}
	durationStr := ""
	if r.Duration > 0 {
		durationStr = fmt.Sprintf(" duration=%dms", r.Duration.Milliseconds())
	}
	inputStr := truncateJSON(r.Input, 60)
	fmt.Printf("[%-16s] %s trace=%-8s span=%-6s tool=%-12s input=%s%s%s\n",
		event, status, r.TraceID, r.SpanID, r.Tool, inputStr, durationStr, detail)
}

func (t *Tracer) Call(ctx context.Context, toolName string, input interface{}, fn func() (interface{}, error)) (interface{}, error) {
	traceID := traceIDFromContext(ctx)
	spanID := newSpanID()
	start := time.Now()

	t.log("tool_call_start", ToolCallRecord{
		TraceID: traceID, SpanID: spanID, Tool: toolName, Input: input, StartTime: start,
	})

	result, err := fn()
	duration := time.Since(start)

	record := ToolCallRecord{
		TraceID: traceID, SpanID: spanID, Tool: toolName,
		Input: input, Output: result, StartTime: start,
		Duration: duration, Err: err,
	}

	event := "tool_call_success"
	if err != nil {
		event = "tool_call_error "
	}
	t.log(event, record)

	t.mu.Lock()
	t.records[traceID] = append(t.records[traceID], record)
	t.mu.Unlock()

	return result, err
}

func (t *Tracer) Summary(traceID string) {
	t.mu.Lock()
	records := t.records[traceID]
	t.mu.Unlock()

	var total time.Duration
	success, failure := 0, 0
	for _, r := range records {
		total += r.Duration
		if r.Err != nil {
			failure++
		} else {
			success++
		}
	}
	fmt.Printf("链路 %s 汇总：%d 次调用，总耗时 %dms，成功 %d，失败 %d\n\n",
		traceID, len(records), total.Milliseconds(), success, failure)
}

// ---- 模拟工具 ----

func searchTool(query string) (interface{}, error) {
	time.Sleep(102 * time.Millisecond)
	return map[string]interface{}{"results": []string{"北京", "晴", "12°C"}}, nil
}

func weatherTool(city string) (interface{}, error) {
	time.Sleep(85 * time.Millisecond)
	return map[string]interface{}{"temp": 12, "condition": "晴"}, nil
}

func calculateTool(expr string) (interface{}, error) {
	time.Sleep(1 * time.Millisecond)
	return map[string]interface{}{"result": 53.6}, nil
}

func searchFailTool(query string) (interface{}, error) {
	time.Sleep(201 * time.Millisecond)
	return nil, fmt.Errorf("timeout: context deadline exceeded")
}

func searchV2Tool(query string) (interface{}, error) {
	time.Sleep(134 * time.Millisecond)
	return map[string]interface{}{"results": []string{"沪指预计震荡"}}, nil
}

func translateTool(text, to string) (interface{}, error) {
	time.Sleep(95 * time.Millisecond)
	return map[string]interface{}{"result": "你好"}, nil
}

func summarizeTool(text string) (interface{}, error) {
	time.Sleep(78 * time.Millisecond)
	return map[string]interface{}{"summary": "这是一段摘要"}, nil
}

// ---- 场景演示 ----

func main() {
	tracer := NewTracer()

	// 场景一：正常链路（search → weather → calculate）
	fmt.Println("=== 场景一：正常链路（search → weather → calculate 三步） ===")
	ctx1 := withTraceID(context.Background(), newTraceID())
	traceID1 := traceIDFromContext(ctx1)

	tracer.Call(ctx1, "search", map[string]string{"query": "北京今日天气"},
		func() (interface{}, error) { return searchTool("北京今日天气") })

	tracer.Call(ctx1, "weather", map[string]string{"city": "北京"},
		func() (interface{}, error) { return weatherTool("北京") })

	tracer.Call(ctx1, "calculate", map[string]string{"expr": "12*1.8+32"},
		func() (interface{}, error) { return calculateTool("12*1.8+32") })

	tracer.Summary(traceID1)

	// 场景二：含失败调用的链路（search 失败，fallback 到 search_v2）
	fmt.Println("=== 场景二：含失败调用的链路（search 失败，fallback 到 search_v2） ===")
	ctx2 := withTraceID(context.Background(), newTraceID())
	traceID2 := traceIDFromContext(ctx2)

	_, err := tracer.Call(ctx2, "search", map[string]string{"query": "上海明日股市"},
		func() (interface{}, error) { return searchFailTool("上海明日股市") })

	if err != nil {
		tracer.Call(ctx2, "search_v2", map[string]string{"query": "上海明日股市"},
			func() (interface{}, error) { return searchV2Tool("上海明日股市") })
	}

	tracer.Summary(traceID2)

	// 场景三：两条并发链路（TraceID 不串）
	fmt.Println("=== 场景三：两条并发链路（TraceID 不串） ===")
	ctx3 := withTraceID(context.Background(), newTraceID())
	ctx4 := withTraceID(context.Background(), newTraceID())
	traceID3 := traceIDFromContext(ctx3)
	traceID4 := traceIDFromContext(ctx4)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		tracer.Call(ctx3, "translate", map[string]string{"text": "hello", "to": "zh"},
			func() (interface{}, error) { return translateTool("hello", "zh") })
	}()
	go func() {
		defer wg.Done()
		tracer.Call(ctx4, "summarize", map[string]string{"text": strings.Repeat("x", 20)},
			func() (interface{}, error) { return summarizeTool(strings.Repeat("x", 20)) })
	}()
	wg.Wait()

	tracer.Summary(traceID3)
	tracer.Summary(traceID4)
}
