// logic-grpc-service/model/ai_chat_history.go
package model

import (
	"time"
)

// AIChatHistory AI 对话历史记录表 (一问一答成对存储)
type AIChatHistory struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	HRID      int64     `gorm:"type:bigint;not null;index" json:"hr_id"` // 绑定 HR 管理员账号 ID
	Query     string    `gorm:"type:text;not null" json:"query"`         // HR 输入的自然语言提问
	Answer    string    `gorm:"type:text;not null" json:"answer"`        // Eino 大模型返回的统计回答
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 指定表名
func (AIChatHistory) TableName() string {
	return "ai_chat_history"
}
