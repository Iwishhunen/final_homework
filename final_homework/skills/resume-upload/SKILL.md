---
name: resume-upload
description: 智能招聘系统 - 简历直传阿里云 OSS，前端获取预签名 URL 后 PUT 上传，不经过应用服务器
version: 1.0.0
tags:
  - recruitment
  - resume
  - oss
  - upload
metadata:
  requires:
    bins:
      - curl
    env:
      - BASE_URL
  primaryEnv: BASE_URL
---

# 简历上传技能

## 概述

本技能提供简历文件的安全上传能力。简历由候选人浏览器直传阿里云 OSS，应用服务器仅生成预签名 URL，文件内容不经过服务器中转，满足数据合规要求。

## 上传流程

```
1. 候选人选择文件 → 前端调用 GET /api/candidate/resume/upload-url?ext=.pdf
2. 后端生成 OSS 预签名 PUT URL → 返回 upload_url + file_key
3. 前端 fetch(upload_url, { method: 'PUT', body: file }) 直传 OSS
4. 后端同步更新 candidate_profile.resume_url → 上传完成
```

## 服务地址

使用环境变量 `BASE_URL` 指定网关地址，例如 `http://localhost:80/api`。

## 认证方式

需在 Header 中携带候选人 JWT Token：

```
Authorization: Bearer <candidate_token>
```

## 可用接口

### 获取上传签名 URL

```bash
curl "$BASE_URL/candidate/resume/upload-url?ext=.pdf" \
  -H "Authorization: Bearer $CANDIDATE_TOKEN"
```

**查询参数：**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| ext | string | 是 | 文件扩展名，仅支持 `.pdf`、`.doc`、`.docx` |

**返回：**

```json
{
  "code": 200,
  "msg": "凭证生成成功",
  "data": {
    "upload_url": "https://hruser.oss-cn-beijing.aliyuncs.com/resumes/user_7_1717000000.pdf?Expires=...",
    "file_key": "resumes/user_7_1717000000.pdf"
  }
}
```

### 直传 OSS

```bash
curl -X PUT "$UPLOAD_URL" \
  -H "Content-Type: application/octet-stream" \
  --data-binary @resume.pdf
```

### 简历投递

```bash
curl -X POST "$BASE_URL/candidate/job/42/apply" \
  -H "Authorization: Bearer $CANDIDATE_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"resume": "resumes/user_7_1717000000.pdf"}'
```

`resume` 字段即上传后获得的 `file_key`。

## 格式限制

仅允许以下格式：`.pdf`、`.doc`、`.docx`。后端会校验扩展名。

## 安全设计

- 签名 URL 有效期 10 分钟
- 文件内容不经过应用服务器
- OSS Bucket 配置 CORS，仅允许 PUT 和 GET
- 上传后自动同步更新 `candidate_profile.resume_url`

详细 API 参考请查看 [reference/api.md](reference/api.md)。
