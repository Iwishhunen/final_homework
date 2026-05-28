package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"logic-grpc-service/db"
	"logic-grpc-service/model"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

// ============================================================
// Skill 2: 候选人筛选 — query_candidates
// ============================================================

type queryCandidatesInput struct {
	Education string `json:"education,omitempty"`
	School    string `json:"school,omitempty"`
	JobID     int64  `json:"job_id,omitempty"`
	AppStatus int32  `json:"app_status,omitempty"` // 1=待处理, 2=已通过, 3=已拒绝
}

type candidateItem struct {
	FullName   string `json:"full_name"`
	Phone      string `json:"phone"`
	Education  string `json:"education"`
	School     string `json:"school"`
	Skills     string `json:"skills"`
	Experience string `json:"experience"`
	JobTitle   string `json:"job_title"`
	AppStatus  string `json:"app_status"`
}

func NewQueryCandidatesTool() tool.InvokableTool {
	return utils.NewTool(
		&schema.ToolInfo{
			Name: "query_candidates",
			Desc: "查询投递了当前HR岗位的候选人档案。可按学历、学校、岗位、投递状态筛选。返回候选人的姓名、学历、学校、技能、经历及投递信息。",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
				"education":  {Type: "string", Desc: "学历筛选，如：本科、硕士、博士、大专"},
				"school":     {Type: "string", Desc: "学校名称模糊匹配"},
				"job_id":     {Type: "integer", Desc: "按岗位ID筛选"},
				"app_status": {Type: "integer", Desc: "投递状态：1=待处理, 2=已通过, 3=已拒绝"},
			}),
		},
		func(ctx context.Context, input *queryCandidatesInput) (output string, err error) {
			hrID := ctx.Value("hr_id").(int64)

			subQuery := db.DB.Table("application").
				Select("application.*").
				Joins("JOIN job ON job.id = application.job_id").
				Where("job.hr_id = ?", hrID)
			if input.JobID != 0 {
				subQuery = subQuery.Where("application.job_id = ?", input.JobID)
			}
			if input.AppStatus != 0 {
				subQuery = subQuery.Where("application.status = ?", input.AppStatus)
			}

			var apps []model.Application
			if err := subQuery.Find(&apps).Error; err != nil {
				return "", fmt.Errorf("查询投递记录失败: %w", err)
			}

			var result []candidateItem
			for _, app := range apps {
				var profile model.CandidateProfile
				if err := db.DB.Where("user_id = ?", app.CandidateID).First(&profile).Error; err != nil {
					continue
				}

				if input.Education != "" && profile.Education != input.Education {
					continue
				}
				if input.School != "" {
					hasSchool := false
					for i := 0; i <= len(profile.School)-len(input.School); i++ {
						if profile.School[i:i+len(input.School)] == input.School {
							hasSchool = true
							break
						}
					}
					if !hasSchool {
						continue
					}
				}

				var job model.Job
				db.DB.First(&job, app.JobID)

				statusLabel := "待处理"
				if app.Status == 2 {
					statusLabel = "已通过"
				} else if app.Status == 3 {
					statusLabel = "已拒绝"
				}

				result = append(result, candidateItem{
					FullName:   profile.FullName,
					Phone:      profile.Phone,
					Education:  profile.Education,
					School:     profile.School,
					Skills:     profile.Skills,
					Experience: profile.Experience,
					JobTitle:   job.Title,
					AppStatus:  statusLabel,
				})
			}

			data, _ := json.Marshal(result)
			return string(data), nil
		},
	)
}
