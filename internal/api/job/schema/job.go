package schema

import "encoding/json"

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

type ListJobsResponse struct {
	Total int64          `json:"total"`
	List  []*JobResponse `json:"list"`
}
