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
// Skill 1: 岗位分析 — query_jobs / job_stats
// ============================================================

type queryJobsInput struct {
	Status int32 `json:"status,omitempty"` // 1=在招, 0=已下线, 不传=全部
}

type jobItem struct {
	ID             int64  `json:"id"`
	Title          string `json:"title"`
	Company        string `json:"company"`
	Salary         string `json:"salary"`
	Location       string `json:"location"`
	Status         string `json:"status"`
	ApplicantCount int64  `json:"applicant_count"`
	Description    string `json:"description"`
	Requirements   string `json:"requirements"`
}

func NewQueryJobsTool() tool.InvokableTool {
	return utils.NewTool(
		&schema.ToolInfo{
			Name: "query_jobs",
			Desc: "查询当前HR发布的岗位列表及每个岗位的投递人数。可筛选在招或已下线状态。",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
				"status": {Type: "integer", Desc: "岗位状态：1=在招, 0=已下线, 不传查全部"},
			}),
		},
		func(ctx context.Context, input *queryJobsInput) (output string, err error) {
			hrID := ctx.Value("hr_id").(int64)

			var jobs []model.Job
			q := db.DB.Where("hr_id = ?", hrID)
			if input.Status != 0 {
				q = q.Where("status = ?", input.Status)
			}
			if err := q.Find(&jobs).Error; err != nil {
				return "", fmt.Errorf("查询岗位失败: %w", err)
			}

			var result []jobItem
			for _, job := range jobs {
				var count int64
				db.DB.Model(&model.Application{}).Where("job_id = ?", job.ID).Count(&count)

				statusLabel := "在招"
				if job.Status == 0 {
					statusLabel = "已下线"
				}
				result = append(result, jobItem{
					ID:             job.ID,
					Title:          job.Title,
					Company:        job.Company,
					Salary:         job.Salary,
					Location:       job.Location,
					Status:         statusLabel,
					ApplicantCount: count,
					Description:    job.Description,
					Requirements:   job.Requirements,
				})
			}

			data, _ := json.Marshal(result)
			return string(data), nil
		},
	)
}

type jobStatsOutput struct {
	TotalJobs       int64 `json:"total_jobs"`
	ActiveJobs      int64 `json:"active_jobs"`
	OfflineJobs     int64 `json:"offline_jobs"`
	TotalApplicants int64 `json:"total_applicants"`
	ApprovedCount   int64 `json:"approved_count"`
	RejectedCount   int64 `json:"rejected_count"`
	PendingCount    int64 `json:"pending_count"`
}

func NewJobStatsTool() tool.InvokableTool {
	return utils.NewTool(
		&schema.ToolInfo{
			Name: "job_stats",
			Desc: "获取当前HR的招聘全局统计数据，包括岗位数、投递总数、通过/拒绝/待处理数量。",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{}),
		},
		func(ctx context.Context, input *struct{}) (output string, err error) {
			hrID := ctx.Value("hr_id").(int64)

			var stats jobStatsOutput
			db.DB.Model(&model.Job{}).Where("hr_id = ? AND status = 1", hrID).Count(&stats.ActiveJobs)
			db.DB.Model(&model.Job{}).Where("hr_id = ? AND status = 0", hrID).Count(&stats.OfflineJobs)
			stats.TotalJobs = stats.ActiveJobs + stats.OfflineJobs

			db.DB.Table("application").
				Joins("JOIN job ON job.id = application.job_id").
				Where("job.hr_id = ?", hrID).
				Count(&stats.TotalApplicants)

			db.DB.Table("application").
				Joins("JOIN job ON job.id = application.job_id").
				Where("job.hr_id = ? AND application.status = 1", hrID).
				Count(&stats.PendingCount)

			db.DB.Table("application").
				Joins("JOIN job ON job.id = application.job_id").
				Where("job.hr_id = ? AND application.status = 2", hrID).
				Count(&stats.ApprovedCount)

			db.DB.Table("application").
				Joins("JOIN job ON job.id = application.job_id").
				Where("job.hr_id = ? AND application.status = 3", hrID).
				Count(&stats.RejectedCount)

			data, _ := json.Marshal(stats)
			return string(data), nil
		},
	)
}
