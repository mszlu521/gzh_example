package main

import (
	"context"
	"fmt"
	"strings"
)

// ToolCallRequest 工具调用请求
type ToolCallRequest struct {
	ToolName string
	Params   map[string]any
	DryRun   bool
}

// ToolCallResult 工具调用结果
type ToolCallResult struct {
	DryRun      bool
	Preview     string
	Result      string
	SideEffects []string
	Err         error
}

// Tool 工具接口：每个工具实现 DryRun 和 Execute 两条路径
type Tool interface {
	DryRun(ctx context.Context, params map[string]any) ToolCallResult
	Execute(ctx context.Context, params map[string]any) ToolCallResult
}

// ToolRunner 执行器：统一路由 DryRun/真实调用
type ToolRunner struct {
	tools map[string]Tool
}

func NewToolRunner() *ToolRunner {
	return &ToolRunner{tools: make(map[string]Tool)}
}

func (r *ToolRunner) Register(name string, t Tool) {
	r.tools[name] = t
}

func (r *ToolRunner) Call(ctx context.Context, req ToolCallRequest) ToolCallResult {
	tool, ok := r.tools[req.ToolName]
	if !ok {
		return ToolCallResult{Err: fmt.Errorf("工具不存在: %s", req.ToolName)}
	}
	if req.DryRun {
		return tool.DryRun(ctx, req.Params)
	}
	return tool.Execute(ctx, req.Params)
}

// --- 工具一：发送邮件 ---

type EmailTool struct{}

func (e *EmailTool) DryRun(_ context.Context, params map[string]any) ToolCallResult {
	to, _ := params["to"].(string)
	subject, _ := params["subject"].(string)
	body, _ := params["body"].(string)
	if to == "" || subject == "" {
		return ToolCallResult{
			DryRun: true,
			Err:    fmt.Errorf("缺少必填字段: to 或 subject"),
		}
	}
	preview := fmt.Sprintf("将向 %s 发送邮件，主题：%s，正文长度：%d 字符", to, subject, len(body))
	return ToolCallResult{
		DryRun:      true,
		Preview:     preview,
		SideEffects: []string{"邮件发送（不可撤销）", "对方邮箱将收到通知"},
	}
}

func (e *EmailTool) Execute(_ context.Context, params map[string]any) ToolCallResult {
	to, _ := params["to"].(string)
	subject, _ := params["subject"].(string)
	return ToolCallResult{
		DryRun: false,
		Result: fmt.Sprintf("邮件已发送至 %s，主题：%s", to, subject),
	}
}

// --- 工具二：删除数据库记录 ---

type DeleteRecordTool struct {
	db map[string]string
}

func NewDeleteRecordTool() *DeleteRecordTool {
	return &DeleteRecordTool{
		db: map[string]string{
			"user-001": "张三",
			"user-002": "李四",
			"user-003": "王五",
		},
	}
}

func (d *DeleteRecordTool) DryRun(_ context.Context, params map[string]any) ToolCallResult {
	id, _ := params["id"].(string)
	if id == "" {
		return ToolCallResult{DryRun: true, Err: fmt.Errorf("缺少必填字段: id")}
	}
	name, exists := d.db[id]
	if !exists {
		return ToolCallResult{
			DryRun:  true,
			Preview: fmt.Sprintf("记录 %s 不存在，执行后无任何变化", id),
		}
	}
	return ToolCallResult{
		DryRun:      true,
		Preview:     fmt.Sprintf("将删除记录 id=%s，姓名=%s", id, name),
		SideEffects: []string{"数据库记录永久删除（不可恢复）", "关联外键记录可能受影响"},
	}
}

func (d *DeleteRecordTool) Execute(_ context.Context, params map[string]any) ToolCallResult {
	id, _ := params["id"].(string)
	name, exists := d.db[id]
	if !exists {
		return ToolCallResult{DryRun: false, Result: fmt.Sprintf("记录 %s 不存在", id)}
	}
	delete(d.db, id)
	return ToolCallResult{
		DryRun: false,
		Result: fmt.Sprintf("已删除记录 id=%s，姓名=%s", id, name),
	}
}

// --- 打印工具调用结果 ---

func printResult(label string, res ToolCallResult) {
	fmt.Printf("\n=== %s ===\n", label)
	if res.Err != nil {
		fmt.Printf("错误: %v\n", res.Err)
		return
	}
	if res.DryRun {
		fmt.Printf("[DRY-RUN] 预览: %s\n", res.Preview)
		if len(res.SideEffects) > 0 {
			fmt.Printf("[DRY-RUN] 副作用: %s\n", strings.Join(res.SideEffects, " | "))
		}
	} else {
		fmt.Printf("[EXECUTE] 结果: %s\n", res.Result)
	}
}

func main() {
	ctx := context.Background()
	runner := NewToolRunner()
	runner.Register("send_email", &EmailTool{})
	runner.Register("delete_record", NewDeleteRecordTool())

	// 场景一：邮件 Dry-Run（参数合法）
	printResult("邮件 Dry-Run（合法参数）", runner.Call(ctx, ToolCallRequest{
		ToolName: "send_email",
		Params:   map[string]any{"to": "user@example.com", "subject": "账单通知", "body": "您本月账单金额为 ￥299"},
		DryRun:   true,
	}))

	// 场景二：邮件 Dry-Run（缺少 subject）
	printResult("邮件 Dry-Run（缺少 subject）", runner.Call(ctx, ToolCallRequest{
		ToolName: "send_email",
		Params:   map[string]any{"to": "user@example.com"},
		DryRun:   true,
	}))

	// 场景三：邮件真实执行
	printResult("邮件真实执行", runner.Call(ctx, ToolCallRequest{
		ToolName: "send_email",
		Params:   map[string]any{"to": "user@example.com", "subject": "账单通知", "body": "您本月账单金额为 ￥299"},
		DryRun:   false,
	}))

	// 场景四：删除记录 Dry-Run（记录存在）
	printResult("删除记录 Dry-Run（记录存在）", runner.Call(ctx, ToolCallRequest{
		ToolName: "delete_record",
		Params:   map[string]any{"id": "user-002"},
		DryRun:   true,
	}))

	// 场景五：删除记录 Dry-Run（记录不存在）
	printResult("删除记录 Dry-Run（记录不存在）", runner.Call(ctx, ToolCallRequest{
		ToolName: "delete_record",
		Params:   map[string]any{"id": "user-999"},
		DryRun:   true,
	}))

	// 场景六：删除记录真实执行
	printResult("删除记录真实执行", runner.Call(ctx, ToolCallRequest{
		ToolName: "delete_record",
		Params:   map[string]any{"id": "user-002"},
		DryRun:   false,
	}))
}
