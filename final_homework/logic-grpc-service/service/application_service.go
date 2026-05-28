// logic-grpc-service/service/application_service.go
package service

import (
	"context"
	"errors"

	"logic-grpc-service/db"
	"logic-grpc-service/model"
	"logic-grpc-service/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// ApplyJob 实现求职者投递简历逻辑
func (s *UserServiceImpl) ApplyJob(ctx context.Context, req *pb.ApplyJobRequest) (*pb.ApplyJobResponse, error) {
	// 1. 基础参数校验
	if req.JobId <= 0 || req.CandidateId <= 0 || req.Resume == "" {
		return nil, status.Errorf(codes.InvalidArgument, "岗位ID、求职者ID和简历内容不能为空")
	}
	// 【大作业硬性拦截 1】: 强校验是否完善了结构化个人资料
	var profile model.CandidateProfile
	if err := db.DB.Where("user_id = ?", req.CandidateId).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.FailedPrecondition, "资料未完善：请先填写个人结构化档案信息")
		}
		return nil, status.Errorf(codes.Internal, "校验个人档案异常")
	}

	// 进一步校验各必填项是否为空
	if profile.FullName == "" || profile.Phone == "" || profile.Education == "" || profile.School == "" || profile.Experience == "" || profile.Skills == "" {
		return nil, status.Errorf(codes.FailedPrecondition, "资料未完善：请补齐姓名、学校、学历及技能标签等必选项")
	}

	// 【大作业硬性拦截 2】: 强校验是否在云端上传了合规简历 (OSS直传链路打通前，我们先卡住该字段是否为空)
	if profile.ResumeURL == "" {
		return nil, status.Errorf(codes.FailedPrecondition, "简历未上传：请先前往附件区上传您的 PDF/DOC/DOCX 格式简历")
	}
	// 2. 岗位状态校验：检查岗位是否存在，且是否在招
	var job model.Job
	if err := db.DB.First(&job, req.JobId).Error; err != nil {
		return nil, status.Errorf(codes.NotFound, "该岗位不存在")
	}
	if job.Status == 0 {
		return nil, status.Errorf(codes.FailedPrecondition, "抱歉，该岗位已下线，停止接收简历投递")
	}

	// 3. 防重投校验：检查数据库中是否已经有该求职者投递该岗位的记录
	var existingApp model.Application
	err := db.DB.Where("job_id = ? AND candidate_id = ?", req.JobId, req.CandidateId).First(&existingApp).Error
	if err == nil {
		return nil, status.Errorf(codes.AlreadyExists, "您已经投递过该岗位，请勿重复投递")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Errorf(codes.Internal, "数据库查询异常")
	}

	// 4. 构建数据模型并落库
	newApp := model.Application{
		JobID:       req.JobId,
		CandidateID: req.CandidateId,
		Resume:      req.Resume,
		Status:      1, // 状态 1 代表“待处理”
	}

	if err := db.DB.Create(&newApp).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "投递简历落库失败: %v", err)
	}

	return &pb.ApplyJobResponse{
		ApplicationId: newApp.ID,
	}, nil
}

// GetApplicationList HR 获取收到的简历列表（含候选人档案 + 分页）
func (s *UserServiceImpl) GetApplicationList(ctx context.Context, req *pb.GetApplicationListRequest) (*pb.GetApplicationListResponse, error) {
	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(req.PageSize)
	if pageSize <= 0 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize

	query := db.DB.Model(&model.Application{}).
		Joins("JOIN job ON job.id = application.job_id").
		Where("job.hr_id = ?", req.HrId)

	if req.JobId > 0 {
		query = query.Where("application.job_id = ?", req.JobId)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "获取简历总数失败: %v", err)
	}

	var apps []model.Application
	if err := query.Select("application.*").Order("application.created_at desc").Offset(offset).Limit(pageSize).Find(&apps).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "查询简历列表失败: %v", err)
	}

	// 查询每个申请对应的候选人档案
	var pbApps []*pb.ApplicationItem
	for _, app := range apps {
		item := &pb.ApplicationItem{
			Id:          app.ID,
			JobId:       app.JobID,
			CandidateId: app.CandidateID,
			Resume:      app.Resume,
			Status:      int32(app.Status),
			CreatedAt:   app.CreatedAt.Format("2006-01-02 15:04:05"),
		}

		// 查询候选人档案
		var profile model.CandidateProfile
		if err := db.DB.Where("user_id = ?", app.CandidateID).First(&profile).Error; err == nil {
			item.CandidateName = profile.FullName
			item.CandidatePhone = profile.Phone
			item.CandidateEducation = profile.Education
			item.CandidateSchool = profile.School
			item.CandidateExperience = profile.Experience
			item.CandidateSkills = profile.Skills
		}

		pbApps = append(pbApps, item)
	}

	return &pb.GetApplicationListResponse{Total: total, List: pbApps}, nil
}

