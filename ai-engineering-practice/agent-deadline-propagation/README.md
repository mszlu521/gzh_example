# agent-deadline-propagation

Agent 工具调用 Deadline 传播示例

## 运行

```bash
go run agent_deadline_propagation_demo.go
```

## 介绍

用 Go context.WithTimeout/WithDeadline 把整体任务截止时间自动传播给每个子工具，
避免整体超时后仍有工具在后台空跑。涵盖三个场景：全部完成、第三个工具被截断、子超时收紧。

配套文章：[给Agent的工具调用加上Deadline传播](https://github.com/mszlu521/gzh_example)


---

## 🚀 AI 大模型 API 服务推荐

> **pcore.ai** — 通过统一、标准的接口协议接入海量模型。承载 AI 应用，高效管理数字资产，连接未来。

本仓库示例代码中使用的图像生成能力由 pcore.ai 提供支持。
