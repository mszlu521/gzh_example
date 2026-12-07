# agent-tool-retry

对应公众号「AI工程实战」栏目文章：《给AI Agent的工具调用加上重试和兜底：一段可以直接跑的代码》。

给 AI Agent 的工具调用加上超时、重试（指数退避）和兜底：模拟一个前两次超时、
第三次返回异常结构、第四次才成功的不稳定工具，用 `callToolWithRetry` 把这些
波动挡住，向上层统一返回 `OK / Attempts / Result / UsedFallback / Log` 结构，
不让裸 error 或 panic 堆栈往上抛。

## 运行

```bash
go run agent_tool_retry_demo.go
```

本地验证环境：go1.25.7 windows/amd64。