// ProcessApplication HR 审批简历
func (s *UserServiceImpl) ProcessApplication(ctx context.Context, req *pb.ProcessApplicationRequest) (*pb.ProcessApplicationResponse, error) {
	if req.Status != 2 && req.Status != 3 {
		return nil, status.Errorf(codes.InvalidArgument, "非法的审批状态")
	}

	var app model.Application
	// 校验简历是否存在
	if err := db.DB.First(&app, req.ApplicationId).Error; err != nil {
		return nil, status.Errorf(codes.NotFound, "未找到该投递记录")
	}

	// 防越权：查出关联的岗位，确认这个岗位是不是当前 HR 发的
	var job model.Job
	if err := db.DB.First(&job, app.JobID).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "关联岗位信息异常")
	}
	if job.HRID != req.HrId {
		return nil, status.Errorf(codes.PermissionDenied, "越权操作：无权审批他人的岗位简历")
	}

	// 状态流转
	app.Status = int8(req.Status)
	if err := db.DB.Save(&app).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "更新审批状态失败")
	}

	return &pb.ProcessApplicationResponse{}, nil
}

// GetMyApplications 候选人查看自己的投递记录及状态
func (s *UserServiceImpl) GetMyApplications(ctx context.Context, req *pb.GetMyApplicationsRequest) (*pb.GetMyApplicationsResponse, error) {
	var apps []model.Application
	db.DB.Where("candidate_id = ?", req.CandidateId).Order("created_at desc").Find(&apps)

	var list []*pb.MyApplicationItem
	for _, app := range apps {
		item := &pb.MyApplicationItem{
			Id:        app.ID,
			JobId:     app.JobID,
			Status:    int32(app.Status),
			CreatedAt: app.CreatedAt.Format("2006-01-02 15:04:05"),
		}

		var job model.Job
		if err := db.DB.First(&job, app.JobID).Error; err == nil {
			item.JobTitle = job.Title
			item.Company = job.Company
			item.Salary = job.Salary
			item.Location = job.Location
		}

		list = append(list, item)
	}

	return &pb.GetMyApplicationsResponse{List: list}, nil
}

// UpsertCandidateProfile 创建或同步更新候选人档案
func (s *UserServiceImpl) UpsertCandidateProfile(ctx context.Context, req *pb.UpsertCandidateProfileRequest) (*pb.UpsertCandidateProfileResponse, error) {
	var profile model.CandidateProfile

	// 检查档案是否已经存在
	err := db.DB.Where("user_id = ?", req.UserId).First(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 不存在则创建新档案
		profile = model.CandidateProfile{
			UserID:     req.UserId,
			FullName:   req.FullName,
			Phone:      req.Phone,
			Education:  req.Education,
			School:     req.School,
			Experience: req.Experience,
			Skills:     req.Skills,
		}
		if err := db.DB.Create(&profile).Error; err != nil {
			return nil, status.Errorf(codes.Internal, "创建个人档案失败: %v", err)
		}
	} else if err == nil {
		// 存在则同步更新相关字段
		profile.FullName = req.FullName
		profile.Phone = req.Phone
		profile.Education = req.Education
		profile.School = req.School
		profile.Experience = req.Experience
		profile.Skills = req.Skills
		if err := db.DB.Save(&profile).Error; err != nil {
			return nil, status.Errorf(codes.Internal, "更新个人档案失败: %v", err)
		}
	} else {
		return nil, status.Errorf(codes.Internal, "数据库异常: %v", err)
	}

	return &pb.UpsertCandidateProfileResponse{}, nil
}

// GetCandidateProfile 获取候选人结构化档案
func (s *UserServiceImpl) GetCandidateProfile(ctx context.Context, req *pb.GetCandidateProfileRequest) (*pb.GetCandidateProfileResponse, error) {
	var profile model.CandidateProfile
	if err := db.DB.Where("user_id = ?", req.UserId).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "尚未建立个人档案")
		}
		return nil, status.Errorf(codes.Internal, "查询档案失败")
	}

	return &pb.GetCandidateProfileResponse{
		Id:         profile.ID,
		UserId:     profile.UserID,
		FullName:   profile.FullName,
		Phone:      profile.Phone,
		Education:  profile.Education,
		School:     profile.School,
		Experience: profile.Experience,
		Skills:     profile.Skills,
		ResumeUrl:  profile.ResumeURL,
	}, nil
}

// CancelApplication 候选人取消待处理的投递
func (s *UserServiceImpl) CancelApplication(ctx context.Context, req *pb.CancelApplicationRequest) (*pb.CancelApplicationResponse, error) {
	if req.ApplicationId == 0 || req.CandidateId == 0 {
		return nil, status.Errorf(codes.InvalidArgument, "参数不完整")
	}

	result := db.DB.Where("id = ? AND candidate_id = ? AND status = 1", req.ApplicationId, req.CandidateId).Delete(&model.Application{})
	if result.Error != nil {
		return nil, status.Errorf(codes.Internal, "取消投递失败: %v", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, status.Errorf(codes.NotFound, "投递记录不存在、已处理或无权操作")
	}

	return &pb.CancelApplicationResponse{Success: true}, nil
}
