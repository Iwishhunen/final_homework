// logic-grpc-service/service/oss_service.go
package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"logic-grpc-service/db"
	"logic-grpc-service/model"
	"logic-grpc-service/pb"
	"logic-grpc-service/utils"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// GetOSSUploadUrl 获取阿里云 OSS 直传临时签名 URL
func (s *UserServiceImpl) GetOSSUploadUrl(ctx context.Context, req *pb.GetOSSUploadUrlRequest) (*pb.GetOSSUploadUrlResponse, error) {
	ext := strings.ToLower(req.FileExt)
	if ext != ".pdf" && ext != ".doc" && ext != ".docx" {
		return nil, status.Errorf(codes.InvalidArgument, "非法的文件格式，仅支持 PDF、DOC、DOCX")
	}

	client, err := oss.New(utils.AppConfig.OSS.Endpoint, utils.AppConfig.OSS.AccessKeyID, utils.AppConfig.OSS.AccessKeySecret)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "OSS 客户端初始化失败: %v", err)
	}

	bucket, err := client.Bucket(utils.AppConfig.OSS.BucketName)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "获取 OSS Bucket 失败: %v", err)
	}

	fileKey := fmt.Sprintf("resumes/user_%d_%d%s", req.UserId, time.Now().Unix(), ext)

	presignedURL, err := bucket.SignURL(fileKey, oss.HTTPPut, 10*60,
		oss.ContentType("application/octet-stream"),
	)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "生成云端上传凭证失败: %v", err)
	}

	// 同步更新候选人档案中的简历 URL
	var profile model.CandidateProfile
	err = db.DB.Where("user_id = ?", req.UserId).First(&profile).Error
	if err == nil {
		profile.ResumeURL = fileKey
		db.DB.Save(&profile)
	} else if err == gorm.ErrRecordNotFound {
		db.DB.Create(&model.CandidateProfile{
			UserID:    req.UserId,
			ResumeURL: fileKey,
		})
	}

	return &pb.GetOSSUploadUrlResponse{
		UploadUrl: presignedURL,
		FileKey:   fileKey,
	}, nil
}

// GetResumeDownloadUrl 为 HR 生成简历下载的临时签名 URL（5分钟有效）
func (s *UserServiceImpl) GetResumeDownloadUrl(ctx context.Context, req *pb.GetResumeDownloadUrlRequest) (*pb.GetResumeDownloadUrlResponse, error) {
	if req.FileKey == "" {
		return nil, status.Errorf(codes.InvalidArgument, "文件路径不能为空")
	}

	client, err := oss.New(utils.AppConfig.OSS.Endpoint, utils.AppConfig.OSS.AccessKeyID, utils.AppConfig.OSS.AccessKeySecret)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "OSS 客户端初始化失败: %v", err)
	}

	bucket, err := client.Bucket(utils.AppConfig.OSS.BucketName)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "获取 OSS Bucket 失败: %v", err)
	}

	presignedURL, err := bucket.SignURL(req.FileKey, oss.HTTPGet, 5*60)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "生成下载链接失败: %v", err)
	}

	return &pb.GetResumeDownloadUrlResponse{
		DownloadUrl: presignedURL,
	}, nil
}
