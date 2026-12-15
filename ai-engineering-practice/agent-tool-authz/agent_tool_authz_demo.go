package main

import (
	"errors"
	"fmt"
)

// --- 权限模型 ---

type Scope string

const (
	ScopeRead  Scope = "tool:read"
	ScopeWrite Scope = "tool:write"
	ScopeAdmin Scope = "tool:admin"
)

type Tool struct {
	Name           string
	RequiredScopes []Scope
	Handler        func(args map[string]string) (string, error)
}

type Caller struct {
	ID    string
	Roles []Scope
}

type ToolRegistry struct {
	tools map[string]*Tool
}

func NewRegistry() *ToolRegistry {
	return &ToolRegistry{tools: make(map[string]*Tool)}
}

func (r *ToolRegistry) Register(t *Tool) {
	r.tools[t.Name] = t
}

var ErrForbidden = errors.New("permission denied")

func (r *ToolRegistry) Call(caller Caller, toolName string, args map[string]string) (string, error) {
	tool, ok := r.tools[toolName]
	if !ok {
		return "", fmt.Errorf("tool not found: %s", toolName)
	}
	if !hasPermission(caller.Roles, tool.RequiredScopes) {
		return "", fmt.Errorf("%w: caller=%s tool=%s required=%v",
			ErrForbidden, caller.ID, toolName, tool.RequiredScopes)
	}
	result, err := tool.Handler(args)
	if err != nil {
		return "", err
	}
	fmt.Printf("  [OK] caller=%s tool=%s result=%s\n", caller.ID, toolName, result)
	return result, nil
}

func hasPermission(callerRoles []Scope, required []Scope) bool {
	held := make(map[Scope]bool)
	for _, r := range callerRoles {
		held[r] = true
	}
	for _, s := range required {
		if held[s] {
			return true
		}
	}
	return false
}

// --- 工具定义 ---

func registerTools(reg *ToolRegistry) {
	reg.Register(&Tool{
		Name:           "search_web",
		RequiredScopes: []Scope{ScopeRead},
		Handler: func(args map[string]string) (string, error) {
			return "搜索结果: " + args["query"], nil
		},
	})
	reg.Register(&Tool{
		Name:           "send_email",
		RequiredScopes: []Scope{ScopeWrite},
		Handler: func(args map[string]string) (string, error) {
			return "邮件已发送至 " + args["to"], nil
		},
	})
	reg.Register(&Tool{
		Name:           "delete_record",
		RequiredScopes: []Scope{ScopeAdmin},
		Handler: func(args map[string]string) (string, error) {
			return "记录 " + args["id"] + " 已删除", nil
		},
	})
}

func tryCall(reg *ToolRegistry, caller Caller, tool string, args map[string]string) {
	_, err := reg.Call(caller, tool, args)
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			fmt.Printf("  [拒绝] caller=%s tool=%s required=%v: %s\n",
				caller.ID, tool, reg.tools[tool].RequiredScopes, errors.Unwrap(err))
		} else {
			fmt.Printf("  [错误] %v\n", err)
		}
	}
}

func main() {
	reg := NewRegistry()
	registerTools(reg)

	// 只读角色
	alice := Caller{ID: "alice", Roles: []Scope{ScopeRead}}
	// 普通用户
	bob := Caller{ID: "bob", Roles: []Scope{ScopeRead, ScopeWrite}}
	// 管理员
	admin := Caller{ID: "admin", Roles: []Scope{ScopeRead, ScopeWrite, ScopeAdmin}}
	// 无任何权限
	guest := Caller{ID: "guest", Roles: []Scope{}}

	fmt.Println("=== 场景一：只读角色访问读写工具 ===")
	tryCall(reg, alice, "search_web", map[string]string{"query": "golang rbac"})
	tryCall(reg, alice, "send_email", map[string]string{"to": "ops@example.com"})
	tryCall(reg, alice, "delete_record", map[string]string{"id": "record-999"})

	fmt.Println("\n=== 场景二：普通用户角色 ===")
	tryCall(reg, bob, "search_web", map[string]string{"query": "agent tool authz"})
	tryCall(reg, bob, "send_email", map[string]string{"to": "ops@example.com"})
	tryCall(reg, bob, "delete_record", map[string]string{"id": "record-999"})

	fmt.Println("\n=== 场景三：管理员角色（全部放行） ===")
	tryCall(reg, admin, "search_web", map[string]string{"query": "admin query"})
	tryCall(reg, admin, "send_email", map[string]string{"to": "all@example.com"})
	tryCall(reg, admin, "delete_record", map[string]string{"id": "record-999"})

	fmt.Println("\n=== 场景四：errors.Is 检查越权错误 ===")
	_, err := reg.Call(guest, "send_email", map[string]string{"to": "x@example.com"})
	fmt.Printf("  是越权错误: %v\n", errors.Is(err, ErrForbidden))
	fmt.Printf("  错误详情: %v\n", err)
}
