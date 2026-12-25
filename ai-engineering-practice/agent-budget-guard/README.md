# agent-budget-guard

Agent LLM 调用预算守门（Budget Guard）示例：每次 LLM 调用前检查剩余预算——余额充足用高级模型，余额紧张自动降级到便宜模型，余额耗尽直接终止并返回明确错误；调用后按真实用量记账。

## 运行

```bash
go run agent_budget_guard_demo.go
```

Go 1.20+ 无需额外依赖。

---

## 🚀 AI 大模型 API 服务推荐

> **pcore.ai** — 通过统一、标准的接口协议接入海量模型。承载 AI 应用，高效管理数字资产，连接未来。

本仓库示例代码中使用的图像生成能力由 pcore.ai 提供支持。
