# 智能招聘系统

基于 **Gin + gRPC + React** 的全栈招聘平台，支持 HR 岗位管理、候选人投递、AI 智能问答与 OSS 简历直传。

## 技术架构

```text
客户端 (React + Vite)
  ├── hr-frontend (:3000)       # HR 管理端
  └── user-frontend (:3001)     # 求职者端
      │
      ▼
Nginx (:80)
      │
      ▼
web-gin-service (:8080)         # Gin HTTP 网关
      │  gRPC
      ▼
logic-grpc-service (:9090)      # Logic 业务服务
      │
      ▼
MySQL (:3306) + 阿里云 OSS
```

## 环境要求

- Go 1.21+
- Node.js 18+
- MySQL 8.0
- Docker & Docker Compose（可选）

## 快速启动

### 1. 启动后端（Docker Compose）

```bash
cd final_homework
docker-compose up -d
```

**提示：** 首次启动前需先构建前端产物：

```bash
cd hr-frontend && npm install && npm run build
cd ../user-frontend && npm install && npm run build
```

这将启动 MySQL、gRPC Logic 服务、Gin Web 网关、Nginx。

### 2. 配置密钥

后端密钥配置文件位于 `logic-grpc-service/config.yaml`，结构如下。

```yaml
server:
  port: 9090

mysql:
  dsn: "root:123456@tcp(mysql:3306)/recruitment_db?charset=utf8mb4&parseTime=True&loc=Local"
  max_idle_conns: 10
  max_open_conns: 100

jwt:
  secret: "your_super_secret_key_change_in_prod"
  expire_hours: 2

oss:
  endpoint: "oss-cn-guangzhou.aliyuncs.com"
  access_key_id: "你的AccessKeyId"
  access_key_secret: "你的AccessKeySecret"
  bucket_name: "你的Bucket名称"

llm:
  base_url: "https://api.deepseek.com"
  api_key: "你的DeepSeek API Key"
  model: "deepseek-v4-pro"
```

> **注意：** config.yaml 已加入 .gitignore，不会被提交到仓库。

### 3. 启动前端

```bash
# HR 管理端
cd hr-frontend
npm install
npm run dev        # 访问 http://localhost:3000

# 求职者端
cd user-frontend
npm install
npm run dev        # 访问 http://localhost:3001
```

前端开发服务器已配置 API 代理，自动将 `/api` 请求转发至 `http://localhost:80`（Nginx）。

### 4. 不使用 Docker

如果不用 Docker，需手动启动 MySQL 并修改 `config.yaml` 中 MySQL DSN 为本地地址，然后：

```bash
cd logic-grpc-service && go run main.go
cd web-gin-service && go run main.go
```

## 项目亮点

1. **gRPC 微服务架构**：Web 层仅做鉴权和参数校验，所有业务逻辑集中在 Logic 层，通过 gRPC 协议通信
2. **JWT + RBAC 鉴权**：HR 与候选人角色隔离，所有写操作均在后端校验身份与数据归属
3. **OSS 云端直传**：简历文件由前端直传阿里云 OSS，无需经过应用服务器中转，签名 URL 有时效限制
4. **AI 简历解析**：上传简历后自动提取姓名、学历、学校、技能等结构化字段，辅助候选人快速完善档案
5. **Eino ReAct Agent 智能对话**：基于字节跳动 Eino 框架的 ReAct Agent 架构，定义 4 个 Tool（query_jobs、query_candidates、education_analysis、job_stats），Agent 自动完成意图识别→选择 Tool→查询 MySQL→汇总回答，全程由 Eino 编排，不裸调 HTTP 直连大模型
6. **安全设计**：BCrypt 密码加密、岗位状态下线保留数据、防越权校验、防重复投递，所有安全逻辑在后端闭环
