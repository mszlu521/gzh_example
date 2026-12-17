package main

import (
	"errors"
	"fmt"
)

// PropDef 单个字段的类型与约束
type PropDef struct {
	Type    string
	Minimum *float64
	Maximum *float64
	MinLen  *int
}

// ParamSchema 工具入参的 JSON Schema（简化版）
type ParamSchema struct {
	Type       string
	Required   []string
	Properties map[string]PropDef
}

// ValidationError 结构化校验失败信息
type ValidationError struct {
	Field      string
	Constraint string
	Reason     string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("[field=%s constraint=%s] %s", e.Field, e.Constraint, e.Reason)
}

// Tool 工具定义
type Tool struct {
	Name   string
	Schema ParamSchema
	Fn     func(params map[string]any) (string, error)
}

// Registry 工具注册表
type Registry struct {
	tools map[string]Tool
}

func NewRegistry() *Registry {
	return &Registry{tools: make(map[string]Tool)}
}

func (r *Registry) Register(t Tool) {
	r.tools[t.Name] = t
}

func (r *Registry) Call(name string, params map[string]any) (string, error) {
	tool, ok := r.tools[name]
	if !ok {
		return "", fmt.Errorf("工具 %q 不存在", name)
	}
	if err := validate(tool.Schema, params); err != nil {
		return "", err
	}
	return tool.Fn(params)
}

// validate 按 Schema 校验入参
func validate(schema ParamSchema, params map[string]any) error {
	// 1. 必填字段检查
	for _, req := range schema.Required {
		if _, ok := params[req]; !ok {
			return &ValidationError{Field: req, Constraint: "required", Reason: "字段缺失"}
		}
	}
	// 2. 类型 + 约束检查
	for name, def := range schema.Properties {
		val, ok := params[name]
		if !ok {
			continue
		}
		switch def.Type {
		case "string":
			s, ok := val.(string)
			if !ok {
				return &ValidationError{Field: name, Constraint: "type", Reason: "期望 string"}
			}
			if def.MinLen != nil && len(s) < *def.MinLen {
				return &ValidationError{Field: name, Constraint: "minLen",
					Reason: fmt.Sprintf("最短 %d 个字符，实际 %d", *def.MinLen, len(s))}
			}
		case "number":
			n, ok := val.(float64)
			if !ok {
				return &ValidationError{Field: name, Constraint: "type", Reason: "期望 number"}
			}
			if def.Minimum != nil && n < *def.Minimum {
				return &ValidationError{Field: name, Constraint: "minimum",
					Reason: fmt.Sprintf("最小值 %.0f，实际 %.0f", *def.Minimum, n)}
			}
			if def.Maximum != nil && n > *def.Maximum {
				return &ValidationError{Field: name, Constraint: "maximum",
					Reason: fmt.Sprintf("最大值 %.0f，实际 %.0f", *def.Maximum, n)}
			}
		case "boolean":
			if _, ok := val.(bool); !ok {
				return &ValidationError{Field: name, Constraint: "type", Reason: "期望 boolean"}
			}
		}
	}
	return nil
}

// 辅助函数
func f64Ptr(v float64) *float64 { return &v }
func intPtr(v int) *int         { return &v }

func main() {
	registry := NewRegistry()

	// 注册 search 工具
	registry.Register(Tool{
		Name: "search",
		Schema: ParamSchema{
			Type:     "object",
			Required: []string{"query", "limit"},
			Properties: map[string]PropDef{
				"query": {Type: "string", MinLen: intPtr(1)},
				"limit": {Type: "number", Minimum: f64Ptr(1), Maximum: f64Ptr(100)},
			},
		},
		Fn: func(params map[string]any) (string, error) {
			query := params["query"].(string)
			limit := int(params["limit"].(float64))
			return fmt.Sprintf("搜索 %q 返回 %d 条结果", query, limit), nil
		},
	})

	// 注册 send_email 工具
	registry.Register(Tool{
		Name: "send_email",
		Schema: ParamSchema{
			Type:     "object",
			Required: []string{"to", "subject"},
			Properties: map[string]PropDef{
				"to":      {Type: "string", MinLen: intPtr(3)},
				"subject": {Type: "string", MinLen: intPtr(1)},
				"urgent":  {Type: "boolean"},
			},
		},
		Fn: func(params map[string]any) (string, error) {
			to := params["to"].(string)
			subject := params["subject"].(string)
			urgent, _ := params["urgent"].(bool)
			return fmt.Sprintf("发送邮件至 %s，主题: %s，加急: %v", to, subject, urgent), nil
		},
	})

	call := func(label, name string, params map[string]any) {
		result, err := registry.Call(name, params)
		if err != nil {
			fmt.Printf("✗ %s: %v\n", label, err)
		} else {
			fmt.Printf("✓ %s: %s\n", label, result)
		}
	}

	fmt.Println("=== 场景一：正常调用 ===")
	call("search({query:AI工程实战, limit:10})", "search", map[string]any{
		"query": "AI工程实战", "limit": float64(10),
	})
	call("send_email({to:user@example.com, subject:测试, urgent:true})", "send_email", map[string]any{
		"to": "user@example.com", "subject": "测试", "urgent": true,
	})

	fmt.Println("\n=== 场景二：缺少必填字段 ===")
	call("search(缺 query)", "search", map[string]any{
		"limit": float64(10),
	})

	fmt.Println("\n=== 场景三：类型错误 ===")
	call(`search(limit="ten")`, "search", map[string]any{
		"query": "test", "limit": "ten",
	})

	fmt.Println("\n=== 场景四：数值越界 ===")
	call("search(limit=200)", "search", map[string]any{
		"query": "test", "limit": float64(200),
	})

	fmt.Println("\n=== 场景五：字符串太短 ===")
	call(`search(query="")`, "search", map[string]any{
		"query": "", "limit": float64(10),
	})

	fmt.Println("\n=== 场景六：errors.As 拿结构化错误 ===")
	_, err := registry.Call("search", map[string]any{
		"query": "test", "limit": float64(200),
	})
	var ve *ValidationError
	if errors.As(err, &ve) {
		fmt.Printf("字段: %s，约束: %s，原因: %s\n", ve.Field, ve.Constraint, ve.Reason)
	}
}
