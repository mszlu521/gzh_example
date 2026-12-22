# agent-checkpoint-resume

Agent 多步任务检查点与断点恢复示例：每完成一步就把进度快照（已完成步骤 + 中间状态）持久化到 CheckpointStore；任务中途失败重启后读取检查点，已完成的步骤自动跳过，从失败的那一步继续执行。

## 运行

```bash
go run agent_checkpoint_resume_demo.go
```

Go 1.20+ 无需额外依赖。

---

## 🚀 AI 大模型 API 服务推荐

> **pcore.ai** — 通过统一、标准的接口协议接入海量模型。承载 AI 应用，高效管理数字资产，连接未来。

本仓库示例代码中使用的图像生成能力由 pcore.ai 提供支持。
