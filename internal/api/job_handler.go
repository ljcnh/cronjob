package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"cronjob/internal/pkg/model"
	"cronjob/internal/pkg/repo"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// JobRequest 任务请求结构体
type JobRequest struct {
	Name          string          `json:"name" binding:"required"`
	Description   string          `json:"description"`
	CronExpr      string          `json:"cron_expr" binding:"required"`
	TaskType      string          `json:"task_type" binding:"required"`
	Category      string          `json:"category"`
	Enabled       *bool           `json:"enabled"`
	Config        json.RawMessage `json:"config" binding:"required"`
	Timeout       *uint           `json:"timeout"`
	MaxRetry      *uint           `json:"max_retry"`
	RetryInterval *uint           `json:"retry_interval"`
	Priority      *uint8          `json:"priority"`
	Tags          json.RawMessage `json:"tags"`
}

// JobResponse 任务响应结构体
type JobResponse struct {
	UUID          string          `json:"uuid"`
	Name          string          `json:"name"`
	Description   string          `json:"description"`
	CronExpr      string          `json:"cron_expr"`
	TaskType      string          `json:"task_type"`
	Category      string          `json:"category"`
	Enabled       bool            `json:"enabled"`
	Config        json.RawMessage `json:"config"`
	Timeout       uint            `json:"timeout"`
	MaxRetry      uint            `json:"max_retry"`
	RetryInterval uint            `json:"retry_interval"`
	Priority      uint8           `json:"priority"`
	Version       uint            `json:"version"`
	Tags          json.RawMessage `json:"tags"`
	CreatedAt     uint64          `json:"created_at"`
	UpdatedAt     uint64          `json:"updated_at"`
}

// ListJobsRequest 任务列表请求参数
type ListJobsRequest struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=20"`
	Category string `form:"category"`
	TaskType string `form:"task_type"`
	Enabled  *bool  `form:"enabled"`
	Keyword  string `form:"keyword"`
}

// listJobs 获取任务列表
func (m *Module) listJobs(c *gin.Context) {
	var req ListJobsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		m.logger.Error("绑定查询参数失败", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误",
			"error":   err.Error(),
		})
		return
	}

	// 设置默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 20
	}

	// 构建查询选项
	var opts []repo.DBOption

	// 分页
	opts = append(opts, m.jobRepo.WithPaginate(req.Page, req.PageSize))

	// 过滤条件
	if req.Category != "" {
		opts = append(opts, m.jobRepo.WithByKV("category", req.Category))
	}
	if req.TaskType != "" {
		opts = append(opts, m.jobRepo.WithByKV("task_type", req.TaskType))
	}
	if req.Enabled != nil {
		opts = append(opts, m.jobRepo.WithByKV("enabled", *req.Enabled))
	}
	if req.Keyword != "" {
		opts = append(opts, m.jobRepo.WithLikeKV("name", "%"+req.Keyword+"%"))
	}

	// 排序
	opts = append(opts, m.jobRepo.WithOrderBy("created_at desc"))

	// 查询任务列表
	jobs, err := m.jobRepo.List(c.Request.Context(), opts...)
	if err != nil {
		m.logger.Error("查询任务列表失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查询任务列表失败",
		})
		return
	}

	// 查询总数
	countOpts := []repo.DBOption{}
	if req.Category != "" {
		countOpts = append(countOpts, m.jobRepo.WithByKV("category", req.Category))
	}
	if req.TaskType != "" {
		countOpts = append(countOpts, m.jobRepo.WithByKV("task_type", req.TaskType))
	}
	if req.Enabled != nil {
		countOpts = append(countOpts, m.jobRepo.WithByKV("enabled", *req.Enabled))
	}
	if req.Keyword != "" {
		countOpts = append(countOpts, m.jobRepo.WithLikeKV("name", "%"+req.Keyword+"%"))
	}

	total, err := m.jobRepo.Count(c.Request.Context(), countOpts...)
	if err != nil {
		m.logger.Error("查询任务总数失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查询任务总数失败",
		})
		return
	}

	// 转换为响应格式
	responses := make([]*JobResponse, 0, len(jobs))
	for _, job := range jobs {
		responses = append(responses, m.convertJobToResponse(job))
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "查询成功",
		"data": gin.H{
			"list":     responses,
			"total":    total,
			"page":     req.Page,
			"pageSize": req.PageSize,
		},
	})
}

