package message

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// TaskMessage 任务消息结构体
type TaskMessage struct {
	// 基础信息
	TaskID   string          `json:"task_id"`   // 任务执行ID
	JobName  string          `json:"job_name"`  // 任务名称
	TaskType string          `json:"task_type"` // 任务类型：http, flow, worker, shell, sql
	Config   json.RawMessage `json:"config"`    // 任务配置参数，JSON格式

	// 执行参数
	Timeout    uint  `json:"timeout"`     // 超时时间(秒)
	MaxRetry   uint  `json:"max_retry"`   // 最大重试次数
	RetryCount uint  `json:"retry_count"` // 当前重试次数
	Priority   uint8 `json:"priority"`    // 任务优先级

	// 追踪和监控
	TraceID      string `json:"trace_id"`      // 链路追踪ID
	TriggerTime  int64  `json:"trigger_time"`  // 触发时间戳(毫秒)
	ScheduleTime int64  `json:"schedule_time"` // 预期执行时间戳(毫秒)

	// 扩展信息
	Tags  json.RawMessage `json:"tags,omitempty"`  // 任务标签
	Extra json.RawMessage `json:"extra,omitempty"` // 扩展信息
}

// NewTaskMessage 创建新的任务消息
func NewTaskMessage(jobName, taskType string, config json.RawMessage) *TaskMessage {
	now := time.Now().UnixMilli()
	return &TaskMessage{
		TaskID:       generateTaskID(),
		JobName:      jobName,
		TaskType:     taskType,
		Config:       config,
		TraceID:      generateTraceID(),
		TriggerTime:  now,
		ScheduleTime: now,
		RetryCount:   0,
	}
}

// ToJSON 将消息转换为JSON字节数组
func (tm *TaskMessage) ToJSON() ([]byte, error) {
	return json.Marshal(tm)
}

// FromJSON 从JSON字节数组解析消息
func (tm *TaskMessage) FromJSON(data []byte) error {
	return json.Unmarshal(data, tm)
}

// GetMessageKey 获取消息Key，用于分区和去重
func (tm *TaskMessage) GetMessageKey() string {
	return tm.JobName + "_" + tm.TaskID
}

// GetMessageTags 获取消息标签，用于过滤和路由
func (tm *TaskMessage) GetMessageTags() string {
	return tm.TaskType
}

// IsRetryExceeded 检查是否超过最大重试次数
func (tm *TaskMessage) IsRetryExceeded() bool {
	return tm.RetryCount >= tm.MaxRetry
}

// IncrementRetry 增加重试次数
func (tm *TaskMessage) IncrementRetry() {
	tm.RetryCount++
}

// IsExpired 检查任务是否已过期
func (tm *TaskMessage) IsExpired() bool {
	if tm.Timeout == 0 {
		return false
	}

	now := time.Now().UnixMilli()
	expireTime := tm.ScheduleTime + int64(tm.Timeout*1000)
	return now > expireTime
}

// Clone 克隆消息（用于重试）
func (tm *TaskMessage) Clone() *TaskMessage {
	clone := *tm
	// 为重试生成新的TaskID和TraceID
	clone.TaskID = generateTaskID()
	clone.TraceID = generateTraceID()
	clone.TriggerTime = time.Now().UnixMilli()
	return &clone
}

// generateTaskID 生成任务执行ID
func generateTaskID() string {
	return "task_" + uuid.New().String()[:8] + "_" + time.Now().Format("20060102150405")
}

// generateTraceID 生成链路追踪ID
func generateTraceID() string {
	return "trace_" + uuid.New().String()[:16]
}

// MessageAttributes 消息属性结构体
// 用于RocketMQ消息属性，便于监控和路由
type MessageAttributes struct {
	JobName     string `json:"job_name"`     // 任务名称
	TaskType    string `json:"task_type"`    // 任务类型
	TriggerTime string `json:"trigger_time"` // 触发时间
	Priority    string `json:"priority"`     // 优先级
	Retry       string `json:"retry"`        // 是否重试消息
}

// GetAttributes 获取消息属性
func (tm *TaskMessage) GetAttributes() MessageAttributes {
	retry := "false"
	if tm.RetryCount > 0 {
		retry = "true"
	}

	return MessageAttributes{
		JobName:     tm.JobName,
		TaskType:    tm.TaskType,
		TriggerTime: time.UnixMilli(tm.TriggerTime).Format(time.RFC3339),
		Priority:    string(rune(tm.Priority + '0')),
		Retry:       retry,
	}
}

// TaskResult 任务执行结果结构体
type TaskResult struct {
	TaskID    string          `json:"task_id"`          // 任务执行ID
	JobName   string          `json:"job_name"`         // 任务名称
	Status    string          `json:"status"`           // 执行状态：success, failed, timeout
	Message   string          `json:"message"`          // 执行消息
	StartTime int64           `json:"start_time"`       // 开始时间戳(毫秒)
	EndTime   int64           `json:"end_time"`         // 结束时间戳(毫秒)
	Duration  int64           `json:"duration"`         // 执行耗时(毫秒)
	Result    json.RawMessage `json:"result,omitempty"` // 执行结果
	Error     string          `json:"error,omitempty"`  // 错误信息
	TraceID   string          `json:"trace_id"`         // 链路追踪ID
}

// ResultStatus 执行结果状态
type ResultStatus string

const (
	StatusSuccess ResultStatus = "success" // 执行成功
	StatusFailed  ResultStatus = "failed"  // 执行失败
	StatusTimeout ResultStatus = "timeout" // 执行超时
	StatusRetry   ResultStatus = "retry"   // 需要重试
	StatusSkipped ResultStatus = "skipped" // 跳过执行
)

// NewTaskResult 创建任务执行结果
func NewTaskResult(taskID, jobName string) *TaskResult {
	now := time.Now().UnixMilli()
	return &TaskResult{
		TaskID:    taskID,
		JobName:   jobName,
		StartTime: now,
		EndTime:   now,
		Duration:  0,
	}
}

// SetSuccess 设置执行成功
func (tr *TaskResult) SetSuccess(message string, result json.RawMessage) {
	tr.Status = string(StatusSuccess)
	tr.Message = message
	tr.Result = result
	tr.EndTime = time.Now().UnixMilli()
	tr.Duration = tr.EndTime - tr.StartTime
}

// SetFailed 设置执行失败
func (tr *TaskResult) SetFailed(message, errorMsg string) {
	tr.Status = string(StatusFailed)
	tr.Message = message
	tr.Error = errorMsg
	tr.EndTime = time.Now().UnixMilli()
	tr.Duration = tr.EndTime - tr.StartTime
}

// SetTimeout 设置执行超时
func (tr *TaskResult) SetTimeout(message string) {
	tr.Status = string(StatusTimeout)
	tr.Message = message
	tr.EndTime = time.Now().UnixMilli()
	tr.Duration = tr.EndTime - tr.StartTime
}

// ToJSON 将结果转换为JSON字节数组
func (tr *TaskResult) ToJSON() ([]byte, error) {
	return json.Marshal(tr)
}
