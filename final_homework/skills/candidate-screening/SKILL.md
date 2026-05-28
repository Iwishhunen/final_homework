---
name: candidate-screening
description: 智能招聘系统 - 候选人筛选，按学历、学校、岗位等条件查询投递者档案
version: 1.0.0
tags:
  - recruitment
  - candidate
  - screening
  - hr
metadata:
  requires:
    bins:
      - curl
    env:
      - BASE_URL
  primaryEnv: BASE_URL
---

# 候选人筛选技能

## 概述

本技能用于 HR 按条件筛选候选人，支持按学历、学校、投递岗位、投递状态等维度查询候选人结构化档案。所有接口通过 AI 对话接口（`POST /api/hr/ai/chat`）调用，由 Eino ReAct Agent 自动选择合适的 Tool 完成查询。

## 服务地址

使用环境变量 `BASE_URL` 指定网关地址，例如 `http://localhost:80/api`。

## 认证方式

需在 Header 中携带 HR 的 JWT Token：

```
Authorization: Bearer <hr_token>
```

## 可用能力（通过 AI 对话调用）

候选人筛选通过 AI 对话接口实现，使用自然语言描述筛选条件即可：

```bash
curl -X POST "$BASE_URL/hr/ai/chat" \
  -H "Authorization: Bearer $HR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query": "帮我查所有本科学历的候选人"}'
```

Agent 会自动调用 `query_candidates` Tool，支持的筛选参数：

| 参数 | 类型 | 说明 |
|------|------|------|
| education | string | 学历，如：本科、硕士、博士、大专 |
| school | string | 学校名称模糊匹配 |
| job_id | int64 | 按岗位ID筛选 |
| app_status | int32 | 投递状态：1=待处理, 2=已通过, 3=已拒绝 |

## 返回数据

```json
[
  {
    "full_name": "张三",
    "phone": "13800138000",
    "education": "本科",
    "school": "清华大学",
    "skills": "Go, gRPC, MySQL, Docker",
    "experience": "3年Go后端开发经验...",
    "job_title": "Go 后端开发工程师",
    "app_status": "待处理"
  }
]
```

## 典型用法示例

**按学历筛选：**
"帮我查所有本科学历的候选人"

**组合筛选：**
"筛选投递了Go后端岗位且学历为硕士的候选人"

**按投递状态：**
"列出所有已通过的候选人"

**按学校模糊匹配：**
"清华大学的候选人有哪些"

详细示例请查看 [reference/examples.md](reference/examples.md)。
