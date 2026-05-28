// logic-grpc-service/model/user.go
package model

import (
	"time"
)

// User 对应数据库中的 user 表
type User struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string    `gorm:"type:varchar(50);not null;default:''" json:"username"` // 用户名/昵称
	Phone     string    `gorm:"type:varchar(20);uniqueIndex;not null" json:"phone"`
	Password  string    `gorm:"type:varchar(100);not null" json:"-"` // json:"-" 确保密码永不被意外序列化暴露
	Role      string    `gorm:"type:varchar(20);not null" json:"role"`
	Status    int8      `gorm:"type:tinyint;default:1" json:"status"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 指定 GORM 使用的表名（覆盖默认加 s 的复数规则）
func (User) TableName() string {
	return "user"
}
