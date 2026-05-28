// logic-grpc-service/db/db.go
package db

import (
	"log"
	"time"

	"logic-grpc-service/config"
	"logic-grpc-service/model" // 1. 记得引入 model 包

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitMySQL() {
	var err error
	dsn := config.AppConfig.MySQL.DSN

	maxRetries := 5
	for i := 0; i < maxRetries; i++ {
		DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		if err == nil {
			break
		}
		log.Printf("第 %d 次连接 MySQL 失败，3秒后重试...", i+1)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		log.Fatalf("连接 MySQL 彻底失败，微服务退出: %v", err)
	}

	// 确保将其追加到现有的迁移列表中
	err = DB.AutoMigrate(
		&model.User{},
		&model.Job{},
		&model.Application{},
		&model.CandidateProfile{}, // 【新增】候选人档案
		&model.AIChatHistory{},    // 【新增】AI 对话历史
	)
	if err != nil {
		log.Fatalf("表结构迁移失败: %v", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatalf("获取底层数据库实例失败: %v", err)
	}

	sqlDB.SetMaxIdleConns(config.AppConfig.MySQL.MaxIdleConns)
	sqlDB.SetMaxOpenConns(config.AppConfig.MySQL.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("MySQL 连接池初始化成功！")
}
