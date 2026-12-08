# agent_tool_rate_limiter_demo.go

对应文章：《给Agent的工具调用加上限流：一个令牌桶，挡住并发打爆下游的风险》（2026-12-08）

## 运行

```bash
go run agent_tool_rate_limiter_demo.go
```

环境要求：Go 1.18+（本地验证：go1.25.7 windows/amd64）

## 说明

实现了一个线程安全的令牌桶（Token Bucket）限流器，并用10个并发 goroutine 做对照实验：
- 场景一：完全不限流，10个请求在同一毫秒内全部到达下游
- 场景二：令牌桶容量3、每秒补充2个令牌，前3个请求瞬间通过，后续按约0.5s间隔放行
