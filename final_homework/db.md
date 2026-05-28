# 智能招聘系统 — 数据库设计文档

## 版本历史

| 版本 | 日期 | 作者 | 变更说明 |
|------|------|------|----------|
| v3.0.0 | 2026-05-24 | 开发团队 | 新增 user.username、job.company、job.requirements 字段 |
| v2.0.0 | 2026-05-24 | 开发团队 | 重构：对齐 GORM AutoMigrate 实际模型 |
| v1.0.0 | — | — | 初始版本 |

---

## 一、设计规范

| 规范项 | 约定 | 说明 |
|--------|------|------|
| 字符集 | `utf8mb4` | 全库全表统一 |
| 排序规则 | `utf8mb4_general_ci` | 大小写不敏感 |
| 存储引擎 | `InnoDB` | 事务 ACID + 行级锁 |
| 主键策略 | `BIGINT AUTO_INCREMENT` | 自增主键 |
| 时间字段 | `created_at` / `updated_at` | GORM autoCreateTime/autoUpdateTime 自动维护 |
| 外键约束 | **逻辑外键** | 仅建索引，不设物理 FOREIGN KEY |
| 密码存储 | BCrypt | `user.password` 存储 BCrypt 哈希值 |
| 软删除 | `status` 字段 | 岗位下线、用户禁用均通过状态位控制 |

---

## 二、数据库组成

```
MySQL (recruitment_db)
├── user                  # 全局用户账号表
├── job                   # 招聘岗位表
├── application           # 投递记录表
├── candidate_profile     # 候选人结构化档案表
└── ai_chat_history       # AI 对话历史表
```

### 2.1 与上一版本的变更对照

| 表 | 变更 |
|----|------|
| user | +`username` varchar(50)，注册时填写，登录时返回 |
| job | +`company` varchar(100)，公司名称；+`requirements` text，岗位要求 |
| application | 不变 |
| candidate_profile | 不变 |
| ai_chat_history | 不变 |

---

## 三、表结构详细定义

### 3.1 全局用户账号表 (`user`)

**职责：** 存储 HR 与求职者的登录凭据，通过 `role` 字段区分角色身份。

**GORM 模型：** `logic-grpc-service/model/user.go`

```sql
CREATE TABLE `user` (
  `id`         BIGINT       AUTO_INCREMENT PRIMARY KEY COMMENT '主键，自增',
  `username`   VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '用户名/昵称',
  `phone`      VARCHAR(20)  NOT NULL COMMENT '手机号，登录账号',
  `password`   VARCHAR(100) NOT NULL COMMENT 'BCrypt 加密密文',
  `role`       VARCHAR(20)  NOT NULL COMMENT '角色标识：hr | candidate',
  `status`     TINYINT      DEFAULT 1 COMMENT '账号状态：1-正常 0-禁用',
  `created_at` DATETIME(3)  NOT NULL COMMENT '注册时间',
  `updated_at` DATETIME(3)  NOT NULL COMMENT '最近更新时间',

  UNIQUE KEY `uk_phone` (`phone`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
  COMMENT='全局用户账号表';
```

**字段约束 (GORM)：**

| 字段 | Go 类型 | Tag | 说明 |
|------|---------|-----|------|
| id | int64 | `primaryKey;autoIncrement` | |
| username | string | `type:varchar(50);not null;default:''` | 用户名/昵称，注册时必填 |
| phone | string | `type:varchar(20);uniqueIndex;not null` | |
| password | string | `type:varchar(100);not null` | `json:"-"` 禁止序列化输出 |
| role | string | `type:varchar(20);not null` | |
| status | int8 | `type:tinyint;default:1` | |
| created_at | time.Time | `autoCreateTime` | |
| updated_at | time.Time | `autoUpdateTime` | |

---

### 3.2 招聘岗位表 (`job`)

**职责：** 存储 HR 发布的岗位信息，支持发布、编辑、下线全生命周期管理。

**GORM 模型：** `logic-grpc-service/model/job.go`

