package model

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const TableNameSchedulerLog = "scheduler_log"

type SchedulerLog struct {
	BaseModel
	Operation string          `gorm:"column:operation;type:varchar(50);not null;index:idx_operation;comment:操作类型: trigger_job, add_job, remove_job, config_change, system_start, system_stop" json:"operation"`
	JobName   string          `gorm:"column:job_name;type:varchar(100);index:idx_job_name;comment:相关任务名称" json:"job_name"`
	TaskID    string          `gorm:"column:task_id;type:varchar(64);index:idx_task_id;comment:任务执行ID（仅trigger_job类型）" json:"task_id"`
	Status    string          `gorm:"column:status;type:enum('success','failed','pending');not null;default:'success';index:idx_status;comment:操作状态" json:"status"`
	Message   string          `gorm:"column:message;type:text;not null;comment:操作描述信息" json:"message"`
	Details   json.RawMessage `gorm:"column:details;type:json;comment:详细信息" json:"details"`
	TraceID   string          `gorm:"column:trace_id;type:varchar(64);index:idx_trace_id;comment:链路追踪ID（仅trigger_job类型）" json:"trace_id"`
	MQMsgID   string          `gorm:"column:mq_msg_id;type:varchar(100);comment:RocketMQ消息ID（仅trigger_job类型）" json:"mq_msg_id"`
	NodeID    string          `gorm:"column:node_id;type:varchar(100);comment:调度器节点ID" json:"node_id"`
}

func (*SchedulerLog) TableName() string {
	return TableNameSchedulerLog
}

func (s *SchedulerLog) UUIDPrefix() string {
	return "sche_log"
}

func (s *SchedulerLog) BeforeCreate(tx *gorm.DB) (err error) {
	if s.UUID == "" {
		s.UUID = fmt.Sprintf("%s_%s", s.UUIDPrefix(), strings.ReplaceAll(uuid.NewString(), "-", ""))
	}
	return
}

type LogStatus string

const (
	LogStatusSuccess LogStatus = "success"
	LogStatusFailed  LogStatus = "failed"
	LogStatusPending LogStatus = "pending"
)

var SchedulerLogColumns = struct {
	UUID      string
	CreatedAt string
	UpdatedAt string
	CreatedBy string
	UpdatedBy string
	Operation string
	JobName   string
	TaskID    string
	Status    string
	Message   string
	Details   string
	TraceID   string
	MQMsgID   string
	NodeID    string
}{
	UUID:      "uuid",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	CreatedBy: "created_by",
	UpdatedBy: "updated_by",
	Operation: "operation",
	JobName:   "job_name",
	TaskID:    "task_id",
	Status:    "status",
	Message:   "message",
	Details:   "details",
	TraceID:   "trace_id",
	MQMsgID:   "mq_msg_id",
	NodeID:    "node_id",
}
