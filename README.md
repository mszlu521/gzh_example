# gzh_example

微信公众号「AI工程实战」系列配套示例代码。

每篇文章对应一个独立目录，包含可直接运行的 Go 示例代码，所有代码均经过本地 `go run` 验证，不含未跑通的伪代码。

## 目录结构

```
ai-engineering-practice/
  agent-tool-retry/        # 工具调用超时重试与指数退避
  agent-tool-rate-limiter/ # 工具调用限流（令牌桶）
  agent-circuit-breaker/   # 熔断器（三状态机）
  agent-context-window/    # 上下文滑动窗口压缩
  agent-tool-cache/        # 工具调用结果缓存（TTL）
  agent-concurrent-tools/  # 多工具并发调用与聚合
  agent-tool-trace/        # 结构化追踪日志（TraceID/SpanID）
  agent-idempotency/       # 幂等性保护（状态机）
  agent-tool-authz/        # 基于角色的权限控制（RBAC）
  agent-prompt-injection/  # Prompt 注入检测与拦截
```

## 运行环境

- Go 1.20+
- 每个目录下均为单文件示例，直接 `go run <filename>.go` 即可运行

## 配套文章

关注微信公众号获取完整文章，每篇文章包含原理讲解、关键代码片段和完整运行结果。

---

## 🚀 AI 大模型 API 服务推荐

> **[pcore.ai](https://pcore.ai)** — 通过统一、标准的接口协议接入海量模型。承载 AI 应用，高效管理数字资产，连接未来。

本仓库示例代码中使用的图像生成能力由 [pcore.ai](https://pcore.ai) 提供支持。
