package repo

import (
	"context"

	"github.com/ljcnh/cronjob/internal/pkg/model"

	"gorm.io/gorm"
)

type SchedulerLogRepo struct {
	*BaseRepo
}

func NewSchedulerLogRepo(db *gorm.DB) *SchedulerLogRepo {
	return &SchedulerLogRepo{
		BaseRepo: NewBaseRepo(db),
	}
}

func (r *SchedulerLogRepo) Get(ctx context.Context, opts ...DBOption) (*model.SchedulerLog, error) {
	var schedulerLog model.SchedulerLog
	err := r.First(ctx, &schedulerLog, opts...)
	return &schedulerLog, err
}

func (r *SchedulerLogRepo) List(ctx context.Context, opts ...DBOption) ([]*model.SchedulerLog, error) {
	var schedulerLogs []*model.SchedulerLog
	err := r.Find(ctx, &schedulerLogs, opts...)
	return schedulerLogs, err
}

func (r *SchedulerLogRepo) GetMap(ctx context.Context, opts ...DBOption) (map[string]*model.SchedulerLog, error) {
	list, err := r.List(ctx, opts...)
	if err != nil {
		return nil, err
	}
	result := make(map[string]*model.SchedulerLog)
	for _, p := range list {
		result[p.UUID] = p
	}
	return result, nil
}

// GetByJobName 根据任务名称获取调度日志
func (r *SchedulerLogRepo) GetByJobName(ctx context.Context, jobName string, opts ...DBOption) ([]*model.SchedulerLog, error) {
	opts = append(opts, r.WithByKV("job_name", jobName))
	return r.List(ctx, opts...)
}

// GetByOperation 根据操作类型获取调度日志
func (r *SchedulerLogRepo) GetByOperation(ctx context.Context, operation string, opts ...DBOption) ([]*model.SchedulerLog, error) {
	opts = append(opts, r.WithByKV("operation", operation))
	return r.List(ctx, opts...)
}

// GetByTaskID 根据任务执行ID获取调度日志
func (r *SchedulerLogRepo) GetByTaskID(ctx context.Context, taskID string, opts ...DBOption) (*model.SchedulerLog, error) {
	opts = append(opts, r.WithByKV("task_id", taskID))
	return r.Get(ctx, opts...)
}

// GetByTraceID 根据链路追踪ID获取调度日志
func (r *SchedulerLogRepo) GetByTraceID(ctx context.Context, traceID string, opts ...DBOption) ([]*model.SchedulerLog, error) {
	opts = append(opts, r.WithByKV("trace_id", traceID))
	return r.List(ctx, opts...)
}

// GetByNodeID 根据调度器节点ID获取调度日志
func (r *SchedulerLogRepo) GetByNodeID(ctx context.Context, nodeID string, opts ...DBOption) ([]*model.SchedulerLog, error) {
	opts = append(opts, r.WithByKV("node_id", nodeID))
	return r.List(ctx, opts...)
}

// GetByStatus 根据状态获取调度日志
func (r *SchedulerLogRepo) GetByStatus(ctx context.Context, status model.LogStatus, opts ...DBOption) ([]*model.SchedulerLog, error) {
	opts = append(opts, r.WithByKV("status", string(status)))
	return r.List(ctx, opts...)
}

// GetJobTriggerLogs 获取指定任务的触发日志
func (r *SchedulerLogRepo) GetJobTriggerLogs(ctx context.Context, jobName string, opts ...DBOption) ([]*model.SchedulerLog, error) {
	opts = append(opts,
		r.WithByKV("job_name", jobName),
		r.WithByKV("operation", "trigger_job"),
	)
	return r.List(ctx, opts...)
}

// CountByJobAndStatus 统计指定任务和状态的日志数量
func (r *SchedulerLogRepo) CountByJobAndStatus(ctx context.Context, jobName string, status model.LogStatus, opts ...DBOption) (int64, error) {
	opts = append(opts,
		r.WithByKV("job_name", jobName),
		r.WithByKV("status", string(status)),
	)
	return r.Count(ctx, opts...)
}

// CleanupExpiredLogs 清理过期日志
func (r *SchedulerLogRepo) CleanupExpiredLogs(ctx context.Context, beforeTimestamp int64, opts ...DBOption) error {
	opts = append(opts, func(db *gorm.DB) *gorm.DB {
		return db.Where("created_at < ?", beforeTimestamp)
	})
	return r.WithOptions(ctx, opts...).Delete(&model.SchedulerLog{}).Error
}
