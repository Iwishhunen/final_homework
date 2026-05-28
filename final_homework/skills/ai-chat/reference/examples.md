# AI 对话示例

所有示例使用环境变量 `BASE_URL` 指定后端地址，例如 `http://localhost:80/api`。

## 示例1：岗位投递统计

**问题：** "我有几个在招岗位？各自收到多少简历？"

```bash
curl -X POST "$BASE_URL/hr/ai/chat" \
  -H "Authorization: Bearer $HR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query": "我有几个在招岗位？各自收到多少简历？"}'
```

Agent 调用 `query_jobs(status=1)` → 返回在招岗位列表及各岗位投递人数。

## 示例2：候选人学历筛选

**问题：** "帮我查所有本科学历的候选人"

```bash
curl -X POST "$BASE_URL/hr/ai/chat" \
  -H "Authorization: Bearer $HR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query": "帮我查所有本科学历的候选人"}'
```

Agent 调用 `query_candidates(education="本科")` → 列出所有匹配者及其档案。

## 示例3：学历分布

**问题：** "候选人的学历分布情况怎么样？"

```bash
curl -X POST "$BASE_URL/hr/ai/chat" \
  -H "Authorization: Bearer $HR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query": "候选人的学历分布情况怎么样？"}'
```

Agent 调用 `education_analysis` → 返回每种学历的人数和百分比。

## 示例4：全局统计

**问题：** "我的招聘整体情况"

```bash
curl -X POST "$BASE_URL/hr/ai/chat" \
  -H "Authorization: Bearer $HR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query": "我的招聘整体情况怎么样"}'
```

Agent 调用 `job_stats` → 返回岗位总数、投递数、通过/拒绝/待处理数量。

## 示例5：组合查询

**问题：** "已通过的候选人有哪些？学历分布如何？"

Agent 调用 `query_candidates(app_status=2)` + `education_analysis`（跨 Skill 组合）
