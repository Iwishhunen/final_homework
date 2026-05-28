---
name: recruitment-analytics
description: 智能招聘系统 - 数据洞察，学历分布统计、全局招聘数据分析和多维数据汇总
version: 1.0.0
tags:
  - recruitment
  - analytics
  - statistics
  - hr
metadata:
  requires:
    bins:
      - curl
    env:
      - BASE_URL
  primaryEnv: BASE_URL
---

# 数据洞察技能

## 概述

本技能用于 HR 分析招聘数据，包括候选人学历分布统计、全局招聘数据概览（岗位数、投递数、通过率等）。通过 AI 对话接口调用，Eino ReAct Agent 自动选择合适的 Tool 组合完成分析。

## 服务地址

使用环境变量 `BASE_URL` 指定网关地址，例如 `http://localhost:80/api`。

## 认证方式

需在 Header 中携带 HR 的 JWT Token：

```
Authorization: Bearer <hr_token>
```

## 可用能力（通过 AI 对话调用）

### 学历分布分析

```bash
curl -X POST "$BASE_URL/hr/ai/chat" \
  -H "Authorization: Bearer $HR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query": "帮我分析候选人的学历分布情况"}'
```

Agent 调用 `education_analysis` Tool，返回每种学历的人数和百分比。

### 全局招聘统计

```bash
curl -X POST "$BASE_URL/hr/ai/chat" \
  -H "Authorization: Bearer $HR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query": "我的招聘整体情况怎么样"}'
```

Agent 调用 `job_stats` Tool，返回：

```json
{
  "total_jobs": 5,
  "active_jobs": 3,
  "offline_jobs": 2,
  "total_applicants": 42,
  "approved_count": 8,
  "rejected_count": 12,
  "pending_count": 22
}
```

### 岗位投递详情

```bash
curl -X POST "$BASE_URL/hr/ai/chat" \
  -H "Authorization: Bearer $HR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query": "在招岗位各自收到了多少份简历"}'
```

Agent 调用 `query_jobs` Tool（`status=1`），返回在招岗位列表及各自的投递人数。

## 典型分析场景

**场景1：招聘全局概览**
"我的招聘整体情况怎么样" → `job_stats`

**场景2：学历画像**
"候选人中学历分布如何" → `education_analysis`

**场景3：岗位热度**
"哪些岗位收到简历最多" → `query_jobs`

**场景4：多维分析**
"在招岗位的学历分布" → `query_jobs` + `education_analysis`（组合调用）

详细示例请查看 [reference/examples.md](reference/examples.md)。
