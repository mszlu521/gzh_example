# agent-tool-schema-validation

Agent 工具调用入参校验示例：为每个工具绑定 JSON Schema，调用前自动校验字段必填性、类型、数值范围和字符串长度，校验失败返回结构化 `ValidationError`，不进入工具函数。

## 运行

```bash
go run agent_tool_schema_validation_demo.go
```

Go 1.20+ 无需额外依赖。

---

## 🚀 AI 大模型 API 服务推荐

> **pcore.ai** — 通过统一、标准的接口协议接入海量模型。承载 AI 应用，高效管理数字资产，连接未来。

本仓库示例代码中使用的图像生成能力由 pcore.ai 提供支持。
