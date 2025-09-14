package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ljcnh/cronjob/internal/api/job/schema"
	"github.com/ljcnh/cronjob/internal/api/job/service"
	"github.com/ljcnh/cronjob/pkg/utils/response"
)

type JobHandle struct {
}

func NewJobRouter() *JobHandle {
	return &JobHandle{}
}

func (j *JobHandle) RegisterJobRoutes(r *gin.RouterGroup) {
	job := r.Group("/job")
	{
		job.GET("/", j.ListJob)
		job.POST("/", j.CreateJob)
		job.DELETE("/:uuid", j.DeleteJob)
		job.PUT("/:uuid", j.UpdateJob)
		job.GET("/:uuid", j.GetJob)
		// job.POST("/:name/run", j.RunJob)
	}
}

// ListJob 获取任务列表
func (j *JobHandle) ListJob(c *gin.Context) {
	req := &schema.ListJobsRequest{}
	if err := c.ShouldBindQuery(req); err != nil {
		response.JSONWithFailed(c, http.StatusBadRequest, "参数错误", err)
		return
	}
	jobList, err := service.NewJobService().ListJobs(c, req)
	if err != nil {
		response.JSONWithFailed(c, http.StatusBadRequest, "参数错误", err)
		return
	}
	response.JSONWithOK(c, jobList, err)
}

// CreateJob 创建任务
func (j *JobHandle) CreateJob(c *gin.Context) {
	req := &schema.JobRequest{}
	if err := c.ShouldBindBodyWithJSON(req); err != nil {
		response.JSONWithFailed(c, http.StatusBadRequest, "参数错误", err)
		return
	}
	err := service.NewJobService().CreateJob(c, req)
	response.JSONWithOK(c, nil, err)
}

// GetJob 获取单个任务
func (j *JobHandle) GetJob(c *gin.Context) {
	uuid := c.Param("uuid")
	job, err := service.NewJobService().GetJob(c, uuid)
	response.JSONWithOK(c, job, err)
}

// UpdateJob 更新任务
func (j *JobHandle) UpdateJob(c *gin.Context) {
	uuid := c.Param("uuid")
	req := &schema.JobRequest{}
	if err := c.ShouldBindBodyWithJSON(req); err != nil {
		response.JSONWithFailed(c, http.StatusBadRequest, "参数错误", err)
		return
	}
	err := service.NewJobService().UpdateJob(c, uuid, req)
	response.JSONWithOK(c, nil, err)
}

// DeleteJob 删除任务
func (j *JobHandle) DeleteJob(c *gin.Context) {
	uuid := c.Param("uuid")
	err := service.NewJobService().DeleteJob(c, uuid)
	response.JSONWithOK(c, nil, err)
}

// RunJob 手动触发任务
// func (j *JobHandle) RunJob(c *gin.Context) {
// j.jobService.TriggerJob(c)
// }
