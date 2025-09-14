package model

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const TableNameJobConfig = "job_config"

type JobConfig struct {
	BaseModel
	Name        string          `gorm:"column:name;type:varchar(100);not null;uniqueIndex:uk_name;comment:任务名称，唯一标识" json:"name"`
	Description string          `gorm:"column:description;type:text;comment:任务描述" json:"description"`
	CronExpr    string          `gorm:"column:cron_expr;type:varchar(100);not null;comment:Cron表达式" json:"cron_expr"`
	TaskType    string          `gorm:"column:task_type;type:varchar(50);not null;comment:任务类型: http, flow, worker, shell, sql" json:"task_type"`
	Category    string          `gorm:"column:category;type:varchar(50);default:'default';index:idx_category;comment:任务分类" json:"category"`
	Enabled     bool            `gorm:"column:enabled;type:tinyint(1);not null;default:1;index:idx_enabled;comment:是否启用: 0-禁用, 1-启用" json:"enabled"`
	Config      json.RawMessage `gorm:"column:config;type:json;not null;comment:任务配置参数，JSON格式" json:"config"`

	// 任务基本配置：超时时间、重试次数、重试间隔、优先级
	Timeout       uint  `gorm:"column:timeout;type:int unsigned;not null;default:30;comment:超时时间(秒)" json:"timeout"`
	MaxRetry      uint  `gorm:"column:max_retry;type:int unsigned;not null;default:3;comment:最大重试次数" json:"max_retry"`
	RetryInterval uint  `gorm:"column:retry_interval;type:int unsigned;not null;default:60;comment:重试间隔(秒)" json:"retry_interval"`
	Priority      uint8 `gorm:"column:priority;type:tinyint unsigned;not null;default:5;index:idx_priority;comment:任务优先级: 1-最高, 5-普通, 10-最低" json:"priority"`

	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index:idx_deleted_at;comment:删除时间" json:"deleted_at"`

	Version uint            `gorm:"column:version;type:int unsigned;not null;default:1;comment:配置版本号，用于热更新" json:"version"`
	Tags    json.RawMessage `gorm:"column:tags;type:json;comment:任务标签，用于分组和筛选" json:"tags"`
}

func (j *JobConfig) TableName() string {
	return TableNameJobConfig
}

func (j *JobConfig) UUIDPrefix() string {
	return "job_conf"
}

func (j *JobConfig) BeforeCreate(tx *gorm.DB) (err error) {
	if j.UUID == "" {
		j.UUID = fmt.Sprintf("%s_%s", j.UUIDPrefix(), strings.ReplaceAll(uuid.NewString(), "-", ""))
	}
	return nil
}

var JobConfigColumns = struct {
	UUID          string
	CreatedAt     string
	UpdatedAt     string
	CreatedBy     string
	UpdatedBy     string
	Name          string
	Description   string
	CronExpr      string
	TaskType      string
	Category      string
	Enabled       string
	Config        string
	Timeout       string
	MaxRetry      string
	RetryInterval string
	Priority      string
	Version       string
	Tags          string
}{
	UUID:          "uuid",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	CreatedBy:     "created_by",
	UpdatedBy:     "updated_by",
	Name:          "name",
	Description:   "description",
	CronExpr:      "cron_expr",
	TaskType:      "task_type",
	Category:      "category",
	Enabled:       "enabled",
	Config:        "config",
	Timeout:       "timeout",
	MaxRetry:      "max_retry",
	RetryInterval: "retry_interval",
	Priority:      "priority",
	Version:       "version",
	Tags:          "tags",
}
