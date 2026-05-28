// web-gin-service/main.go
package main

import (
	"log"
	"net/http"
	"strconv"
	"web-gin-service/middleware"
	"web-gin-service/pb" // 确保这里的包路径与你的 go.mod 匹配
	"web-gin-service/utils"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

// ======== 1. 定义前端传入的 JSON 请求体结构 ========

type RegisterReq struct {
	Username string `json:"username" binding:"required"`
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"required"` // hr 或 candidate
}

type LoginReq struct {
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"required"`
}

// 【新增】发布岗位的请求体
type PublishJobReq struct {
	Title        string `json:"title" binding:"required"`
	Description  string `json:"description" binding:"required"`
	Company      string `json:"company"`
	Salary       string `json:"salary"`
	Location     string `json:"location"`
	Requirements string `json:"requirements"`
}

type UpdateJobReq struct {
	Title        string `json:"title" binding:"required"`
	Description  string `json:"description" binding:"required"`
	Company      string `json:"company"`
	Salary       string `json:"salary"`
	Location     string `json:"location"`
	Requirements string `json:"requirements"`
}

type ApplyJobReq struct {
	Resume string `json:"resume" binding:"required"`
}
type ProcessAppReq struct {
	Status int32 `json:"status" binding:"required"` // 2=通过, 3=拒绝
}
type UpsertProfileReq struct {
	FullName   string `json:"full_name" binding:"required"`
	Phone      string `json:"phone" binding:"required"`
	Education  string `json:"education" binding:"required"`
	School     string `json:"school" binding:"required"`
	Experience string `json:"experience" binding:"required"`
	Skills     string `json:"skills" binding:"required"`
}
type AskAIReq struct {
	Query string `json:"query" binding:"required"`
}

// ======== 2. Main 函数与路由配置 ========

func main() {
	// 1. 初始化 gRPC 客户端连接
	conn, err := grpc.Dial("logic_grpc_service:9090", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("无法连接到 Logic 服务: %v", err)
	}
	defer conn.Close()

	grpcClient := pb.NewLogicServiceClient(conn)

	// 2. 初始化 Gin 引擎
	r := gin.Default()

	// 3. 注册公共路由组 (不需要 JWT 鉴权的接口)
	publicGroup := r.Group("/api/public")
	{
		publicGroup.POST("/register", func(c *gin.Context) {
			var req RegisterReq
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数缺失或格式错误", "error": err.Error()})
				return
			}

			grpcReq := &pb.RegisterRequest{
				Username: req.Username,
				Phone:    req.Phone,
				Password: req.Password,
				Role:     req.Role,
			}

			resp, err := grpcClient.Register(c.Request.Context(), grpcReq)
			if err != nil {
				st, ok := status.FromError(err)
				if ok {
					c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": st.Message()})
				} else {
					c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "内部服务错误"})
				}
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"code": 200,
				"msg":  "注册成功",
				"data": gin.H{"user_id": resp.UserId},
			})
		})

		publicGroup.POST("/login", func(c *gin.Context) {
			var req LoginReq
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数缺失或格式错误"})
				return
			}

			grpcReq := &pb.LoginRequest{
				Phone:    req.Phone,
				Password: req.Password,
				Role:     req.Role,
			}
			resp, err := grpcClient.Login(c.Request.Context(), grpcReq)
			if err != nil {
				st, ok := status.FromError(err)
				if ok {
					c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": st.Message()})
				} else {
					c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "内部服务错误"})
				}
				return
			}

			token, err := utils.GenerateToken(resp.UserId, resp.Role)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "令牌生成失败"})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"code": 200,
				"msg":  "登录成功",
				"data": gin.H{
					"token":    token,
					"user_id":  resp.UserId,
					"role":     resp.Role,
					"username": resp.Username,
				},
			})
		})
		// 【新增】公共岗位大厅接口 (所有人可看，分页查询，且只显示在招岗位)
		publicGroup.GET("/jobs", func(c *gin.Context) {
			// 从 URL 获取分页参数 (例如 /api/public/jobs?page=1&page_size=10)
			page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
			pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

			grpcReq := &pb.GetJobListRequest{
				Page:       int32(page),
				PageSize:   int32(pageSize),
				OnlyActive: true, // 核心：打开只看在招岗位的开关
			}

			resp, err := grpcClient.GetJobList(c.Request.Context(), grpcReq)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取岗位大厅数据失败"})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"code": 200,
				"msg":  "获取成功",
				"data": gin.H{
					"total": resp.Total,
					"list":  resp.Jobs,
				},
			})
		})
	}

	// 4. 注册需鉴权的受保护路由组 (HR 专用)
	hrGroup := r.Group("/api/hr")
	hrGroup.Use(middleware.JWTAuth("hr")) // 挂载保安中间件
	{
		// 测试接口
		hrGroup.GET("/ping", func(c *gin.Context) {
			userID := c.GetInt64("user_id")
			c.JSON(http.StatusOK, gin.H{
				"code": 200,
				"msg":  "欢迎进入 HR 专属工作台",
				"data": gin.H{"your_user_id": userID},
			})
		})

		// 【接口1：发布岗位】
		hrGroup.POST("/job", func(c *gin.Context) {
			var req PublishJobReq
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数缺失或格式错误"})
				return
			}

			hrID := c.GetInt64("user_id")

			grpcReq := &pb.PublishJobRequest{
				HrId:         hrID,
				Title:        req.Title,
				Description:  req.Description,
				Company:      req.Company,
				Requirements: req.Requirements,
				Salary:       req.Salary,
				Location:     req.Location,
			}

			resp, err := grpcClient.PublishJob(c.Request.Context(), grpcReq)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "发布岗位失败"})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"code": 200,
				"msg":  "岗位发布成功",
				"data": gin.H{
					"job_id": resp.JobId,
				},
			})
		}) // <--- POST 接口在这里干净利落地结束

		// 【接口2：获取岗位列表】 (把它挪到了外面)
		hrGroup.GET("/jobs", func(c *gin.Context) {
			page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
			pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "1000"))
			hrID := c.GetInt64("user_id")

			grpcReq := &pb.GetJobListRequest{
				HrId:     hrID,
				Page:     int32(page),
				PageSize: int32(pageSize),
			}
			resp, err := grpcClient.GetJobList(c.Request.Context(), grpcReq)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取列表失败"})
				return
			}

			// 手动构造 list，确保 status=0 不会被 omitempty 丢弃
			jobList := make([]map[string]interface{}, 0, len(resp.Jobs))
			for _, j := range resp.Jobs {
				jobList = append(jobList, map[string]interface{}{
					"id":           j.Id,
					"hr_id":        j.HrId,
					"title":        j.Title,
					"company":      j.Company,
					"description":  j.Description,
					"requirements": j.Requirements,
					"salary":       j.Salary,
					"location":     j.Location,
					"status":       j.Status,
					"created_at":   j.CreatedAt,
				})
			}

			c.JSON(http.StatusOK, gin.H{
				"code": 200,
				"msg":  "获取成功",
				"data": gin.H{
					"total": resp.Total,
					"list":  jobList,
				},
			})
		}) // <--- GET 接口结束
		// 【接口3：修改岗位】
		hrGroup.PUT("/job/:id", func(c *gin.Context) {
			// 从 URL 取出 job_id，例如 /job/1 里的 1
			jobID, err := strconv.ParseInt(c.Param("id"), 10, 64)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "无效的岗位 ID"})
				return
			}

			var req UpdateJobReq
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数缺失或格式错误"})
				return
			}

			hrID := c.GetInt64("user_id") // 获取当前登录人的 ID

			grpcReq := &pb.UpdateJobRequest{
				JobId:        jobID,
				HrId:         hrID,
				Title:        req.Title,
				Description:  req.Description,
				Company:      req.Company,
				Requirements: req.Requirements,
				Salary:       req.Salary,
				Location:     req.Location,
			}

			_, err = grpcClient.UpdateJob(c.Request.Context(), grpcReq)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
				return
			}

			c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "岗位修改成功"})
		})

		// 【接口4：下线岗位】
		hrGroup.DELETE("/job/:id", func(c *gin.Context) {
			jobID, err := strconv.ParseInt(c.Param("id"), 10, 64)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "无效的岗位 ID"})
				return
			}

			hrID := c.GetInt64("user_id") // 获取当前登录人的 ID

			grpcReq := &pb.OfflineJobRequest{
				JobId: jobID,
				HrId:  hrID,
			}

			_, err = grpcClient.OfflineJob(c.Request.Context(), grpcReq)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
				return
			}

			c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "岗位已下线"})
		})
		// 【接口5：查看收到的简历】
		hrGroup.GET("/applications", func(c *gin.Context) {
			hrID := c.GetInt64("user_id")

			jobIDStr := c.Query("job_id")
			var jobID int64
			if jobIDStr != "" {
				jobID, _ = strconv.ParseInt(jobIDStr, 10, 64)
			}
			page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
			pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

			grpcReq := &pb.GetApplicationListRequest{
				HrId:     hrID,
				JobId:    jobID,
				Page:     int32(page),
				PageSize: int32(pageSize),
			}

			resp, err := grpcClient.GetApplicationList(c.Request.Context(), grpcReq)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"code": 200, "msg": "获取成功",
				"data": gin.H{"total": resp.Total, "list": resp.List},
			})
		})

		// 【接口6：审批简历】
		hrGroup.PUT("/application/:id/status", func(c *gin.Context) {
			appID, err := strconv.ParseInt(c.Param("id"), 10, 64)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "无效的投递 ID"})
				return
			}

			var req ProcessAppReq
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数格式有误"})
				return
			}

			hrID := c.GetInt64("user_id")

			grpcReq := &pb.ProcessApplicationRequest{
				HrId:          hrID,
				ApplicationId: appID,
				Status:        req.Status,
			}

			_, err = grpcClient.ProcessApplication(c.Request.Context(), grpcReq)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
				return
			}

			c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "审批完成"})
		})
		// 【大作业核心接口：向 AI 助手提问】
		hrGroup.POST("/ai/chat", func(c *gin.Context) {
			var req AskAIReq
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "请输入问题内容"})
				return
			}

			hrID := c.GetInt64("user_id")

			grpcReq := &pb.AIChatRequest{
				HrId:  hrID,
				Query: req.Query,
			}

			resp, err := grpcClient.AskAIHelper(c.Request.Context(), grpcReq)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"code": 200,
				"msg":  "成功",
				"data": gin.H{
					"answer": resp.Answer,
				},
			})
		})

		// 【大作业核心接口：获取 AI 历史会话】
		hrGroup.GET("/ai/history", func(c *gin.Context) {
			hrID := c.GetInt64("user_id")

			grpcReq := &pb.GetChatHistoryRequest{
				HrId: hrID,
			}

			resp, err := grpcClient.GetAIChatHistory(c.Request.Context(), grpcReq)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"code": 200,
				"msg":  "成功",
				"data": gin.H{
					"list": resp.List,
				},
			})
		})
			// 【大作业接口：下载简历】
			hrGroup.GET("/resume/download", func(c *gin.Context) {
				fileKey := c.Query("file_key")
				if fileKey == "" {
					c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "请提供文件路径"})
					return
				}
				resp, err := grpcClient.GetResumeDownloadUrl(c.Request.Context(), &pb.GetResumeDownloadUrlRequest{
					HrId:    c.GetInt64("user_id"),
					FileKey: fileKey,
				})
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
					return
				}
				c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "成功", "data": gin.H{"download_url": resp.DownloadUrl}})
			})
	}
	// 5. 注册需鉴权的受保护路由组 (Candidate 专用)
	candidateGroup := r.Group("/api/candidate")
	candidateGroup.Use(middleware.JWTAuth("candidate")) // 严防死守：这里的角色要求变成了 candidate
	{
		// 【新增】投递简历接口
		candidateGroup.POST("/job/:id/apply", func(c *gin.Context) {
			// 获取 URL 上的岗位 ID
			jobID, err := strconv.ParseInt(c.Param("id"), 10, 64)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "无效的岗位 ID"})
				return
			}

			// 获取前端传来的简历内容
			var req ApplyJobReq
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "简历内容不能为空"})
				return
			}

			// 从 JWT 上下文中提取求职者 ID
			candidateID := c.GetInt64("user_id")

			// 发起 gRPC 调用
			grpcReq := &pb.ApplyJobRequest{
				JobId:       jobID,
				CandidateId: candidateID,
				Resume:      req.Resume,
			}

			resp, err := grpcClient.ApplyJob(c.Request.Context(), grpcReq)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"code": 200,
				"msg":  "投递成功",
				"data": gin.H{
					"application_id": resp.ApplicationId,
				},
			})
		})
		// 【大作业接口：完善或更新个人结构化档案】
		candidateGroup.POST("/profile", func(c *gin.Context) {
			var req UpsertProfileReq
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "资料各必填项不能为空"})
				return
			}

			candidateID := c.GetInt64("user_id") // 从 JWT 中获取

			grpcReq := &pb.UpsertCandidateProfileRequest{
				UserId:     candidateID,
				FullName:   req.FullName,
				Phone:      req.Phone,
				Education:  req.Education,
				School:     req.School,
				Experience: req.Experience,
				Skills:     req.Skills,
			}

			_, err := grpcClient.UpsertCandidateProfile(c.Request.Context(), grpcReq)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
				return
			}

			c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "个人档案同步更新成功"})
		})

			// 【大作业接口：查看自己的投递记录及状态】
			candidateGroup.GET("/applications", func(c *gin.Context) {
				candidateID := c.GetInt64("user_id")
				resp, err := grpcClient.GetMyApplications(c.Request.Context(), &pb.GetMyApplicationsRequest{CandidateId: candidateID})
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
					return
				}
				c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "获取成功", "data": gin.H{"list": resp.List}})
			})
		// 【大作业接口：查询个人结构化档案】
		candidateGroup.GET("/profile", func(c *gin.Context) {
			candidateID := c.GetInt64("user_id")

			resp, err := grpcClient.GetCandidateProfile(c.Request.Context(), &pb.GetCandidateProfileRequest{UserId: candidateID})
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"code": 200,
				"msg":  "获取成功",
				"data": resp,
			})
		})
		// 【大作业接口：获取简历云端直传签名】
		candidateGroup.GET("/resume/upload-url", func(c *gin.Context) {
			candidateID := c.GetInt64("user_id")
			fileExt := c.Query("ext") // 前端通过 ?ext=.pdf 告诉我们要传什么文件

			if fileExt == "" {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "必须提供文件后缀 ext 参数"})
				return
			}

			grpcReq := &pb.GetOSSUploadUrlRequest{
				UserId:  candidateID,
				FileExt: fileExt,
			}

			resp, err := grpcClient.GetOSSUploadUrl(c.Request.Context(), grpcReq)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"code": 200,
				"msg":  "凭证生成成功",
				"data": gin.H{
					"upload_url": resp.UploadUrl,
					"file_key":   resp.FileKey,
				},
			})
		})
			// 【大作业接口：简历解析 — 提取结构化字段】
			candidateGroup.POST("/resume/parse", func(c *gin.Context) {
				var req struct {
					FileContent string `json:"file_content" binding:"required"`
					FileName   string `json:"file_name" binding:"required"`
				}
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "请提供文件内容和文件名"})
					return
				}
				grpcReq := &pb.ParseResumeRequest{
					UserId:      c.GetInt64("user_id"),
					FileContent: req.FileContent,
					FileName:    req.FileName,
				}
				resp, err := grpcClient.ParseResume(c.Request.Context(), grpcReq)
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
					return
				}
				c.JSON(http.StatusOK, gin.H{
					"code": 200,
					"msg":  "解析成功",
					"data": resp,
				})
			})
	}

		// 通用鉴权路由（HR 和候选人皆可访问）
		authGroup := r.Group("/api/user")
		authGroup.Use(middleware.JWTAuth(""))
		{
			authGroup.DELETE("/account", func(c *gin.Context) {
				userID := c.GetInt64("user_id")
				_, err := grpcClient.DeleteAccount(c.Request.Context(), &pb.DeleteAccountRequest{UserId: userID})
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
					return
				}
				c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "账号已注销"})
			})
		}

				authGroup.PUT("/account", func(c *gin.Context) {
					userID := c.GetInt64("user_id")
					var req struct {
						Username    string `json:"username"`
						Phone       string `json:"phone"`
						Password    string `json:"password"`
						OldPassword string `json:"old_password"`
					}
					if err := c.ShouldBindJSON(&req); err != nil {
						c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数格式有误"})
						return
					}
					_, err := grpcClient.UpdateAccount(c.Request.Context(), &pb.UpdateAccountRequest{
						UserId:      userID,
						Username:    req.Username,
						Phone:       req.Phone,
						Password:    req.Password,
						OldPassword: req.OldPassword,
					})
					if err != nil {
						c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
						return
					}
					c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "账号信息已更新"})
				})

		// 候选人端：取消投递
		candidateGroup.DELETE("/application/:id", func(c *gin.Context) {
			appID, err := strconv.ParseInt(c.Param("id"), 10, 64)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "无效的投递 ID"})
				return
			}
			candidateID := c.GetInt64("user_id")
			_, err = grpcClient.CancelApplication(c.Request.Context(), &pb.CancelApplicationRequest{
				CandidateId:   candidateID,
				ApplicationId: appID,
			})
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": status.Convert(err).Message()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "投递已取消"})
		})
	// 6. 启动 Web 网关
	log.Println("Web Gin Gateway is running on port 8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("启动网关失败: %v", err)
	}
}
