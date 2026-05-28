# 智能招聘系统 — API 接口文档

## 版本历史

| 版本 | 日期 | 作者 | 变更说明 |
|------|------|------|----------|
| v2.0.0 | 2026-05-24 | 开发团队 | 新增简历解析、候选人投递状态查询、岗位要求字段、候选人档案返回 |
| v1.0.0 | 2026-05-24 | 开发团队 | 初始版本，覆盖 16 个 HTTP 接口 |

---

## 一、架构概述

本系统采用 **Gin HTTP 网关 + gRPC 业务服务** 双层架构：

```
客户端 (浏览器/App)
  │
  ▼
Nginx (:80) ──► web-gin-service (:8080) ──► logic-grpc-service (:9090) ──► MySQL (:3306)
                     ▲                                ▲
              JWT 鉴权 + 参数校验              GORM 数据持久化
```

- **web-gin-service**：HTTP 网关层，负责 JWT 鉴权、请求参数校验、统一响应格式封装，通过 gRPC 协议调用下游。
- **logic-grpc-service**：业务逻辑层，负责数据持久化、权限校验、AI 对话、简历解析等核心业务。

### 1.1 服务地址

| 环境 | 网关地址 | gRPC 内网地址 |
|------|----------|---------------|
| Docker Compose | `http://localhost:80` | `logic-grpc-service:9090` |

---

## 二、通用约定

### 2.1 统一响应格式

所有接口均返回 JSON，结构如下：

