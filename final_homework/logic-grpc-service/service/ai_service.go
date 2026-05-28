// logic-grpc-service/service/ai_service.go
package service

import (
	"context"
	"fmt"

	"logic-grpc-service/db"
	"logic-grpc-service/model"
	"logic-grpc-service/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// AskAIHelper 处理 HR 的自然语言提问，通过 Eino ReAct Agent 自动选择工具查询数据
func (s *UserServiceImpl) AskAIHelper(ctx context.Context, req *pb.AIChatRequest) (*pb.AIChatResponse, error) {
	if req.Query == "" {
		return nil, status.Errorf(codes.InvalidArgument, "提问不能为空")
	}

	// 将 HR ID 注入 context，供 tool 调用时获取
	ctx = context.WithValue(ctx, "hr_id", req.HrId)

	if s.ChatAgent == nil {
		return nil, status.Errorf(codes.Unavailable, "AI 助手未启用，请检查 LLM 配置")
	}

	answer, err := s.ChatAgent.Chat(ctx, req.Query)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "AI 处理失败: %v", err)
	}

	// 问答成对存入历史表
	chatHistory := model.AIChatHistory{
		HRID:   req.HrId,
		Query:  req.Query,
		Answer: answer,
	}
	if err := db.DB.Create(&chatHistory).Error; err != nil {
		fmt.Printf("警告：AI历史记录落库失败: %v\n", err)
	}

	return &pb.AIChatResponse{Answer: answer}, nil
}

// GetAIChatHistory 获取 HR 的历史对话记录
func (s *UserServiceImpl) GetAIChatHistory(ctx context.Context, req *pb.GetChatHistoryRequest) (*pb.GetChatHistoryResponse, error) {
	var histories []model.AIChatHistory
	if err := db.DB.Where("hr_id = ?", req.HrId).Order("created_at asc").Find(&histories).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "获取历史对话失败: %v", err)
	}

	var pbList []*pb.ChatHistoryItem
	for _, h := range histories {
		pbList = append(pbList, &pb.ChatHistoryItem{
			Query:     h.Query,
			Answer:    h.Answer,
			CreatedAt: h.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &pb.GetChatHistoryResponse{List: pbList}, nil
}
