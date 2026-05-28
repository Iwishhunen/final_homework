// logic-grpc-service/service/user_service.go
package service

import (
	"context"
	"errors"

	"logic-grpc-service/db"
	"logic-grpc-service/model"
	"logic-grpc-service/pb"
	"logic-grpc-service/service/agent"
	"logic-grpc-service/utils"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// UserServiceImpl 承载与用户相关的 gRPC 业务实现
type UserServiceImpl struct {
	pb.UnimplementedLogicServiceServer
	ChatAgent *agent.ChatAgent // Eino ReAct Agent，处理 AI 对话
}

// Register 实现用户注册逻辑
func (s *UserServiceImpl) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	// 1. 基础参数校验
	if req.Phone == "" || req.Password == "" || req.Role == "" {
		return nil, status.Errorf(codes.InvalidArgument, "手机号、密码和角色不能为空")
	}
	if req.Role != "hr" && req.Role != "candidate" {
		return nil, status.Errorf(codes.InvalidArgument, "角色非法，仅支持 hr 或 candidate")
	}

	// 2. 账号查重检测
	var existingUser model.User
	err := db.DB.Where("phone = ?", req.Phone).First(&existingUser).Error
	if err == nil {
		// 没报错说明查到了，手机号已被注册
		return nil, status.Errorf(codes.AlreadyExists, "该手机号已注册")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		// 数据库系统层面报错
		return nil, status.Errorf(codes.Internal, "数据库查询异常: %v", err)
	}

	// 3. 密码加密
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "密码加密失败: %v", err)
	}

	// 4. 构建数据模型并落库
	newUser := model.User{
		Username: req.Username,
		Phone:    req.Phone,
		Password: hashedPassword,
		Role:     req.Role,
		Status:   1, // 默认正常
	}

	if err := db.DB.Create(&newUser).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "创建用户记录失败: %v", err)
	}

	// 5. 成功返回全局自增的用户 ID
	return &pb.RegisterResponse{
		UserId: newUser.ID,
	}, nil
}

// Login 实现用户登录校验逻辑
func (s *UserServiceImpl) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	// 1. 基础参数校验
	if req.Phone == "" || req.Password == "" || req.Role == "" {
		return nil, status.Errorf(codes.InvalidArgument, "手机号、密码和角色不能为空")
	}

	// 2. 根据手机号查询用户
	var user model.User
	err := db.DB.Where("phone = ? AND role = ?", req.Phone, req.Role).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "账号不存在或角色不匹配")
		}
		return nil, status.Errorf(codes.Internal, "数据库查询异常")
	}

	// 3. 校验密码 (复用我们之前写的工具类)
	if !utils.CheckPasswordHash(req.Password, user.Password) {
		return nil, status.Errorf(codes.Unauthenticated, "密码错误")
	}

	// 4. 校验账号状态
	if user.Status == 0 {
		return nil, status.Errorf(codes.PermissionDenied, "该账号已被禁用")
	}

	// 5. 校验通过，仅返回关键信息，不发 JWT
	return &pb.LoginResponse{
		UserId:   user.ID,
		Role:     user.Role,
		Username: user.Username,
	}, nil
}

// UpdateAccount 修改账号信息（用户名、手机号、密码）
func (s *UserServiceImpl) UpdateAccount(ctx context.Context, req *pb.UpdateAccountRequest) (*pb.UpdateAccountResponse, error) {
	if req.UserId == 0 {
		return nil, status.Errorf(codes.InvalidArgument, "用户ID不能为空")
	}

	var user model.User
	if err := db.DB.First(&user, req.UserId).Error; err != nil {
		return nil, status.Errorf(codes.NotFound, "账号不存在")
	}

	if req.Password != "" {
		if req.OldPassword == "" {
			return nil, status.Errorf(codes.InvalidArgument, "修改密码需要提供旧密码")
		}
		if !utils.CheckPasswordHash(req.OldPassword, user.Password) {
			return nil, status.Errorf(codes.Unauthenticated, "旧密码错误")
		}
		hashed, err := utils.HashPassword(req.Password)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "密码加密失败")
		}
		user.Password = hashed
	}

	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Phone != "" && req.Phone != user.Phone {
		var dup model.User
		if err := db.DB.Where("phone = ? AND id != ?", req.Phone, req.UserId).First(&dup).Error; err == nil {
			return nil, status.Errorf(codes.AlreadyExists, "该手机号已被其他账号使用")
		}
		user.Phone = req.Phone
	}

	if err := db.DB.Save(&user).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "更新账号信息失败")
	}

	return &pb.UpdateAccountResponse{Success: true}, nil
}

// DeleteAccount 注销账户（软删除，status=0）
func (s *UserServiceImpl) DeleteAccount(ctx context.Context, req *pb.DeleteAccountRequest) (*pb.DeleteAccountResponse, error) {
	if req.UserId == 0 {
		return nil, status.Errorf(codes.InvalidArgument, "用户ID不能为空")
	}

	result := db.DB.Model(&model.User{}).Where("id = ? AND status = 1", req.UserId).Update("status", 0)
	if result.Error != nil {
		return nil, status.Errorf(codes.Internal, "注销失败: %v", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, status.Errorf(codes.NotFound, "账号不存在或已注销")
	}

	return &pb.DeleteAccountResponse{Success: true}, nil
}
