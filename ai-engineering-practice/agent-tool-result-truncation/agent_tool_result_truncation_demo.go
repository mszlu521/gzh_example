package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Truncated 是一次工具结果经过截断保护后的结果
type Truncated struct {
	Content    string
	Truncated  bool
	OrigBytes  int
	FinalBytes int
}

// headBytes 取 s 开头不超过 n 字节，且保证不切断 UTF-8 字符
func headBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// tailBytes 取 s 末尾不超过 n 字节，且保证从完整 UTF-8 字符开始
func tailBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	start := len(s) - n
	for start < len(s) && !utf8.RuneStart(s[start]) {
		start++
	}
	return s[start:]
}

// 给省略标记预留的字节数
const markerReserve = 96

// Truncate 超过 maxBytes 的结果保留头 60% + 尾 40%，中间用省略标记替代
func Truncate(content string, maxBytes int) Truncated {
	if len(content) <= maxBytes {
		return Truncated{Content: content, Truncated: false, OrigBytes: len(content), FinalBytes: len(content)}
	}
	budget := maxBytes - markerReserve
	if budget < 0 {
		budget = 0
	}
	headBudget := budget * 6 / 10
	tailBudget := budget - headBudget
	head := headBytes(content, headBudget)
	tail := tailBytes(content, tailBudget)
	omitted := len(content) - len(head) - len(tail)
	marker := fmt.Sprintf("\n...[中间省略 %d 字节，原长 %d 字节]...\n", omitted, len(content))
	out := head + marker + tail
	return Truncated{Content: out, Truncated: true, OrigBytes: len(content), FinalBytes: len(out)}
}

// Summarizer 把被省略的中间段压缩成摘要
type Summarizer func(middle string) string

// TruncateWithSummary 和 Truncate 思路相同，但省略的中间段交给摘要器压缩后放回，
// 信息损失比直接丢弃小得多
func TruncateWithSummary(content string, maxBytes int, summarize Summarizer) Truncated {
	if len(content) <= maxBytes {
		return Truncated{Content: content, Truncated: false, OrigBytes: len(content), FinalBytes: len(content)}
	}
	budget := maxBytes - markerReserve
	if budget < 0 {
		budget = 0
	}
	headBudget := budget * 5 / 10
	tailBudget := budget * 3 / 10
	summaryBudget := budget - headBudget - tailBudget
	head := headBytes(content, headBudget)
	tail := tailBytes(content, tailBudget)
	middle := content[len(head) : len(content)-len(tail)]
	summary := headBytes(summarize(middle), summaryBudget)
	out := head + fmt.Sprintf("\n...[中间 %d 字节压缩为摘要]...\n", len(middle)) + summary +
		"\n...[摘要结束]...\n" + tail
	return Truncated{Content: out, Truncated: true, OrigBytes: len(content), FinalBytes: len(out)}
}

// ToolResult 是一次工具调用的原始返回
type ToolResult struct {
	ToolName string
	Content  string
}

// FitMany 多个工具结果共享一个总字节预算：按顺序均分剩余预算，前面的先用
func FitMany(results []ToolResult, totalBudget int) []Truncated {
	out := make([]Truncated, len(results))
	remaining := totalBudget
	for i, r := range results {
		share := remaining / (len(results) - i)
		tr := Truncate(r.Content, share)
		out[i] = tr
		remaining -= tr.FinalBytes
	}
	return out
}

// fakeSummarize 模拟模型对中间段做摘要：这里只提取行数和首尾行
func fakeSummarize(middle string) string {
	lines := strings.Split(strings.TrimSpace(middle), "\n")
	first := strings.TrimSpace(lines[0])
	last := strings.TrimSpace(lines[len(lines)-1])
	return fmt.Sprintf("中间共 %d 行，起始「%s」，结束「%s」", len(lines), first, last)
}

// makeLines 生成指定行数的中文示例数据
func makeLines(prefix string, n int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "%s 第%02d行: 这是一条用于演示截断的示例数据，包含中文和标点。\n", prefix, i)
	}
	return b.String()
}

func main() {
	// ---------- 场景一：小结果原样通过 ----------
	fmt.Println("=== 场景一：小结果原样通过 ===")
	small := "检索到 3 篇相关文档：\n1. Go 并发模式\n2. 上下文管理\n3. 工具调用设计\n"
	tr := Truncate(small, 1200)
	fmt.Printf("工具 search_docs 返回 %d 字节（预算 1200 字节）→ 截断=%v，最终 %d 字节\n",
		tr.OrigBytes, tr.Truncated, tr.FinalBytes)
	fmt.Println(tr.Content)

	// ---------- 场景二：大结果头尾保留 + 中间省略标记 ----------
	fmt.Println("=== 场景二：大结果保留头尾，中间用省略标记替代 ===")
	big := makeLines("log", 60)
	tr = Truncate(big, 600)
	fmt.Printf("工具 query_logs 返回 %d 字节（预算 600 字节）→ 截断=%v，最终 %d 字节\n",
		tr.OrigBytes, tr.Truncated, tr.FinalBytes)
	fmt.Println("--- 截断后内容 ---")
	fmt.Println(tr.Content)
	fmt.Println("--- 内容结束 ---")

	// ---------- 场景三：省略的中间段交给摘要器 ----------
	fmt.Println("=== 场景三：中间段压缩成摘要，而不是直接丢弃 ===")
	fileContent := makeLines("file", 50)
	tr = TruncateWithSummary(fileContent, 900, fakeSummarize)
	fmt.Printf("工具 read_file 返回 %d 字节（预算 900 字节）→ 截断=%v，最终 %d 字节\n",
		tr.OrigBytes, tr.Truncated, tr.FinalBytes)
	fmt.Println("--- 截断后内容 ---")
	fmt.Println(tr.Content)
	fmt.Println("--- 内容结束 ---")

	// ---------- 场景四：多个工具结果共享一个总预算 ----------
	fmt.Println("=== 场景四：多个工具结果共享总预算 1500 字节 ===")
	results := []ToolResult{
		{"search_docs", makeLines("doc", 4)},
		{"query_db", makeLines("row", 30)},
		{"read_file", makeLines("file", 20)},
		{"fetch_url", makeLines("web", 10)},
	}
	fitted := FitMany(results, 1500)
	totalFinal := 0
	for i, tr := range fitted {
		fmt.Printf("  %d. %-12s 原长 %5d 字节 → 最终 %4d 字节 截断=%v\n",
			i+1, results[i].ToolName, tr.OrigBytes, tr.FinalBytes, tr.Truncated)
		totalFinal += tr.FinalBytes
	}
	fmt.Printf("  合计：%d 字节（总预算 1500 字节）\n", totalFinal)
}
