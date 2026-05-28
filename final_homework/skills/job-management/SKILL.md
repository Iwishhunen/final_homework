---
name: job-management
description: 智能招聘系统 - 岗位管理，支持发布、编辑、下线及投递统计查询
version: 1.0.0
tags:
  - recruitment
  - job
  - hr
metadata:
  requires:
    bins:
      - curl
    env:
      - BASE_URL
  primaryEnv: BASE_URL
---

# 岗位管理技能

## 概述

本技能用于 HR 管理招聘岗位的全生命周期，包括发布、修改、下线岗位，以及查看各岗位的投递统计数据。所有接口通过 Nginx 网关（`:80`）访问，需携带 JWT Token。

## 服务地址

使用环境变量 `BASE_URL` 指定网关地址，例如 `http://localhost:80/api`。

## 认证方式

所有接口需在 Header 中携带 JWT Token：

```
Authorization: Bearer <hr_token>
```

## 可用接口

### 发布岗位

```bash
curl -X POST "$BASE_URL/hr/job" \
  -H "Authorization: Bearer $HR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Go 后端开发工程师",
    "description": "负责后端服务架构设计与开发",
    "company": "字节跳动",
    "requirements": "3年Go经验，熟悉gRPC和微服务架构",
    "salary": "20k-35k",
    "location": "深圳"
  }'
```

`title` 和 `description` 为必填，其余可选。

### 查看岗位列表

```bash
curl "$BASE_URL/hr/jobs?page=1&page_size=1000" \
  -H "Authorization: Bearer $HR_TOKEN"
```

返回该 HR 的全部岗位及状态（`status: 1` 在招，`status: 0` 已下线）。

### 修改岗位

```bash
curl -X PUT "$BASE_URL/hr/job/1" \
  -H "Authorization: Bearer $HR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title": "高级 Go 工程师", "salary": "25k-40k"}'
```

仅发送需要修改的字段。系统校验岗位归属，防止越权。

### 下线岗位

```bash
curl -X DELETE "$BASE_URL/hr/job/1" \
  -H "Authorization: Bearer $HR_TOKEN"
```

将岗位状态设为已下线（`status: 0`），求职者将无法看到。系统校验岗位归属。

### 查看收到的简历

```bash
curl "$BASE_URL/hr/applications?job_id=1&page=1&page_size=10" \
  -H "Authorization: Bearer $HR_TOKEN"
```

### 审批简历

```bash
curl -X PUT "$BASE_URL/hr/application/42/status" \
  -H "Authorization: Bearer $HR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": 2}'
```

`status` 取值：`1` 待处理，`2` 通过，`3` 拒绝。系统校验投递关联的岗位是否属于当前 HR。

## 数据模型

**岗位 (Job)**
```json
{
  "id": 1,
  "hr_id": 2,
  "title": "Go 后端开发工程师",
  "company": "字节跳动",
  "description": "负责后端服务架构设计...",
  "requirements": "3年Go经验，熟悉gRPC...",
  "salary": "20k-35k",
  "location": "深圳",
  "status": 1,
  "created_at": "2026-05-20 10:00:00"
}
```

## 典型用法

1. 先 `GET /hr/jobs` 查看所有岗位及投递统计
2. 需要新增时调用 `POST /hr/job`
3. 需要修改时调用 `PUT /hr/job/:id`
4. 停止招聘时调用 `DELETE /hr/job/:id`

详细 API 参考请查看 [reference/api.md](reference/api.md)。
