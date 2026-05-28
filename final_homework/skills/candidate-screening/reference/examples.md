# 候选人筛选示例

所有示例通过 AI 对话接口（`POST /api/hr/ai/chat`）使用自然语言完成。

## 示例1：按学历筛选

**问题：** "帮我查所有本科学历的候选人"

Agent 调用 `query_candidates(education="本科")`，返回所有本科学历候选人及其档案。

## 示例2：组合筛选

**问题：** "筛选投递了Go后端岗位且学历为硕士的候选人"

Agent 先通过 `query_jobs(title="Go")` 获取岗位ID，再调用 `query_candidates(education="硕士", job_id=1)`。

## 示例3：按投递状态

**问题：** "列出所有已通过和待处理的候选人"

Agent 分别调用 `query_candidates(app_status=2)` 和 `query_candidates(app_status=1)`。

## 示例4：模糊搜索学校

**问题：** "清华的候选人有哪些"

Agent 调用 `query_candidates(school="清华")`，模糊匹配学校名称。
