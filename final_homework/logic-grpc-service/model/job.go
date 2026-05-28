// logic-grpc-service/model/job.go
package model

import (
	"time"
)

// Job 对应数据库中的 job 表
type Job struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	HRID        int64     `gorm:"type:bigint;not null;index" json:"hr_id"` // 记录发布该岗位的 HR ID
	Title       string    `gorm:"type:varchar(100);not null" json:"title"` // 岗位名称
	Description string    `gorm:"type:text;not null" json:"description"`   // 岗位描述
	Company      string    `gorm:"type:varchar(100);default:''" json:"company"` // 公司名称
	Requirements string    `gorm:"type:text" json:"requirements"`                // 岗位要求
	Salary       string    `gorm:"type:varchar(50)" json:"salary"`               // 薪资范围 (如 "15k-25k")
	Location    string    `gorm:"type:varchar(50)" json:"location"`        // 工作地点
	Status      int8      `gorm:"type:tinyint;default:1" json:"status"`    // 1: 招聘中, 0: 已下线
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 指定表名
func (Job) TableName() string {
	return "job"
}
