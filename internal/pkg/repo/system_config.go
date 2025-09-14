package repo

import (
	"context"

	"github.com/ljcnh/cronjob/internal/pkg/model"

	"gorm.io/gorm"
)

type SystemConfigRepo struct {
	*BaseRepo
}

func NewSystemConfigRepo(db *gorm.DB) *SystemConfigRepo {
	return &SystemConfigRepo{
		BaseRepo: NewBaseRepo(db),
	}
}

func (r *SystemConfigRepo) Get(ctx context.Context, opts ...DBOption) (*model.SystemConfig, error) {
	var systemConfig model.SystemConfig
	err := r.First(ctx, &systemConfig, opts...)
	return &systemConfig, err
}

func (r *SystemConfigRepo) List(ctx context.Context, opts ...DBOption) ([]*model.SystemConfig, error) {
	var systemConfigs []*model.SystemConfig
	err := r.Find(ctx, &systemConfigs, opts...)
	return systemConfigs, err
}

func (r *SystemConfigRepo) GetMap(ctx context.Context, opts ...DBOption) (map[string]*model.SystemConfig, error) {
	list, err := r.List(ctx, opts...)
	if err != nil {
		return nil, err
	}
	result := make(map[string]*model.SystemConfig)
	for _, p := range list {
		result[p.UUID] = p
	}
	return result, nil
}

// GetByConfigKey 根据配置键获取系统配置
func (r *SystemConfigRepo) GetByConfigKey(ctx context.Context, configKey string, opts ...DBOption) (*model.SystemConfig, error) {
	opts = append(opts, r.WithByKV("config_key", configKey))
	return r.Get(ctx, opts...)
}

// GetMapByConfigKey 获取以配置键为key的映射
func (r *SystemConfigRepo) GetMapByConfigKey(ctx context.Context, opts ...DBOption) (map[string]*model.SystemConfig, error) {
	list, err := r.List(ctx, opts...)
	if err != nil {
		return nil, err
	}
	result := make(map[string]*model.SystemConfig)
	for _, p := range list {
		result[p.ConfigKey] = p
	}
	return result, nil
}

// GetByConfigType 根据配置类型获取系统配置列表
func (r *SystemConfigRepo) GetByConfigType(ctx context.Context, configType model.ConfigType, opts ...DBOption) ([]*model.SystemConfig, error) {
	opts = append(opts, r.WithByKV("config_type", string(configType)))
	return r.List(ctx, opts...)
}

// GetEditableConfigs 获取可编辑的配置列表
func (r *SystemConfigRepo) GetEditableConfigs(ctx context.Context, opts ...DBOption) ([]*model.SystemConfig, error) {
	opts = append(opts, r.WithByKV("editable", true))
	return r.List(ctx, opts...)
}

// UpdateConfigValue 更新配置值
func (r *SystemConfigRepo) UpdateConfigValue(ctx context.Context, configKey, configValue string, opts ...DBOption) error {
	updates := map[string]interface{}{
		"config_value": configValue,
	}
	opts = append(opts, r.WithByKV("config_key", configKey))
	return r.UpdateFields(ctx, updates, opts...)
}

// UpdateConfig 更新完整的配置信息
func (r *SystemConfigRepo) UpdateConfig(ctx context.Context, configKey string, configValue string, configType model.ConfigType, description string, opts ...DBOption) error {
	updates := map[string]interface{}{
		"config_value": configValue,
		"config_type":  string(configType),
		"description":  description,
	}
	opts = append(opts, r.WithByKV("config_key", configKey))
	return r.UpdateFields(ctx, updates, opts...)
}

// ExistsConfigKey 检查配置键是否存在
func (r *SystemConfigRepo) ExistsConfigKey(ctx context.Context, configKey string, opts ...DBOption) (bool, error) {
	opts = append(opts, r.WithByKV("config_key", configKey))
	return r.Exists(ctx, opts...)
}

// GetConfigValue 获取指定配置键的值
func (r *SystemConfigRepo) GetConfigValue(ctx context.Context, configKey string, opts ...DBOption) (string, error) {
	config, err := r.GetByConfigKey(ctx, configKey, opts...)
	if err != nil {
		return "", err
	}
	return config.ConfigValue, nil
}

// BatchGetConfigValues 批量获取配置值
func (r *SystemConfigRepo) BatchGetConfigValues(ctx context.Context, configKeys []string, opts ...DBOption) (map[string]string, error) {
	if len(configKeys) == 0 {
		return make(map[string]string), nil
	}

	opts = append(opts, func(db *gorm.DB) *gorm.DB {
		return db.Where("config_key IN ?", configKeys)
	})

	configs, err := r.List(ctx, opts...)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string)
	for _, config := range configs {
		result[config.ConfigKey] = config.ConfigValue
	}

	return result, nil
}
