package main

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// Step 是多步任务里的一步：拿到当前状态，返回这一步的产出
type Step struct {
	Name string
	Run  func(state map[string]string) (string, error)
}

// Checkpoint 是持久化的执行进度快照
type Checkpoint struct {
	TaskID    string            `json:"task_id"`
	Completed []string          `json:"completed"`
	State     map[string]string `json:"state"`
	UpdatedAt string            `json:"updated_at"`
}

// CheckpointStore 模拟持久化存储（生产环境换成 Redis / 数据库 / 对象存储）
type CheckpointStore struct {
	mu    sync.Mutex
	items map[string]*Checkpoint
}

func NewCheckpointStore() *CheckpointStore {
	return &CheckpointStore{items: make(map[string]*Checkpoint)}
}

func (s *CheckpointStore) Save(cp *Checkpoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 用 JSON 走一遍序列化，模拟真实落盘/写入数据库
	raw, err := json.Marshal(cp)
	if err != nil {
		return err
	}
	var copied Checkpoint
	if err := json.Unmarshal(raw, &copied); err != nil {
		return err
	}
	s.items[cp.TaskID] = &copied
	return nil
}

func (s *CheckpointStore) Load(taskID string) (*Checkpoint, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp, ok := s.items[taskID]
	if !ok {
		return nil, false
	}
	raw, err := json.Marshal(cp)
	if err != nil {
		return nil, false
	}
	var copied Checkpoint
	if err := json.Unmarshal(raw, &copied); err != nil {
		return nil, false
	}
	return &copied, true
}

// Runner 按步骤执行任务，每完成一步就存检查点
type Runner struct {
	store *CheckpointStore
	steps []Step
}

func NewRunner(store *CheckpointStore, steps []Step) *Runner {
	return &Runner{store: store, steps: steps}
}

// Run 执行任务；已有检查点时从断点续跑，已完成的步骤直接跳过。
// failAt 用来模拟某一步出错（0 表示不注入故障）。
func (r *Runner) Run(taskID string, failAt int) error {
	cp, ok := r.store.Load(taskID)
	if !ok {
		cp = &Checkpoint{
			TaskID:    taskID,
			Completed: []string{},
			State:     map[string]string{},
		}
		fmt.Printf("[%s] 无检查点，从头开始\n", taskID)
	} else {
		fmt.Printf("[%s] 读取检查点：已完成 %d 步 %v\n", taskID, len(cp.Completed), cp.Completed)
	}

	done := make(map[string]bool, len(cp.Completed))
	for _, name := range cp.Completed {
		done[name] = true
	}

	for i, step := range r.steps {
		if done[step.Name] {
			fmt.Printf("[%s] 跳过已完成步骤 #%d %s\n", taskID, i+1, step.Name)
			continue
		}
		if failAt == i+1 {
			return fmt.Errorf("步骤 #%d %s 执行失败（模拟进程中断）", i+1, step.Name)
		}
		time.Sleep(30 * time.Millisecond) // 模拟工具调用耗时
		output, err := step.Run(cp.State)
		if err != nil {
			return fmt.Errorf("步骤 #%d %s 出错: %w", i+1, step.Name, err)
		}
		cp.State[step.Name] = output
		cp.Completed = append(cp.Completed, step.Name)
		cp.UpdatedAt = time.Now().Format("15:04:05")
		if err := r.store.Save(cp); err != nil {
			return fmt.Errorf("保存检查点失败: %w", err)
		}
		fmt.Printf("[%s] 执行步骤 #%d %s -> %q（已保存检查点）\n", taskID, i+1, step.Name, output)
	}

	fmt.Printf("[%s] 任务全部完成\n", taskID)
	return nil
}

func main() {
	store := NewCheckpointStore()

	steps := []Step{
		{Name: "search", Run: func(s map[string]string) (string, error) {
			return "找到3篇相关资料", nil
		}},
		{Name: "fetch", Run: func(s map[string]string) (string, error) {
			return "抓取到2篇正文", nil
		}},
		{Name: "analyze", Run: func(s map[string]string) (string, error) {
			return "提炼出5条要点", nil
		}},
		{Name: "report", Run: func(s map[string]string) (string, error) {
			return "报告已生成", nil
		}},
	}
	runner := NewRunner(store, steps)

	fmt.Println("=== 场景一：第3步失败，首次执行中断 ===")
	err := runner.Run("task-001", 3)
	fmt.Println("返回错误:", err)

	fmt.Println("\n=== 场景二：重启后从检查点续跑（不再重跑前两步） ===")
	if err := runner.Run("task-001", 0); err != nil {
		fmt.Println("返回错误:", err)
	}

	fmt.Println("\n=== 场景三：已完成的任务再次调用，全部步骤跳过 ===")
	if err := runner.Run("task-001", 0); err != nil {
		fmt.Println("返回错误:", err)
	}

	fmt.Println("\n=== 场景四：新的 taskID 从头开始 ===")
	if err := runner.Run("task-002", 0); err != nil {
		fmt.Println("返回错误:", err)
	}

	if cp, ok := store.Load("task-001"); ok {
		raw, _ := json.MarshalIndent(cp, "", "  ")
		fmt.Println("\n=== task-001 最终检查点 ===")
		fmt.Println(string(raw))
	}
}