```json
{
  "code": 200,
  "msg": "操作成功",
  "data": { }
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `code` | int | 业务状态码，200 表示成功 |
| `msg` | string | 人类可读的提示信息 |
| `data` | object/array/null | 业务数据载荷 |

### 2.2 HTTP 状态码映射

| HTTP Status | 含义 | 触发场景 |
|-------------|------|----------|
| 200 OK | 请求成功 | 业务正常返回 |
| 400 Bad Request | 参数校验失败 | 必填字段缺失、ID 格式非法 |
| 401 Unauthorized | 鉴权失败 | Token 过期/无效、角色不匹配 |
| 500 Internal Server Error | 服务端异常 | gRPC 调用失败、数据库异常 |

### 2.3 认证方案

系统采用 **JWT Bearer Token** 认证，配合 **RBAC 角色鉴权**。

- 登录成功后返回 Token，有效期 **2 小时**。
- 调用受保护接口时，在 Header 中携带：

```
Authorization: Bearer <token>
```

- HR 接口要求 `role=hr`，Candidate 接口要求 `role=candidate`。

### 2.4 接口分组速览

| 分组 | 路由前缀 | 鉴权 | 接口数量 | 面向角色 |
|------|----------|------|----------|----------|
| 公共接口 | `/api/public` | 无 | 3 | 全员 |
| 通用接口 | `/api/user` | JWT（不限角色） | 3 | 全员 |
| HR 工作台 | `/api/hr` | JWT (hr) | 9 | HR |
| 候选人端 | `/api/candidate` | JWT (candidate) | 7 | 求职者 |

---

## 三、公共接口（无需鉴权）

### 3.1 用户注册

```
POST /api/public/register
```

**请求体 (JSON)：**

| 字段 | 类型 | 必填 | 校验规则 | 说明 |
|------|------|------|----------|------|
| username | string | 是 | — | 用户名/昵称 |
| phone | string | 是 | 全局唯一 | 手机号，用作登录账号 |
| password | string | 是 | BCrypt 加密存储 | 登录密码 |
| role | string | 是 | 枚举：`hr` / `candidate` | 注册角色 |

**请求示例：**

```json
{
  "username": "张三",
  "phone": "13800138000",
  "password": "Abc@123456",
  "role": "candidate"
}
```

**成功响应：**

```json
{
  "code": 200,
  "msg": "注册成功",
  "data": { "user_id": 1 }
}
```

---

### 3.2 用户登录

```
POST /api/public/login
```

**请求体 (JSON)：**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| phone | string | 是 | 注册时使用的手机号 |
| password | string | 是 | 明文密码 |
| role | string | 是 | `hr` / `candidate` |

**成功响应：**

```json
{
  "code": 200,
  "msg": "登录成功",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "user_id": 1,
    "role": "candidate",
    "username": "张三"
  }
}
```

---

### 3.3 岗位大厅（求职者浏览）

```
GET /api/public/jobs
```

**查询参数：**

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| page | int | 否 | 1 | 页码 |
| page_size | int | 否 | 10 | 每页条数 |

**业务规则：** 仅返回 `status=1`（在招）的岗位。

**成功响应：**

```json
{
  "code": 200,
  "msg": "获取成功",
  "data": {
    "total": 25,
    "list": [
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
    ]
  }
}
```

---

## 四、通用鉴权接口（需 `Authorization: Bearer <token>`，HR 和候选人均可）

### 4.1 修改账号信息

```
PUT /api/user/account
```

**请求体 (JSON)：**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| username | string | 否 | 新用户名 |
| phone | string | 否 | 新手机号（后端自动查重） |
| password | string | 否 | 新密码 |
| old_password | string | 条件必填 | 修改密码时需提供旧密码校验 |

> `user_id` 由网关层从 JWT 中自动提取。

### 4.2 注销账户

```
DELETE /api/user/account
```

软删除，将 `user.status` 置为 0。注销后无法登录。HR 和候选人均可使用。

---

## 五、HR 工作台接口（需 `Authorization: Bearer <hr_token>`）

### 5.1 连通性测试

```
GET /api/hr/ping
```

**成功响应：**

```json
{
  "code": 200,
  "msg": "欢迎进入 HR 专属工作台",
  "data": { "your_user_id": 2 }
}
```

---

### 5.2 发布岗位

```
POST /api/hr/job
```

**请求体 (JSON)：**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| title | string | 是 | 岗位名称 |
| description | string | 是 | 岗位职责描述 |
| company | string | 否 | 公司名称 |
| requirements | string | 否 | 岗位要求（技能、经验等） |
| salary | string | 否 | 薪资范围，如 "15k-25k" |
| location | string | 否 | 工作地点 |

> `hr_id` 由网关层从 JWT 中自动提取。

**成功响应：**

```json
{
  "code": 200,
  "msg": "岗位发布成功",
  "data": { "job_id": 10 }
}
```

---

### 5.3 查看我的岗位列表

```
GET /api/hr/jobs
```

**成功响应：**

```json
{
  "code": 200,
  "msg": "获取成功",
  "data": {
    "total": 5,
    "list": [
      {
        "id": 10,
        "hr_id": 2,
        "title": "高级产品经理",
        "company": "字节跳动",
        "description": "负责B端SaaS产品规划与迭代",
        "requirements": "3年产品经验...",
        "salary": "25k-40k",
        "location": "北京",
        "status": 1,
        "created_at": "2026-05-24 09:00:00"
      }
    ]
  }
}
```

---

### 5.4 修改岗位

```
PUT /api/hr/job/:id
```

**请求体 (JSON)：** 同 4.2 发布岗位

> **防越权机制：** 后端校验 `hr_id` 与 Token 中的 `user_id` 是否一致。

---

### 5.5 下线岗位（软删除）

```
DELETE /api/hr/job/:id
```

> **防越权机制：** 同修改接口。操作将 `status` 置为 0。

---

### 5.6 查看收到的简历（含候选人档案 + 分页）

```
GET /api/hr/applications
```

**查询参数：**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| job_id | int64 | 否 | 按岗位筛选 |
| page | int | 否 | 页码，默认 1 |
| page_size | int | 否 | 每页条数，默认 10 |

**成功响应：**

```json
{
  "code": 200,
  "msg": "获取成功",
  "data": {
    "total": 42,
    "list": [
      {
        "id": 42,
        "job_id": 10,
        "candidate_id": 7,
        "resume": "resumes/user_7_xxx.pdf",
        "status": 1,
        "created_at": "2026-05-23 15:30:00",
        "candidate_name": "张三",
        "candidate_phone": "13800138000",
        "candidate_education": "本科",
        "candidate_school": "清华大学",
        "candidate_experience": "3年Go开发经验...",
        "candidate_skills": "Go, gRPC, MySQL, Redis, Docker"
      }
    ]
  }
}
```

---

### 5.7 审批简历（通过 / 拒绝）

```
PUT /api/hr/application/:id/status
```

**请求体 (JSON)：**

| 字段 | 类型 | 必填 | 校验 | 说明 |
|------|------|------|------|------|
| status | int32 | 是 | 2 或 3 | 2=通过, 3=拒绝 |

> **防越权机制：** 校验该投递记录关联的岗位是否属于当前 HR。

---

### 5.8 向 AI 助手提问

```
POST /api/hr/ai/chat
```

> **内部实现：** 基于 Eino ReAct Agent 架构。HR 提问后，LLM 自动根据意图从 4 个 Tool（`query_jobs` 查岗位、`query_candidates` 查候选人、`education_analysis` 学历分布、`job_stats` 全局统计）中选择合适的工具按需查询数据库，再汇总生成回答。

**请求体 (JSON)：**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| query | string | 是 | 自然语言提问 |

**成功响应：**

```json
{
  "code": 200,
  "msg": "成功",
  "data": { "answer": "根据系统数据，目前投递的候选人中：本科占比60%..." }
}
```

---

### 5.9 获取 AI 对话历史

```
GET /api/hr/ai/history
```

**成功响应：**

```json
{
  "code": 200,
  "msg": "成功",
  "data": {
    "list": [
      {
        "query": "帮我分析当前候选人的学历分布情况",
        "answer": "根据系统数据...",
        "created_at": "2026-05-24 10:30:00"
      }
    ]
  }
}
```

---

## 六、候选人端接口（需 `Authorization: Bearer <candidate_token>`）

### 6.1 投递简历

```
POST /api/candidate/job/:id/apply
```

**请求体 (JSON)：**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| resume | string | 是 | OSS 简历文件 key |

> **校验规则：** 未完善结构化档案 → 拦截；未上传合规简历 → 拦截；已投递过 → 拦截；岗位已下线 → 拦截。

---

### 6.2 创建/更新个人档案

```
POST /api/candidate/profile
```

**请求体 (JSON)：**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| full_name | string | 是 | 真实姓名 |
| phone | string | 是 | 联系电话 |
| education | string | 是 | 最高学历 |
| school | string | 是 | 毕业院校 |
| experience | string | 是 | 工作/项目经历 |
| skills | string | 是 | 核心技能标签（逗号分隔） |

**Upsert 语义：** 已存在则更新，不存在则创建。

---

### 6.3 查询个人档案

```
GET /api/candidate/profile
```

**成功响应：** 包含 id、user_id、full_name、phone、education、school、experience、skills、resume_url。

---

### 6.4 获取简历上传签名 URL

```
GET /api/candidate/resume/upload-url
```

**查询参数：**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| ext | string | 是 | 文件扩展名，如 `.pdf`、`.doc`、`.docx` |

> 后端严格校验仅允许 `.pdf`、`.doc`、`.docx` 三种格式。

**成功响应：**

```json
{
  "code": 200,
  "msg": "凭证生成成功",
  "data": {
    "upload_url": "https://your-bucket.oss-cn-guangzhou.aliyuncs.com/...?sign=...",
    "file_key": "resumes/user_7/20260524_103000.pdf"
  }
}
```

> 前端拿到 `upload_url` 后，使用 HTTP `PUT` 方法直传文件至该 URL。获取签名 URL 的同时，后端会同步更新 `candidate_profile.resume_url`。

---

### 6.5 简历解析（自动填充档案）

```
POST /api/candidate/resume/parse
```

**请求体 (JSON)：**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| file_content | string | 是 | 文件内容的 Base64 编码 |
| file_name | string | 是 | 文件名，用于判断格式（如 `resume.pdf`） |

**成功响应：**

```json
{
  "code": 200,
  "msg": "解析成功",
  "data": {
    "full_name": "张三",
    "phone": "13800138000",
    "education": "本科",
    "school": "清华大学",
    "experience": "3年Go后端开发经验...",
    "skills": "Go, gRPC, MySQL, Docker"
  }
}
```

> 支持 DOCX（Office Open XML）和 PDF 格式。DOCX 通过正则提取 `<w:t>` 标签文本，PDF 通过 `ledongthuc/pdf` 库提取，均调用 DeepSeek 大模型做结构化字段提取。找不到的字段返回空字符串。

---

### 6.6 查看我的投递记录及状态

```
GET /api/candidate/applications
```

**成功响应：**

```json
{
  "code": 200,
  "msg": "获取成功",
  "data": {
    "list": [
      {
        "id": 42,
        "job_id": 10,
        "job_title": "高级产品经理",
        "company": "字节跳动",
        "salary": "25k-40k",
        "location": "北京",
        "status": 1,
        "created_at": "2026-05-23 15:30:00"
      }
    ]
  }
}
```

### 6.7 取消投递



```

