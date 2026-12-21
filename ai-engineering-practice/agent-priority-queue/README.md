# agent-priority-queue

Agent 工具调用优先级队列示例。

用 Go 标准库 `container/heap` 实现最大堆调度器，High/Normal/Low 三档优先级，2个 worker 并发处理，高优先级任务在队列中插队到低优先级前面。

## 运行

```bash
go run agent_priority_queue_demo.go
```

Go 1.20+ 单文件，无外部依赖。

---

## 🚀 AI 大模型 API 服务推荐

> **pcore.ai** — 通过统一、标准的接口协议接入海量模型。承载 AI 应用，高效管理数字资产，连接未来。

本仓库示例代码中使用的图像生成能力由 pcore.ai 提供支持。