```sql
CREATE TABLE `job` (
  `id`           BIGINT       AUTO_INCREMENT PRIMARY KEY COMMENT '岗位主键',
  `hr_id`        BIGINT       NOT NULL COMMENT '发布者 ID，逻辑关联 user.id',
  `title`        VARCHAR(100) NOT NULL COMMENT '岗位名称',
  `description`  TEXT         NOT NULL COMMENT '岗位职责描述',
  `company`      VARCHAR(100) DEFAULT '' COMMENT '公司名称',
  `requirements` TEXT         COMMENT '岗位要求（技能/经验等）',
  `salary`       VARCHAR(50)  DEFAULT '' COMMENT '薪资范围，如 15k-25k',
  `location`     VARCHAR(50)  DEFAULT '' COMMENT '工作地点',
  `status`       TINYINT      DEFAULT 1 COMMENT '1-在招 0-已下线',
  `created_at`   DATETIME(3)  NOT NULL COMMENT '发布时间',
  `updated_at`   DATETIME(3)  NOT NULL COMMENT '最近修改时间',

  INDEX `idx_hr_id` (`hr_id`),
  INDEX `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
  COMMENT='招聘岗位信息表';
```

**字段约束 (GORM)：**

| 字段 | Go 类型 | Tag | 说明 |
|------|---------|-----|------|
| id | int64 | `primaryKey;autoIncrement` | |
| hr_id | int64 | `type:bigint;not null;index` | |
| title | string | `type:varchar(100);not null` | |
| description | string | `type:text;not null` | |
| company | string | `type:varchar(100);default:''` | 公司名称 |
| requirements | string | `type:text` | 岗位要求 |
| salary | string | `type:varchar(50)` | |
| location | string | `type:varchar(50)` | |
| status | int8 | `type:tinyint;default:1` | |
| created_at | time.Time | `autoCreateTime` | |
| updated_at | time.Time | `autoUpdateTime` | |

---

### 3.3 投递记录表 (`application`)

**职责：** 记录候选人投递岗位的流转状态，支持 HR 审批。

**GORM 模型：** `logic-grpc-service/model/application.go`

```sql
CREATE TABLE `application` (
  `id`           BIGINT       AUTO_INCREMENT PRIMARY KEY COMMENT '投递主键',
  `job_id`       BIGINT       NOT NULL COMMENT '投递的岗位 ID',
  `candidate_id` BIGINT       NOT NULL COMMENT '求职者 ID',
  `resume`       TEXT         NOT NULL COMMENT '简历内容（OSS 文件 key）',
  `status`       TINYINT      DEFAULT 1 COMMENT '1-待处理 2-已通过 3-已拒绝',
  `created_at`   DATETIME(3)  NOT NULL COMMENT '投递时间',
  `updated_at`   DATETIME(3)  NOT NULL COMMENT '状态变更时间',

  INDEX `idx_job_id` (`job_id`),
  INDEX `idx_candidate_id` (`candidate_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
  COMMENT='岗位投递记录流转表';
```

**审批状态流转：**

```
ApplyJob → status=1 (待处理)
              ├── Process(2) → status=2 (已通过)
              └── Process(3) → status=3 (已拒绝)
```

> 防止重复投递：service 层查询 `job_id + candidate_id` 组合判断是否已存在记录。

---

### 3.4 候选人结构化档案表 (`candidate_profile`)

**职责：** 存储候选人简历之外的结构化特征数据。

**GORM 模型：** `logic-grpc-service/model/candidate_profile.go`

```sql
CREATE TABLE `candidate_profile` (
  `id`          BIGINT        AUTO_INCREMENT PRIMARY KEY COMMENT '档案主键',
  `user_id`     BIGINT        NOT NULL COMMENT '候选人 ID',
  `full_name`   VARCHAR(50)   NOT NULL COMMENT '真实姓名',
  `phone`       VARCHAR(20)   NOT NULL COMMENT '联系电话',
  `education`   VARCHAR(50)   NOT NULL COMMENT '最高学历',
  `school`      VARCHAR(100)  NOT NULL COMMENT '毕业院校',
  `experience`  TEXT          NOT NULL COMMENT '工作/项目经历',
  `skills`      VARCHAR(255)  NOT NULL COMMENT '核心技能标签',
  `resume_url`  VARCHAR(500)  DEFAULT '' COMMENT 'OSS 简历文件路径',
  `created_at`  DATETIME(3)   NOT NULL COMMENT '首次创建时间',
  `updated_at`  DATETIME(3)   NOT NULL COMMENT '最近更新时间',

  UNIQUE KEY `uk_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
  COMMENT='候选人结构化档案表';
```

> **Upsert 语义：** 接口 `UpsertCandidateProfile` 根据 `user_id` 唯一索引执行创建或更新。
> **resume_url 更新：** 调用 `GetOSSUploadUrl` 时自动同步写入该字段，确保 ApplyJob 校验通过。

---

### 3.5 AI 对话历史表 (`ai_chat_history`)

**职责：** 持久化 HR 与 Eino AI（DeepSeek）的每一次问答。

**GORM 模型：** `logic-grpc-service/model/ai_chat_history.go`

```sql
CREATE TABLE `ai_chat_history` (
  `id`         BIGINT       AUTO_INCREMENT PRIMARY KEY COMMENT '记录主键',
  `hr_id`      BIGINT       NOT NULL COMMENT 'HR 账号 ID',
  `query`      TEXT         NOT NULL COMMENT 'HR 的自然语言提问',
  `answer`     TEXT         NOT NULL COMMENT 'Eino 大模型返回的回答',
  `created_at` DATETIME(3)  NOT NULL COMMENT '对话发生时间',
  `updated_at` DATETIME(3)  NOT NULL COMMENT '更新时间',

  INDEX `idx_hr_id` (`hr_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
  COMMENT='AI 业务对话历史记录表';
```

---

## 四、ER 实体关系图

```
┌──────────────────┐
│      user        │
│──────────────────│
│ PK │ id          │
│    │ username    │
│    │ phone       │
│    │ password    │
│    │ role        │── hr / candidate
│    │ status      │
└────────┬─────────┘
         │
    role='hr'                    role='candidate'
         ▼                            ▼
┌──────────────────┐         ┌──────────────────┐
│      job         │         │candidate_profile │
│──────────────────│         │──────────────────│
│ PK │ id          │         │ PK │ id          │
│ FK │ hr_id       │         │ FK │ user_id     │── 1:1
│    │ title       │         │    │ full_name   │
│    │ description │         │    │ phone       │
│    │ company     │         │    │ education   │
│    │ requirements│         │    │ school      │
│    │ salary      │         │    │ experience  │
│    │ location    │         │    │ skills      │
│    │ status      │         │    │ resume_url  │
└────────┬─────────┘         └──────────────────┘
         │ 1:N
         ▼
┌──────────────────┐         ┌──────────────────┐
│   application    │         │ ai_chat_history  │
│──────────────────│         │──────────────────│
│ PK │ id          │         │ PK │ id          │
│ FK │ job_id      │         │ FK │ hr_id       │
│ FK │ candidate_id│         │    │ query       │
│    │ resume      │         │    │ answer      │
│    │ status      │         └──────────────────┘
└──────────────────┘
```

---

## 五、索引设计总结

| 表 | 索引名 | 类型 | 字段 | 覆盖查询场景 |
|----|--------|------|------|-------------|
| user | PRIMARY | 聚簇 | id | 主键查询 |
| user | uk_phone | 唯一 | phone | 登录、注册去重 |
| job | PRIMARY | 聚簇 | id | 主键查询 |
| job | idx_hr_id | 普通 | hr_id | HR 查自己的岗位列表 |
| job | idx_status | 普通 | status | 岗位大厅过滤在招岗位 |
| application | PRIMARY | 聚簇 | id | 主键查询 |
| application | idx_job_id | 普通 | job_id | 按岗位查投递列表 |
| application | idx_candidate_id | 普通 | candidate_id | 按候选人查投递历史 |
| candidate_profile | PRIMARY | 聚簇 | id | 主键查询 |
| candidate_profile | uk_user_id | 唯一 | user_id | 按用户 ID 查/更新档案 |
| ai_chat_history | PRIMARY | 聚簇 | id | 主键查询 |
| ai_chat_history | idx_hr_id | 普通 | hr_id | 按 HR 拉取对话历史 |

---

## 六、GORM AutoMigrate 初始化

迁移代码位于 `logic-grpc-service/db/db.go`：

```go
err = DB.AutoMigrate(
    &model.User{},
    &model.Job{},
    &model.Application{},
    &model.CandidateProfile{},
    &model.AIChatHistory{},
)
```
