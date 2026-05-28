// logic-grpc-service/utils/config.go
package utils

import (
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	OSS struct {
		Endpoint        string `yaml:"endpoint"`
		AccessKeyID     string `yaml:"access_key_id"`
		AccessKeySecret string `yaml:"access_key_secret"`
		BucketName      string `yaml:"bucket_name"`
	} `yaml:"oss"`
	LLM struct { // 【新增】
		BaseURL string `yaml:"base_url"`
		APIKey  string `yaml:"api_key"`
		Model   string `yaml:"model"`
	} `yaml:"llm"`
}

var AppConfig Config

// LoadConfig 在 main.go 启动时调用
func LoadConfig() {
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		log.Fatalf("读取配置文件 config.yaml 失败: %v", err)
	}
	if err := yaml.Unmarshal(data, &AppConfig); err != nil {
		log.Fatalf("解析 config.yaml 失败: %v", err)
	}
}