// createJob 创建任务
func (m *Module) createJob(c *gin.Context) {
	var req JobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		m.logger.Error("绑定JSON参数失败", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误",
			"error":   err.Error(),
		})
		return
	}

	// 检查任务名称是否已存在
	exists, err := m.jobRepo.Exists(c.Request.Context(), m.jobRepo.WithByKV("name", req.Name))
	if err != nil {
		m.logger.Error("检查任务名称失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "检查任务名称失败",
		})
		return
	}
	if exists {
		c.JSON(http.StatusConflict, gin.H{
			"code":    409,
			"message": "任务名称已存在",
		})
		return
	}

	// 创建任务对象
	job := &model.JobConfig{
		Name:        req.Name,
		Description: req.Description,
		CronExpr:    req.CronExpr,
		TaskType:    req.TaskType,
		Config:      req.Config,
	}

	// 设置可选字段的默认值
	if req.Category != "" {
		job.Category = req.Category
	} else {
		job.Category = "default"
	}

	if req.Enabled != nil {
		job.Enabled = *req.Enabled
	} else {
		job.Enabled = true
	}

	if req.Timeout != nil {
		job.Timeout = *req.Timeout
	} else {
		job.Timeout = 30
	}

	if req.MaxRetry != nil {
		job.MaxRetry = *req.MaxRetry
	} else {
		job.MaxRetry = 3
	}

	if req.RetryInterval != nil {
		job.RetryInterval = *req.RetryInterval
	} else {
		job.RetryInterval = 60
	}

	if req.Priority != nil {
		job.Priority = *req.Priority
	} else {
		job.Priority = 5
	}

	if req.Tags != nil {
		job.Tags = req.Tags
	}

	// 保存到数据库
	if err := m.jobRepo.Create(c.Request.Context(), job); err != nil {
		m.logger.Error("创建任务失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "创建任务失败",
		})
		return
	}

	m.logger.Info("任务创建成功", zap.String("name", job.Name), zap.String("uuid", job.UUID))

	c.JSON(http.StatusCreated, gin.H{
		"code":    201,
		"message": "创建成功",
		"data":    m.convertJobToResponse(job),
	})
}

// getJob 获取单个任务
func (m *Module) getJob(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "任务名称不能为空",
		})
		return
	}

	job, err := m.jobRepo.Get(c.Request.Context(), m.jobRepo.WithByKV("name", name))
	if err != nil {
		m.logger.Error("查询任务失败", zap.Error(err), zap.String("name", name))
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "任务不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "查询成功",
		"data":    m.convertJobToResponse(job),
	})
}

// updateJob 更新任务
func (m *Module) updateJob(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "任务名称不能为空",
		})
		return
	}

	var req JobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		m.logger.Error("绑定JSON参数失败", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误",
			"error":   err.Error(),
		})
		return
	}

	// 查询现有任务
	job, err := m.jobRepo.Get(c.Request.Context(), m.jobRepo.WithByKV("name", name))
	if err != nil {
		m.logger.Error("查询任务失败", zap.Error(err), zap.String("name", name))
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "任务不存在",
		})
		return
	}

	// 更新任务字段
	job.Description = req.Description
	job.CronExpr = req.CronExpr
	job.TaskType = req.TaskType
	job.Config = req.Config

	if req.Category != "" {
		job.Category = req.Category
	}
	if req.Enabled != nil {
		job.Enabled = *req.Enabled
	}
	if req.Timeout != nil {
		job.Timeout = *req.Timeout
	}
	if req.MaxRetry != nil {
		job.MaxRetry = *req.MaxRetry
	}
	if req.RetryInterval != nil {
		job.RetryInterval = *req.RetryInterval
	}
	if req.Priority != nil {
		job.Priority = *req.Priority
	}
	if req.Tags != nil {
		job.Tags = req.Tags
	}

	// 增加版本号
	job.Version++

	// 保存到数据库
	if err := m.jobRepo.Update(c.Request.Context(), job); err != nil {
		m.logger.Error("更新任务失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "更新任务失败",
		})
		return
	}

	m.logger.Info("任务更新成功", zap.String("name", job.Name), zap.Uint("version", job.Version))

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
		"data":    m.convertJobToResponse(job),
	})
}

