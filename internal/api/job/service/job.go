package service

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/ljcnh/cronjob/internal/api/job/schema"
	"github.com/ljcnh/cronjob/internal/pkg/model"
	"github.com/ljcnh/cronjob/internal/pkg/repo"
	"github.com/ljcnh/cronjob/pkg/infra/db"
)

type JobService struct {
	jobRepo *repo.JobConfigRepo
}

func NewJobService() *JobService {
	return &JobService{
		jobRepo: repo.NewJobConfigRepo(db.GetClient()),
	}
}

// listJobs 获取任务列表
func (j *JobService) ListJobs(c *gin.Context, req *schema.ListJobsRequest) (*schema.ListJobsResponse, error) {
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
	opts = append(opts, j.jobRepo.WithPaginate(req.Page, req.PageSize))

	// 过滤条件
	if req.Category != "" {
		opts = append(opts, j.jobRepo.WithByKV("category", req.Category))
	}
	if req.TaskType != "" {
		opts = append(opts, j.jobRepo.WithByKV("task_type", req.TaskType))
	}
	if req.Enabled != nil {
		opts = append(opts, j.jobRepo.WithByKV("enabled", *req.Enabled))
	}
	if req.Keyword != "" {
		opts = append(opts, j.jobRepo.WithLikeKV("name", "%"+req.Keyword+"%"))
	}

	// 排序
	opts = append(opts, j.jobRepo.WithOrderBy("created_at desc"))

	// 查询任务列表
	jobs, err := j.jobRepo.List(c.Request.Context(), opts...)
	if err != nil {
		return nil, err
	}

	// 查询总数
	countOpts := []repo.DBOption{}
	if req.Category != "" {
		countOpts = append(countOpts, j.jobRepo.WithByKV("category", req.Category))
	}
	if req.TaskType != "" {
		countOpts = append(countOpts, j.jobRepo.WithByKV("task_type", req.TaskType))
	}
	if req.Enabled != nil {
		countOpts = append(countOpts, j.jobRepo.WithByKV("enabled", *req.Enabled))
	}
	if req.Keyword != "" {
		countOpts = append(countOpts, j.jobRepo.WithLikeKV("name", "%"+req.Keyword+"%"))
	}

	total, err := j.jobRepo.CountByTable(c.Request.Context(), model.TableNameJobConfig, countOpts...)
	if err != nil {
		return nil, err
	}

	// 转换为响应格式
	responses := make([]*schema.JobResponse, 0, len(jobs))
	for _, job := range jobs {
		responses = append(responses, j.convertJobToResponse(job))
	}

	return &schema.ListJobsResponse{
		Total: total,
		List:  responses,
	}, nil
}

// createJob 创建任务
func (j *JobService) CreateJob(c *gin.Context, req *schema.JobRequest) error {
	// 检查任务名称是否已存在
	count, err := j.jobRepo.CountByTable(c.Request.Context(), model.TableNameJobConfig, j.jobRepo.WithByKV("name", req.Name))
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("任务名称已存在")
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
	if err := j.jobRepo.Create(c.Request.Context(), job); err != nil {
		return err
	}
	return nil
}

// getJob 获取单个任务
func (j *JobService) GetJob(c *gin.Context, uuid string) (*model.JobConfig, error) {
	job, err := j.jobRepo.Get(c.Request.Context(), j.jobRepo.WithByUUID(uuid))
	if err != nil {
		return nil, fmt.Errorf("任务不存在")
	}
	return job, nil
}

// updateJob 更新任务
func (j *JobService) UpdateJob(c *gin.Context, uuid string, req *schema.JobRequest) error {
	// 查询现有任务
	job, err := j.jobRepo.Get(c.Request.Context(), j.jobRepo.WithByUUID(uuid))
	if err != nil {
		return fmt.Errorf("任务不存在")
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
	err = j.jobRepo.Update(c.Request.Context(), job)
	return err
}

// deleteJob 删除任务
func (j *JobService) DeleteJob(c *gin.Context, uuid string) error {
	// 查询任务是否存在
	job, err := j.jobRepo.Get(c.Request.Context(), j.jobRepo.WithByUUID(uuid))
	if err != nil {
		return fmt.Errorf("任务不存在")
	}

	// 删除任务
	if err := j.jobRepo.Delete(c.Request.Context(), job); err != nil {
		return err
	}
	return nil
}

func (j *JobService) convertJobToResponse(job *model.JobConfig) *schema.JobResponse {
	return &schema.JobResponse{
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
