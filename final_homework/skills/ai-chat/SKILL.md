---
name: ai-chat
description: 智能招聘系统 - Eino ReAct Agent 智能对话，自动意图识别+工具选择+MySQL查询+自然语言回答
version: 1.0.0
tags:
  - ai
  - eino
  - react-agent
  - llm
metadata:
  requires:
    bins:
      - curl
    env:
      - BASE_URL
  primaryEnv: BASE_URL
---

# AI 智能对话技能

## 概述

本技能基于字节跳动 Eino 框架的 ReAct Agent 架构实现。HR 使用自然语言提问，Agent 自动完成意图识别 → 选择 Tool → 查询 MySQL → 汇总回答的全流程。定义了 4 个 Tool 分布在 3 个 Skill 中。

## 架构

```
HR 提问 (自然语言)
  │
  ▼
Eino ReAct Agent (react.NewAgent)
  │
  ├── Skill 1: 岗位分析
  │     ├── query_jobs ─── 查岗位列表及投递人数
  │     └── job_stats ──── 全局招聘统计
  │
  ├── Skill 2: 候选人筛选
  │     └── query_candidates ─── 按条件筛选候选人档案
  │
  └── Skill 3: 数据洞察
        ├── education_analysis ─── 学历分布统计
        └── job_stats ─── 全局统计（可组合调用）
```

## 服务地址

使用环境变量 `BASE_URL` 指定网关地址，例如 `http://localhost:80/api`。

## 认证方式

需在 Header 中携带 HR 的 JWT Token：

```
Authorization: Bearer <hr_token>
```

## 可用接口

### 向 AI 助手提问

```bash
curl -X POST "$BASE_URL/hr/ai/chat" \
  -H "Authorization: Bearer $HR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query": "帮我分析候选人的学历分布情况"}'
```

**返回：**

```json
{
  "code": 200,
  "msg": "成功",
  "data": {
    "answer": "根据系统数据，当前共有42位候选人投递，学历分布如下：本科24人（57.1%）、硕士12人（28.6%）、博士4人（9.5%）、大专2人（4.8%）..."
  }
}
```

### 获取对话历史

```bash
curl "$BASE_URL/hr/ai/history" \
  -H "Authorization: Bearer $HR_TOKEN"
```

返回该 HR 所有的历史问答记录，前端自动加载实现会话联动。

## Skill 路由规则

收到 HR 提问后，Agent 先根据意图匹配 Skill，再从对应 Skill 中选择合适的 Tool：

**Skill 1: 岗位分析** — "有哪些在招岗位""这个岗位收到多少简历""我的岗位投递情况"

**Skill 2: 候选人筛选** — "本科候选人有哪些""清华的学生""Go岗位的投递者"

**Skill 3: 数据洞察** — "学历分布""整体招聘情况""通过率怎么样"

复杂问题可跨 Skill 组合调用多个 Tool（MaxStep: 5）。

## 关键依赖

- `github.com/cloudwego/eino` — Eino 框架核心（react.NewAgent、tool、compose、schema）
- `github.com/cloudwego/eino-ext/components/model/openai` — DeepSeek 模型适配器
- `service/agent/tools/` — 3 个 Skill 目录，4 个 Tool 实现

详细示例请查看 [reference/examples.md](reference/examples.md)。
