package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"
)

type RiskLevel int

const (
	RiskLow RiskLevel = iota
	RiskMedium
	RiskHigh
)

func (r RiskLevel) String() string {
	switch r {
	case RiskLow:
		return "LOW"
	case RiskMedium:
		return "MEDIUM"
	default:
		return "HIGH"
	}
}

type Decision string

const (
	Approved Decision = "APPROVED"
	Rejected Decision = "REJECTED"
)

var (
	ErrRejected = errors.New("人工审批被拒绝，操作未执行")
	ErrTimeout  = errors.New("人工审批超时，默认拒绝")
)

type ToolCall struct {
	ID     string
	Name   string
	Args   map[string]string
	Risk   RiskLevel
	Reason string
}

type ApprovalRequest struct {
	Call        ToolCall
	RequestedAt time.Time
	decision    chan Decision
}

// ApprovalGate 人工审批门：高风险操作在这里挂起，等人工批准或拒绝
type ApprovalGate struct {
	mu      sync.Mutex
	pending chan *ApprovalRequest
	timeout time.Duration
	seq     int
}

func NewApprovalGate(queueSize int, timeout time.Duration) *ApprovalGate {
	return &ApprovalGate{
		pending: make(chan *ApprovalRequest, queueSize),
		timeout: timeout,
	}
}

// Request 把一次高风险调用交给人工审批，并等待决定。
// 超时按默认策略拒绝——宁可卡住，不可误放行。
func (g *ApprovalGate) Request(ctx context.Context, call ToolCall) (Decision, error) {
	g.mu.Lock()
	g.seq++
	call.ID = fmt.Sprintf("req-%03d", g.seq)
	g.mu.Unlock()

	req := &ApprovalRequest{
		Call:        call,
		RequestedAt: time.Now(),
		decision:    make(chan Decision, 1),
	}

	select {
	case g.pending <- req:
	default:
		return Rejected, errors.New("审批队列已满，本次请求被拒绝")
	}

	fmt.Printf("  [审批门] %s 提交给人工：工具=%s 参数=%v 风险=%s 原因=%s\n",
		call.ID, call.Name, call.Args, call.Risk, call.Reason)

	timer := time.NewTimer(g.timeout)
	defer timer.Stop()

	select {
	case d := <-req.decision:
		return d, nil
	case <-timer.C:
		return Rejected, ErrTimeout
	case <-ctx.Done():
		return Rejected, ctx.Err()
	}
}

// StartReviewer 启动一名模拟人工审批员：从 pending 取请求，延迟后按规则给出决定
func (g *ApprovalGate) StartReviewer(ctx context.Context, delay time.Duration, decide func(ToolCall) (Decision, string)) {
	go func() {
		for {
			select {
			case req := <-g.pending:
				go func(r *ApprovalRequest) {
					select {
					case <-time.After(delay):
					case <-ctx.Done():
						return
					}
					d, comment := decide(r.Call)
					fmt.Printf("  [审批员] %s 决定=%s（%s）\n", r.Call.ID, d, comment)
					select {
					case r.decision <- d:
					case <-ctx.Done():
					}
				}(req)
			case <-ctx.Done():
				return
			}
		}
	}()
}

type Tool struct {
	Name   string
	Risk   RiskLevel
	Reason string
	Exec   func(args map[string]string) (string, error)
}

// CallTool 统一调用入口：高风险工具必须先过审批门，批准后才真正执行
func CallTool(ctx context.Context, gate *ApprovalGate, t Tool, args map[string]string) (string, error) {
	if t.Risk == RiskHigh {
		decision, err := gate.Request(ctx, ToolCall{
			Name:   t.Name,
			Args:   args,
			Risk:   t.Risk,
			Reason: t.Reason,
		})
		if err != nil {
			return "", err
		}
		if decision != Approved {
			return "", ErrRejected
		}
	}
	return t.Exec(args)
}

func main() {
	// 模拟人工审批员的判断规则：
	// 转账金额 <= 1000 批准，超过则拒绝；其他高风险操作一律拒绝
	policy := func(c ToolCall) (Decision, string) {
		switch c.Name {
		case "transfer_money":
			amount, _ := strconv.Atoi(c.Args["amount"])
			if amount <= 1000 {
				return Approved, fmt.Sprintf("金额 %d 在 1000 额度内", amount)
			}
			return Rejected, fmt.Sprintf("金额 %d 超过 1000，需线下确认", amount)
		default:
			return Rejected, "该操作风险过高，一律不批准"
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gate := NewApprovalGate(10, 2*time.Second)
	gate.StartReviewer(ctx, 80*time.Millisecond, policy)

	queryOrder := Tool{
		Name:   "query_order",
		Risk:   RiskLow,
		Reason: "只读查询，无副作用",
		Exec: func(args map[string]string) (string, error) {
			return fmt.Sprintf("订单 %s 状态：已发货", args["order_id"]), nil
		},
	}
	transferMoney := Tool{
		Name:   "transfer_money",
		Risk:   RiskHigh,
		Reason: "资金转出，副作用不可逆",
		Exec: func(args map[string]string) (string, error) {
			return fmt.Sprintf("已转账 %s 元给 %s", args["amount"], args["to"]), nil
		},
	}

	fmt.Println("=== 场景一：低风险工具，直接执行，不经过审批 ===")
	out, err := CallTool(ctx, gate, queryOrder, map[string]string{"order_id": "1001"})
	fmt.Printf("结果: %q err=%v\n", out, err)

	fmt.Println("\n=== 场景二：高风险工具，金额 500，人工批准后执行 ===")
	out, err = CallTool(ctx, gate, transferMoney, map[string]string{"amount": "500", "to": "张三"})
	fmt.Printf("结果: %q err=%v\n", out, err)

	fmt.Println("\n=== 场景三：高风险工具，金额 50000，人工拒绝，不执行 ===")
	out, err = CallTool(ctx, gate, transferMoney, map[string]string{"amount": "50000", "to": "李四"})
	fmt.Printf("结果: %q err=%v\n", out, err)

	fmt.Println("\n=== 场景四：审批人长时间不响应，超时默认拒绝 ===")
	// 这个 gate 没有启动审批员，150ms 后触发超时
	noReviewerGate := NewApprovalGate(10, 150*time.Millisecond)
	out, err = CallTool(ctx, noReviewerGate, transferMoney, map[string]string{"amount": "200", "to": "王五"})
	fmt.Printf("结果: %q err=%v\n", out, err)
}
