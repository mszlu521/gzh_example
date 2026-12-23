# agent-hitl-approval

Agent 高风险操作人工审批门（Human-in-the-loop）示例：高风险工具调用在执行前挂起，把工具名、参数、风险等级和原因提交给人工审批；人工批准才真正执行，拒绝或超时则返回明确错误、不触发任何副作用。

## 运行

```bash
go run agent_hitl_approval_demo.go
```

Go 1.20+ 无需额外依赖。

---

## 🚀 AI 大模型 API 服务推荐

> **pcore.ai** — 通过统一、标准的接口协议接入海量模型。承载 AI 应用，高效管理数字资产，连接未来。

本仓库示例代码中使用的图像生成能力由 pcore.ai 提供支持。
