// logic-grpc-service/service/job_service.go
package service

import (
	"context"

	"logic-grpc-service/db"
	"logic-grpc-service/model"
	"logic-grpc-service/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// PublishJob 实现 HR 发布新岗位的逻辑
func (s *UserServiceImpl) PublishJob(ctx context.Context, req *pb.PublishJobRequest) (*pb.PublishJobResponse, error) {
	// 1. 基础参数校验 (HR ID、标题、描述是必填项)
	if req.HrId <= 0 || req.Title == "" || req.Description == "" {
		return nil, status.Errorf(codes.InvalidArgument, "HR ID、岗位名称和描述不能为空")
	}

	// 2. 构建 Job 模型
	newJob := model.Job{
		HRID:         req.HrId,
		Title:        req.Title,
		Description:  req.Description,
		Company:      req.Company,
		Requirements: req.Requirements,
		Salary:       req.Salary,
		Location:     req.Location,
		Status:       1, // 默认上架招聘中
	}

	// 3. 执行落库
	if err := db.DB.Create(&newJob).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "发布岗位落库失败: %v", err)
	}

	// 4. 返回生成的岗位 ID
	return &pb.PublishJobResponse{
		JobId: newJob.ID,
	}, nil
}

// GetJobList 获取岗位列表 (支持分页)
func (s *UserServiceImpl) GetJobList(ctx context.Context, req *pb.GetJobListRequest) (*pb.GetJobListResponse, error) {
	// 1. 初始化分页参数
	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(req.PageSize)
	if pageSize <= 0 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize

	// 2. 构建查询条件
	query := db.DB.Model(&model.Job{})
	if req.HrId > 0 {
		query = query.Where("hr_id = ?", req.HrId)
	}
	if req.OnlyActive {
		query = query.Where("status = ?", 1)
	}
	// 3. 获取总条数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "获取岗位总数失败: %v", err)
	}

	// 4. 获取分页数据 (按创建时间倒序)
	var jobs []model.Job
	if err := query.Order("created_at desc").Offset(offset).Limit(pageSize).Find(&jobs).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "查询岗位列表失败: %v", err)
	}

	// 5. 将 GORM 的 Model 转换为 Protobuf 的 Message
	var pbJobs []*pb.JobItem
	for _, job := range jobs {
		pbJobs = append(pbJobs, &pb.JobItem{
			Id:           job.ID,
			HrId:         job.HRID,
			Title:        job.Title,
			Company:      job.Company,
			Description:  job.Description,
			Requirements: job.Requirements,
			Salary:       job.Salary,
			Location:     job.Location,
			Status:       int32(job.Status),
			CreatedAt:    job.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &pb.GetJobListResponse{
		Total: total,
		Jobs:  pbJobs,
	}, nil
}

// UpdateJob 修改岗位信息
func (s *UserServiceImpl) UpdateJob(ctx context.Context, req *pb.UpdateJobRequest) (*pb.UpdateJobResponse, error) {
	var job model.Job
	if err := db.DB.First(&job, req.JobId).Error; err != nil {
		return nil, status.Errorf(codes.NotFound, "岗位不存在")
	}

	if job.HRID != req.HrId {
		return nil, status.Errorf(codes.PermissionDenied, "越权操作：无权修改他人的岗位")
	}

	job.Title = req.Title
	job.Description = req.Description
	job.Company = req.Company
	job.Requirements = req.Requirements
	job.Salary = req.Salary
	job.Location = req.Location

	if err := db.DB.Save(&job).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "更新岗位失败: %v", err)
	}

	return &pb.UpdateJobResponse{}, nil
}

// OfflineJob 下线岗位 (软删除)
func (s *UserServiceImpl) OfflineJob(ctx context.Context, req *pb.OfflineJobRequest) (*pb.OfflineJobResponse, error) {
	var job model.Job
	if err := db.DB.First(&job, req.JobId).Error; err != nil {
		return nil, status.Errorf(codes.NotFound, "岗位不存在")
	}

	if job.HRID != req.HrId {
		return nil, status.Errorf(codes.PermissionDenied, "越权操作：无权下线他人的岗位")
	}

	job.Status = 0

	if err := db.DB.Save(&job).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "下线岗位失败: %v", err)
	}

	return &pb.OfflineJobResponse{}, nil
}
