# 岗位管理 API 参考

## 服务地址

使用环境变量 `BASE_URL` 指定，例如 `http://localhost:80/api`。

## 岗位管理

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /hr/jobs | 岗位列表 |
| POST | /hr/job | 发布岗位 |
| PUT | /hr/job/:id | 修改岗位 |
| DELETE | /hr/job/:id | 下线岗位 |

## 简历管理

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /hr/applications | 查看收到的简历 |
| PUT | /hr/application/:id/status | 审批简历（通过/拒绝） |
| GET | /hr/resume/download | 获取简历下载签名URL |

## 投递状态枚举

| status | 含义 |
|--------|------|
| 1 | 待处理 |
| 2 | 已通过 |
| 3 | 已拒绝 |
