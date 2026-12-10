package main

import (
	"fmt"
	"strings"
)

type Message struct {
	Role    string // "user" | "assistant" | "system" | "summary"
	Content string
}

// ContextWindow 管理 Agent 的对话上下文。
// maxRounds：超过这个轮数时触发压缩。
// keepRecent：压缩后保留最近多少轮的原始记录。
// summarize：把一批消息压缩成摘要的函数（真实项目里调用 LLM，这里用模拟实现）。
type ContextWindow struct {
	messages   []Message
	maxRounds  int
	keepRecent int
	summarize  func(msgs []Message) string
}

func NewContextWindow(maxRounds, keepRecent int, summarize func([]Message) string) *ContextWindow {
	return &ContextWindow{
		maxRounds:  maxRounds,
		keepRecent: keepRecent,
		summarize:  summarize,
	}
}

// Add 追加一条消息，追加后检查是否需要压缩。
func (cw *ContextWindow) Add(role, content string) {
	cw.messages = append(cw.messages, Message{Role: role, Content: content})
	cw.maybeCompress()
}

// Messages 返回当前上下文的完整消息列表（供调用模型时使用）。
func (cw *ContextWindow) Messages() []Message {
	return cw.messages
}

// roundCount 统计当前上下文里有多少个 user 消息（即对话轮次数）。
func (cw *ContextWindow) roundCount() int {
	count := 0
	for _, m := range cw.messages {
		if m.Role == "user" {
			count++
		}
	}
	return count
}

// maybeCompress 检查是否超出 maxRounds，超出则把最早的若干轮压缩成摘要。
func (cw *ContextWindow) maybeCompress() {
	if cw.roundCount() <= cw.maxRounds {
		return
	}

	// 找到需要保留的最近 keepRecent 轮的起始位置
	userSeen := 0
	splitIdx := len(cw.messages)
	for i := len(cw.messages) - 1; i >= 0; i-- {
		if cw.messages[i].Role == "user" {
			userSeen++
			if userSeen == cw.keepRecent {
				splitIdx = i
				break
			}
		}
	}

	// 把 splitIdx 之前的消息（排除已有的 summary 消息）压缩成摘要
	toCompress := []Message{}
	existingSummary := ""
	for _, m := range cw.messages[:splitIdx] {
		if m.Role == "summary" {
			existingSummary = m.Content
		} else {
			toCompress = append(toCompress, m)
		}
	}

	if len(toCompress) == 0 {
		return
	}

	summaryText := cw.summarize(toCompress)
	if existingSummary != "" {
		summaryText = existingSummary + " | " + summaryText
	}

	// 重新组装：summary 在最前，后面跟最近 keepRecent 轮的原始记录
	newMessages := []Message{{Role: "summary", Content: summaryText}}
	newMessages = append(newMessages, cw.messages[splitIdx:]...)
	cw.messages = newMessages

	fmt.Printf("[上下文压缩] 触发压缩：当前轮次超出 %d，保留最近 %d 轮，历史已压缩为摘要\n",
		cw.maxRounds, cw.keepRecent)
}

func mockSummarize(msgs []Message) string {
	topics := []string{}
	for _, m := range msgs {
		if m.Role == "user" && len(m.Content) > 0 {
			s := m.Content
			if len([]rune(s)) > 20 {
				s = string([]rune(s)[:20]) + "…"
			}
			topics = append(topics, s)
		}
	}
	return fmt.Sprintf("【历史摘要】讨论了：%s", strings.Join(topics, "；"))
}

func main() {
	cw := NewContextWindow(5, 3, mockSummarize)

	conversations := []struct{ user, assistant string }{
		{"什么是RAG？", "RAG是检索增强生成，先检索再生成。"},
		{"RAG的召回率怎么提升？", "可以用混合检索：向量+BM25结合。"},
		{"重排序有什么用？", "Rerank用cross-encoder对候选结果精排，提升精度。"},
		{"Agent和RAG有什么区别？", "RAG是单次检索生成；Agent可以多步推理、调用工具。"},
		{"Agent的记忆怎么设计？", "分短期/长期/情节三层，分别对应上下文窗口/向量库/事件记录。"},
		{"熔断器在Agent里怎么用？", "工具调用失败超阈值后开路，冷却后半开探测恢复。"},
		{"限流和熔断有什么区别？", "限流控制调用节奏防止打爆下游；熔断是下游已挂时快速失败。"},
		{"上下文压缩有哪些方案？", "滑动窗口、摘要压缩、或两者结合。"},
		{"摘要压缩有什么缺点？", "需要额外调用LLM生成摘要，增加延迟和成本。"},
		{"什么时候用滑动窗口更合适？", "对延迟敏感、历史信息不重要的场景更适合滑动窗口。"},
	}

	for i, c := range conversations {
		fmt.Printf("\n--- 第%d轮 ---\n", i+1)
		cw.Add("user", c.user)
		cw.Add("assistant", c.assistant)
		fmt.Printf("当前消息数：%d，轮次数：%d\n", len(cw.Messages()), cw.roundCount())
	}

	fmt.Println("\n=== 最终上下文结构 ===")
	for i, m := range cw.Messages() {
		preview := m.Content
		if len([]rune(preview)) > 40 {
			preview = string([]rune(preview)[:40]) + "…"
		}
		fmt.Printf("[%d] [%s] %s\n", i, m.Role, preview)
	}
}
