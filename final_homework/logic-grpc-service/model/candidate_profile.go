// logic-grpc-service/model/candidate_profile.go
package model

import (
	"time"
)

// CandidateProfile 候选人结构化档案表
type CandidateProfile struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     int64     `gorm:"type:bigint;not null;uniqueIndex" json:"user_id"` // 关联到 user 表的 candidate
	FullName   string    `gorm:"type:varchar(50);not null" json:"full_name"`      // 姓名
	Phone      string    `gorm:"type:varchar(20);not null" json:"phone"`          // 联系电话
	Education  string    `gorm:"type:varchar(50);not null" json:"education"`      // 最高学历
	School     string    `gorm:"type:varchar(100);not null" json:"school"`        // 毕业院校
	Experience string    `gorm:"type:text;not null" json:"experience"`            // 工作/项目经历
	Skills     string    `gorm:"type:varchar(255);not null" json:"skills"`        // 核心技能标签
	ResumeURL  string    `gorm:"type:varchar(500)" json:"resume_url"`             // 预留：私有 OSS 签名 URL 或 文件路径
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 指定表名
func (CandidateProfile) TableName() string {
	return "candidate_profile"
}
