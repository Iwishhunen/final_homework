// logic-grpc-service/model/application.go
package model

import (
	"time"
)

// Application 对应数据库中的 application 表，记录求职者的投递信息
type Application struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	JobID       int64     `gorm:"type:bigint;not null;index" json:"job_id"`       // 投递的岗位 ID
	CandidateID int64     `gorm:"type:bigint;not null;index" json:"candidate_id"` // 求职者 ID
	Resume      string    `gorm:"type:text;not null" json:"resume"`               // 简历内容 (为简化演示，此处使用纯文本或URL)
	Status      int8      `gorm:"type:tinyint;default:1" json:"status"`           // 状态: 1-待处理, 2-已通过, 3-已拒绝
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 指定表名
func (Application) TableName() string {
	return "application"
}
