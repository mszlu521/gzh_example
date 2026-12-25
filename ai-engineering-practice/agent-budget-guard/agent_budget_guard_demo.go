package main

import (
	"errors"
	"fmt"
)

var ErrBudgetExhausted = errors.New("预算已耗尽，任务提前终止")

type Model struct {
	Name      string
	CostPer1K float64 // 每 1000 token 的费用（元）
}

var (
	premiumModel = Model{Name: "gpt-large", CostPer1K: 0.03}
	cheapModel   = Model{Name: "gpt-mini", CostPer1K: 0.005}
)

type Usage struct {
	PromptTokens     int
	CompletionTokens int
}

func (u Usage) Total() int { return u.PromptTokens + u.CompletionTokens }

func (m Model) Cost(u Usage) float64 {
	return float64(u.Total()) / 1000.0 * m.CostPer1K
}

// Estimate 用预估 token 数估算一次调用的费用
func (m Model) Estimate(tokens int) float64 {
	return float64(tokens) / 1000.0 * m.CostPer1K
}

type LLM interface {
	Complete(model string, step string) (Usage, string)
}

// FakeLLM 模拟模型调用：每次固定消耗 2000 token（1200 输入 + 800 输出）
type FakeLLM struct{}

func (FakeLLM) Complete(model, step string) (Usage, string) {
	return Usage{PromptTokens: 1200, CompletionTokens: 800},
		fmt.Sprintf("[%s] 完成步骤：%s", model, step)
}

// BudgetGuard 预算守门：每次 LLM 调用前检查剩余预算，决定用哪个模型或是否终止
type BudgetGuard struct {
	totalBudget float64 // 本次任务总预算（元）
	spent       float64
	calls       int
	downgradeAt float64 // 剩余预算比例低于该阈值时自动降级到便宜模型
}

func NewBudgetGuard(totalBudget, downgradeAt float64) *BudgetGuard {
	return &BudgetGuard{totalBudget: totalBudget, downgradeAt: downgradeAt}
}

func (g *BudgetGuard) Remaining() float64      { return g.totalBudget - g.spent }
func (g *BudgetGuard) RemainingRatio() float64 { return g.Remaining() / g.totalBudget }

// Choose 根据剩余预算决定这次调用用哪个模型；连便宜模型都估不起时直接报错
func (g *BudgetGuard) Choose(estimatedTokens int) (Model, error) {
	rem := g.Remaining()
	if rem < cheapModel.Estimate(estimatedTokens) {
		return Model{}, ErrBudgetExhausted
	}
	premiumEst := premiumModel.Estimate(estimatedTokens)
	if g.RemainingRatio() < g.downgradeAt || rem < premiumEst {
		return cheapModel, nil
	}
	return premiumModel, nil
}

// Call 包装一次 LLM 调用：调用前选模型，调用后按真实用量记账
func (g *BudgetGuard) Call(llm LLM, step string, estimatedTokens int) (string, error) {
	model, err := g.Choose(estimatedTokens)
	if err != nil {
		return "", err
	}
	usage, out := llm.Complete(model.Name, step)
	cost := model.Cost(usage)
	g.spent += cost
	g.calls++
	fmt.Printf("  第%d步 模型=%-10s 用量=%d token 本次=%.3f元 剩余=%.3f元(%.0f%%)\n",
		g.calls, model.Name, usage.Total(), cost, g.Remaining(), g.RemainingRatio()*100)
	return out, nil
}

func runTask(name string, budget, downgradeAt float64, steps []string) {
	fmt.Printf("\n=== %s（总预算 %.2f 元，降级阈值 %.0f%%）===\n", name, budget, downgradeAt*100)
	g := NewBudgetGuard(budget, downgradeAt)
	var llm FakeLLM
	const estTokens = 2000

	for _, step := range steps {
		_, err := g.Call(llm, step, estTokens)
		if err != nil {
			fmt.Printf("  [终止] 第%d步“%s”未执行：%v（已花 %.3f 元，调用 %d 次）\n",
				g.calls+1, step, err, g.spent, g.calls)
			return
		}
	}
	fmt.Printf("  任务完成：共调用 %d 次，花费 %.3f 元，剩余 %.3f 元\n", g.calls, g.spent, g.Remaining())
}

func main() {
	steps := []string{"分析需求", "检索资料", "拆解大纲", "撰写初稿", "补充论据", "润色文字", "格式整理", "最终检查"}

	runTask("场景一：预算充足，全程用高级模型", 0.60, 0.20, steps)
	runTask("场景二：预算吃紧，中途自动降级到便宜模型", 0.40, 0.40, steps)
	runTask("场景三：预算连最低消耗都不够，提前终止", 0.07, 0.40, steps)
}
