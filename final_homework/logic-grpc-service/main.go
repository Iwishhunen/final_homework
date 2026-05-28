// logic-grpc-service/main.go
package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"logic-grpc-service/config"
	"logic-grpc-service/db"
	"logic-grpc-service/pb"
	"logic-grpc-service/service"
	"logic-grpc-service/service/agent"
	"logic-grpc-service/utils"

	"google.golang.org/grpc"
)

func main() {
	config.LoadConfig()
	utils.LoadConfig()
	db.InitMySQL()

	// 初始化 Eino ReAct Agent
	chatAgent, err := agent.NewChatAgent(
		context.Background(),
		utils.AppConfig.LLM.APIKey,
		utils.AppConfig.LLM.Model,
		utils.AppConfig.LLM.BaseURL,
		"skills",
	)
	if err != nil {
		log.Printf("警告：AI Agent 初始化失败，AI 功能不可用: %v", err)
	}

	// 注意：确保 config.yaml 里有 server.port 配置，或者这里写死 9090
	lis, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()

	// 挂载核心业务实现类（将 ChatAgent 注入到 Service 中）
	svc := &service.UserServiceImpl{ChatAgent: chatAgent}
	pb.RegisterLogicServiceServer(s, svc)

	fmt.Println("Logic gRPC Service is running on port 9090...")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
