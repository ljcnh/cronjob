package repo

import (
	"context"

	"github.com/ljcnh/cronjob/internal/pkg/model"

	"gorm.io/gorm"
)

type JobConfigRepo struct {
	*BaseRepo
}

func NewJobConfigRepo(db *gorm.DB) *JobConfigRepo {
	return &JobConfigRepo{
		BaseRepo: NewBaseRepo(db),
	}
}

func (r *JobConfigRepo) Get(ctx context.Context, opts ...DBOption) (*model.JobConfig, error) {
	var jobConfig model.JobConfig
	err := r.First(ctx, &jobConfig, opts...)
	return &jobConfig, err
}

func (r *JobConfigRepo) List(ctx context.Context, opts ...DBOption) ([]*model.JobConfig, error) {
	var jobConfigs []*model.JobConfig
	err := r.Find(ctx, &jobConfigs, opts...)
	return jobConfigs, err
}

func (r *JobConfigRepo) GetMap(ctx context.Context, opts ...DBOption) (map[string]*model.JobConfig, error) {
	list, err := r.List(ctx, opts...)
	if err != nil {
		return nil, err
	}
	result := make(map[string]*model.JobConfig)
	for _, p := range list {
		result[p.UUID] = p
	}
	return result, nil
}

// GetByName 根据任务名称获取任务配置
func (r *JobConfigRepo) GetByName(ctx context.Context, name string, opts ...DBOption) (*model.JobConfig, error) {
	opts = append(opts, r.WithByKV("name", name))
	return r.Get(ctx, opts...)
}

// GetMapByName 获取以任务名称为key的映射
func (r *JobConfigRepo) GetMapByName(ctx context.Context, opts ...DBOption) (map[string]*model.JobConfig, error) {
	list, err := r.List(ctx, opts...)
	if err != nil {
		return nil, err
	}
	result := make(map[string]*model.JobConfig)
	for _, p := range list {
		result[p.Name] = p
	}
	return result, nil
}

// GetEnabledJobs 获取启用的任务配置列表
func (r *JobConfigRepo) GetEnabledJobs(ctx context.Context, opts ...DBOption) ([]*model.JobConfig, error) {
	opts = append(opts, r.WithByKV("enabled", true))
	return r.List(ctx, opts...)
}

// GetByCategory 根据分类获取任务配置列表
func (r *JobConfigRepo) GetByCategory(ctx context.Context, category string, opts ...DBOption) ([]*model.JobConfig, error) {
	opts = append(opts, r.WithByKV("category", category))
	return r.List(ctx, opts...)
}

// GetByTaskType 根据任务类型获取任务配置列表
func (r *JobConfigRepo) GetByTaskType(ctx context.Context, taskType string, opts ...DBOption) ([]*model.JobConfig, error) {
	opts = append(opts, r.WithByKV("task_type", taskType))
	return r.List(ctx, opts...)
}

// GetByPriority 根据优先级获取任务配置列表
func (r *JobConfigRepo) GetByPriority(ctx context.Context, priority uint8, opts ...DBOption) ([]*model.JobConfig, error) {
	opts = append(opts, r.WithByKV("priority", priority))
	return r.List(ctx, opts...)
}

// ExistsName 检查任务名称是否存在
func (r *JobConfigRepo) ExistsName(ctx context.Context, name string, opts ...DBOption) (bool, error) {
	opts = append(opts, r.WithByKV("name", name))
	return r.Exists(ctx, opts...)
}

// UpdateJobStatus 更新任务启用状态
func (r *JobConfigRepo) UpdateJobStatus(ctx context.Context, name string, enabled bool, opts ...DBOption) error {
	updates := map[string]interface{}{
		"enabled": enabled,
	}
	opts = append(opts, r.WithByKV("name", name))
	return r.UpdateFields(ctx, updates, opts...)
}

// UpdateJobVersion 更新任务版本号
func (r *JobConfigRepo) UpdateJobVersion(ctx context.Context, name string, version uint, opts ...DBOption) error {
	updates := map[string]interface{}{
		"version": version,
	}
	opts = append(opts, r.WithByKV("name", name))
	return r.UpdateFields(ctx, updates, opts...)
}

// GetJobsWithHighPriority 获取高优先级任务（优先级小于等于指定值）
func (r *JobConfigRepo) GetJobsWithHighPriority(ctx context.Context, maxPriority uint8, opts ...DBOption) ([]*model.JobConfig, error) {
	opts = append(opts, func(db *gorm.DB) *gorm.DB {
		return db.Where("priority <= ? AND enabled = ?", maxPriority, true)
	})
	return r.List(ctx, opts...)
}

// GetJobsByCategories 根据多个分类获取任务配置列表
func (r *JobConfigRepo) GetJobsByCategories(ctx context.Context, categories []string, opts ...DBOption) ([]*model.JobConfig, error) {
	if len(categories) == 0 {
		return []*model.JobConfig{}, nil
	}
	opts = append(opts, r.WithInKV("category", categories))
	return r.List(ctx, opts...)
}

// GetJobsByTaskTypes 根据多个任务类型获取任务配置列表
func (r *JobConfigRepo) GetJobsByTaskTypes(ctx context.Context, taskTypes []string, opts ...DBOption) ([]*model.JobConfig, error) {
	if len(taskTypes) == 0 {
		return []*model.JobConfig{}, nil
	}
	opts = append(opts, r.WithInKV("task_type", taskTypes))
	return r.List(ctx, opts...)
}

// CountByCategory 统计指定分类的任务数量
func (r *JobConfigRepo) CountByCategory(ctx context.Context, category string, opts ...DBOption) (int64, error) {
	opts = append(opts, r.WithByKV("category", category))
	return r.Count(ctx, opts...)
}

// CountByTaskType 统计指定任务类型的数量
func (r *JobConfigRepo) CountByTaskType(ctx context.Context, taskType string, opts ...DBOption) (int64, error) {
	opts = append(opts, r.WithByKV("task_type", taskType))
	return r.Count(ctx, opts...)
}

// CountEnabledJobs 统计启用的任务数量
func (r *JobConfigRepo) CountEnabledJobs(ctx context.Context, opts ...DBOption) (int64, error) {
	opts = append(opts, r.WithByKV("enabled", true))
	return r.Count(ctx, opts...)
}
