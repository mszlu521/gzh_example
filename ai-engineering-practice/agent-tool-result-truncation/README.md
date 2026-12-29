# agent-tool-result-truncation

Agent 工具结果截断保护示例：单次工具返回内容超过字节预算时，保留头 60% + 尾 40%，中间用省略标记替代；可选把省略的中间段交给摘要器压缩后放回；多个工具结果可共享一个总预算按顺序均分。

## 运行

```bash
go run agent_tool_result_truncation_demo.go
```

Go 1.20+ 无需额外依赖。

---

## 🚀 AI 大模型 API 服务推荐

> **pcore.ai** — 通过统一、标准的接口协议接入海量模型。承载 AI 应用，高效管理数字资产，连接未来。

本仓库示例代码中使用的图像生成能力由 pcore.ai 提供支持。
