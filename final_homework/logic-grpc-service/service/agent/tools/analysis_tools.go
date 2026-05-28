package tools

import (
	"context"
	"encoding/json"

	"logic-grpc-service/db"
	"logic-grpc-service/model"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

// ============================================================
// Skill 3: 数据洞察 — education_analysis
// ============================================================

type eduStat struct {
	Education string  `json:"education"`
	Count     int     `json:"count"`
	Percent   float64 `json:"percent"`
}

func NewEducationAnalysisTool() tool.InvokableTool {
	return utils.NewTool(
		&schema.ToolInfo{
			Name: "education_analysis",
			Desc: "统计投递当前HR岗位的候选人的学历分布，返回每种学历的人数和百分比。",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{}),
		},
		func(ctx context.Context, input *struct{}) (output string, err error) {
			hrID := ctx.Value("hr_id").(int64)

			var apps []model.Application
			db.DB.Table("application").
				Select("application.candidate_id").
				Joins("JOIN job ON job.id = application.job_id").
				Where("job.hr_id = ?", hrID).
				Find(&apps)

			if len(apps) == 0 {
				return "暂无投递记录，无法进行学历分析", nil
			}

			eduCount := map[string]int{}
			seenUsers := map[int64]bool{}
			for _, app := range apps {
				if seenUsers[app.CandidateID] {
					continue
				}
				seenUsers[app.CandidateID] = true

				var profile model.CandidateProfile
				if err := db.DB.Where("user_id = ?", app.CandidateID).First(&profile).Error; err != nil {
					continue
				}
				if profile.Education != "" {
					eduCount[profile.Education]++
				}
			}

			total := len(seenUsers)
			var stats []eduStat
			for edu, cnt := range eduCount {
				stats = append(stats, eduStat{
					Education: edu,
					Count:     cnt,
					Percent:   float64(cnt) * 100 / float64(total),
				})
			}

			data, _ := json.Marshal(stats)
			return string(data), nil
		},
	)
}