DELETE /api/candidate/application/:id

```



仅允许取消状态为"待处理"（status=1）的投递。防越权：校验投递人 ID 与当前候选人一致。


**投递状态枚举：**

| status | 含义 |
|--------|------|
| 1 | 待处理 |
| 2 | 已通过 / 发 Offer |
| 3 | 已拒绝 |

---

## 七、全局错误码参考

| code | HTTP | 常量标识 | 说明 |
|------|------|----------|------|
| 200 | 200 | SUCCESS | 操作成功 |
| 400 | 400 | BAD_REQUEST | 请求参数校验失败 |
| 401 | 401 | UNAUTHORIZED | Token 无效、过期或角色不匹配 |
| 403 | 500 | FORBIDDEN | 越权操作（如修改他人发布的岗位） |
| 404 | 500 | NOT_FOUND | 目标资源不存在 |
| 409 | 500 | CONFLICT | 数据冲突（如重复投递同一岗位） |
| 500 | 500 | INTERNAL_ERROR | 服务端内部异常 |

---

## 八、附录：gRPC 层 proto RPC 方法总览

| # | RPC 方法 | 已实现 | 已由 Gin 暴露 | 对应 HTTP 端点 |
|---|----------|--------|---------------|----------------|
| 1 | Register | ✅ | ✅ | `POST /api/public/register` |
| 2 | Login | ✅ | ✅ | `POST /api/public/login` |
| 3 | PublishJob | ✅ | ✅ | `POST /api/hr/job` |
| 4 | GetJobList | ✅ | ✅ | `GET /api/hr/jobs`, `GET /api/public/jobs` |
| 5 | UpdateJob | ✅ | ✅ | `PUT /api/hr/job/:id` |
| 6 | OfflineJob | ✅ | ✅ | `DELETE /api/hr/job/:id` |
| 7 | ApplyJob | ✅ | ✅ | `POST /api/candidate/job/:id/apply` |
| 8 | GetApplicationList | ✅ | ✅ | `GET /api/hr/applications` |
| 9 | ProcessApplication | ✅ | ✅ | `PUT /api/hr/application/:id/status` |
| 10 | UpsertCandidateProfile | ✅ | ✅ | `POST /api/candidate/profile` |
| 11 | GetCandidateProfile | ✅ | ✅ | `GET /api/candidate/profile` |
| 12 | GetOSSUploadUrl | ✅ | ✅ | `GET /api/candidate/resume/upload-url` |
| 13 | AskAIHelper | ✅ | ✅ | `POST /api/hr/ai/chat` |
| 14 | GetAIChatHistory | ✅ | ✅ | `GET /api/hr/ai/history` |
| 15 | ParseResume | ✅ | ✅ | `POST /api/candidate/resume/parse` |
| 16 | GetMyApplications | ✅ | ✅ | `GET /api/candidate/applications` |

| 17 | DeleteAccount | ✅ | ✅ | `DELETE /api/user/account` |

| 18 | CancelApplication | ✅ | ✅ | `DELETE /api/candidate/application/:id` |

| 19 | UpdateAccount | ✅ | ✅ | `PUT /api/user/account` |


> proto 中保留的旧 RPC（CreatePosition、UpdatePosition 等 11 个）未实现，已被上述新接口替代。