// deleteJob 删除任务
func (m *Module) deleteJob(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "任务名称不能为空",
		})
		return
	}

	// 查询任务是否存在
	job, err := m.jobRepo.Get(c.Request.Context(), m.jobRepo.WithByKV("name", name))
	if err != nil {
		m.logger.Error("查询任务失败", zap.Error(err), zap.String("name", name))
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "任务不存在",
		})
		return
	}

	// 删除任务
	if err := m.jobRepo.Delete(c.Request.Context(), job); err != nil {
		m.logger.Error("删除任务失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "删除任务失败",
		})
		return
	}

	m.logger.Info("任务删除成功", zap.String("name", name))

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "删除成功",
	})
}

// triggerJob 手动触发任务
func (m *Module) triggerJob(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "任务名称不能为空",
		})
		return
	}

	// 查询任务是否存在
	_, err := m.jobRepo.Get(c.Request.Context(), m.jobRepo.WithByKV("name", name))
	if err != nil {
		m.logger.Error("查询任务失败", zap.Error(err), zap.String("name", name))
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "任务不存在",
		})
		return
	}

	// TODO: 这里需要调用调度器的手动触发接口
	// 目前只是记录日志和返回成功响应
	m.logger.Info("手动触发任务", zap.String("name", name))

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "触发成功",
		"data": gin.H{
			"job_name":     name,
			"trigger_time": strconv.FormatInt(model.Now(), 10),
		},
	})
}

// enableJob 启用任务
func (m *Module) enableJob(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "任务名称不能为空",
		})
		return
	}

	// 更新任务状态
	err := m.jobRepo.UpdateFields(c.Request.Context(),
		map[string]interface{}{"enabled": true, "version": gorm.Expr("version + 1")},
		m.jobRepo.WithByKV("name", name))
	if err != nil {
		m.logger.Error("启用任务失败", zap.Error(err), zap.String("name", name))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "启用任务失败",
		})
		return
	}

	m.logger.Info("任务已启用", zap.String("name", name))

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "启用成功",
	})
}

// disableJob 禁用任务
func (m *Module) disableJob(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "任务名称不能为空",
		})
		return
	}

	// 更新任务状态
	err := m.jobRepo.UpdateFields(c.Request.Context(),
		map[string]interface{}{"enabled": false, "version": gorm.Expr("version + 1")},
		m.jobRepo.WithByKV("name", name))
	if err != nil {
		m.logger.Error("禁用任务失败", zap.Error(err), zap.String("name", name))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "禁用任务失败",
		})
		return
	}

	m.logger.Info("任务已禁用", zap.String("name", name))

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "禁用成功",
	})
}

// convertJobToResponse 将Job模型转换为响应格式
func (m *Module) convertJobToResponse(job *model.JobConfig) *JobResponse {
	return &JobResponse{
		UUID:          job.UUID,
		Name:          job.Name,
		Description:   job.Description,
		CronExpr:      job.CronExpr,
		TaskType:      job.TaskType,
		Category:      job.Category,
		Enabled:       job.Enabled,
		Config:        job.Config,
		Timeout:       job.Timeout,
		MaxRetry:      job.MaxRetry,
		RetryInterval: job.RetryInterval,
		Priority:      job.Priority,
		Version:       job.Version,
		Tags:          job.Tags,
		CreatedAt:     job.CreatedAt,
		UpdatedAt:     job.UpdatedAt,
	}
}
