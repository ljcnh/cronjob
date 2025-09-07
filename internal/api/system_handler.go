package api

import (
	"net/http"
	"strconv"

	"cronjob/internal/pkg/model"
	"cronjob/internal/pkg/repo"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// LogResponse 日志响应结构体
type LogResponse struct {
	UUID      string `json:"uuid"`
	Operation string `json:"operation"`
	JobName   string `json:"job_name"`
	TaskID    string `json:"task_id"`
	Status    string `json:"status"`
	Message   string `json:"message"`
	Details   string `json:"details"`
	TraceID   string `json:"trace_id"`
	MQMsgID   string `json:"mq_msg_id"`
	NodeID    string `json:"node_id"`
	CreatedAt uint64 `json:"created_at"`
}

// ListLogsRequest 日志列表请求参数
type ListLogsRequest struct {
	Page      int    `form:"page,default=1"`
	PageSize  int    `form:"page_size,default=20"`
	Operation string `form:"operation"`
	JobName   string `form:"job_name"`
	Status    string `form:"status"`
	StartTime uint64 `form:"start_time"`
	EndTime   uint64 `form:"end_time"`
}

// ConfigResponse 配置响应结构体
type ConfigResponse struct {
	UUID         string `json:"uuid"`
	ConfigKey    string `json:"config_key"`
	ConfigValue  string `json:"config_value"`
	ConfigType   string `json:"config_type"`
	Description  string `json:"description"`
	DefaultValue string `json:"default_value"`
	Version      uint   `json:"version"`
	CreatedAt    uint64 `json:"created_at"`
	UpdatedAt    uint64 `json:"updated_at"`
}

// UpdateConfigRequest 更新配置请求
type UpdateConfigRequest struct {
	ConfigValue string `json:"config_value" binding:"required"`
}

// listLogs 获取日志列表
func (m *Module) listLogs(c *gin.Context) {
	var req ListLogsRequest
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
	opts = append(opts, m.logRepo.WithPaginate(req.Page, req.PageSize))

	// 过滤条件
	if req.Operation != "" {
		opts = append(opts, m.logRepo.WithByKV("operation", req.Operation))
	}
	if req.JobName != "" {
		opts = append(opts, m.logRepo.WithByKV("job_name", req.JobName))
	}
	if req.Status != "" {
		opts = append(opts, m.logRepo.WithByKV("status", req.Status))
	}
	if req.StartTime > 0 && req.EndTime > 0 {
		opts = append(opts, m.logRepo.WithDateRange("created_at", req.StartTime, req.EndTime))
	}

	// 排序
	opts = append(opts, m.logRepo.WithOrderBy("created_at desc"))

	// 查询日志列表
	logs, err := m.logRepo.List(c.Request.Context(), opts...)
	if err != nil {
		m.logger.Error("查询日志列表失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查询日志列表失败",
		})
		return
	}

	// 查询总数
	countOpts := []repo.DBOption{}
	if req.Operation != "" {
		countOpts = append(countOpts, m.logRepo.WithByKV("operation", req.Operation))
	}
	if req.JobName != "" {
		countOpts = append(countOpts, m.logRepo.WithByKV("job_name", req.JobName))
	}
	if req.Status != "" {
		countOpts = append(countOpts, m.logRepo.WithByKV("status", req.Status))
	}
	if req.StartTime > 0 && req.EndTime > 0 {
		countOpts = append(countOpts, m.logRepo.WithDateRange("created_at", req.StartTime, req.EndTime))
	}

	total, err := m.logRepo.Count(c.Request.Context(), countOpts...)
	if err != nil {
		m.logger.Error("查询日志总数失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查询日志总数失败",
		})
		return
	}

	// 转换为响应格式
	responses := make([]*LogResponse, 0, len(logs))
	for _, log := range logs {
		responses = append(responses, m.convertLogToResponse(log))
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

// getLog 获取单个日志
func (m *Module) getLog(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "日志UUID不能为空",
		})
		return
	}

	log, err := m.logRepo.Get(c.Request.Context(), m.logRepo.WithByUUID(uuid))
	if err != nil {
		m.logger.Error("查询日志失败", zap.Error(err), zap.String("uuid", uuid))
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "日志不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "查询成功",
		"data":    m.convertLogToResponse(log),
	})
}

// cleanLogs 清理日志
func (m *Module) cleanLogs(c *gin.Context) {
	// 获取清理参数
	beforeStr := c.Query("before")
	if beforeStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请指定清理时间点",
		})
		return
	}

	before, err := strconv.ParseUint(beforeStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "时间格式错误",
		})
		return
	}

	// TODO: 实现日志清理逻辑
	// 这里需要调用日志仓库的清理方法
	m.logger.Info("清理日志", zap.Uint64("before", before))

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "清理成功",
	})
}

// listConfigs 获取配置列表
func (m *Module) listConfigs(c *gin.Context) {
	configs, err := m.configRepo.List(c.Request.Context(), m.configRepo.WithOrderBy("config_key"))
	if err != nil {
		m.logger.Error("查询配置列表失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查询配置列表失败",
		})
		return
	}

	// 转换为响应格式
	responses := make([]*ConfigResponse, 0, len(configs))
	for _, config := range configs {
		responses = append(responses, m.convertConfigToResponse(config))
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "查询成功",
		"data":    responses,
	})
}

// updateConfig 更新配置
func (m *Module) updateConfig(c *gin.Context) {
	key := c.Param("key")
	if key == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "配置键不能为空",
		})
		return
	}

	var req UpdateConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		m.logger.Error("绑定JSON参数失败", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误",
			"error":   err.Error(),
		})
		return
	}

	// 查询现有配置
	config, err := m.configRepo.Get(c.Request.Context(), m.configRepo.WithByKV("config_key", key))
	if err != nil {
		m.logger.Error("查询配置失败", zap.Error(err), zap.String("key", key))
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "配置不存在",
		})
		return
	}

	// 更新配置值
	config.ConfigValue = req.ConfigValue
	config.Version++

	// 保存到数据库
	if err := m.configRepo.Update(c.Request.Context(), config); err != nil {
		m.logger.Error("更新配置失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "更新配置失败",
		})
		return
	}

	m.logger.Info("配置更新成功", zap.String("key", key), zap.String("value", req.ConfigValue))

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
		"data":    m.convertConfigToResponse(config),
	})
}

// reloadConfig 重新加载配置
func (m *Module) reloadConfig(c *gin.Context) {
	// TODO: 这里需要触发系统的配置重新加载
	// 通常是通过事件或者直接调用配置管理器的重新加载方法
	m.logger.Info("配置重新加载")

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "重新加载成功",
	})
}

// getSystemStatus 获取系统状态
func (m *Module) getSystemStatus(c *gin.Context) {
	// TODO: 这里应该获取真实的系统状态信息
	// 包括各个模块的运行状态、连接状态等

	status := gin.H{
		"status": "running",
		"uptime": "unknown",
		"modules": gin.H{
			"api":       gin.H{"status": "running"},
			"scheduler": gin.H{"status": "unknown"},
			"executor":  gin.H{"status": "unknown"},
			"config":    gin.H{"status": "unknown"},
		},
		"database": gin.H{
			"status": "connected",
		},
		"timestamp": model.Now(),
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "查询成功",
		"data":    status,
	})
}

// getMetrics 获取系统指标
func (m *Module) getMetrics(c *gin.Context) {
	// TODO: 这里应该获取真实的系统指标
	// 包括任务执行数量、成功率、性能指标等

	metrics := gin.H{
		"jobs": gin.H{
			"total":   "unknown",
			"enabled": "unknown",
			"running": "unknown",
		},
		"executions": gin.H{
			"total_today":   "unknown",
			"success_today": "unknown",
			"failed_today":  "unknown",
			"success_rate":  "unknown",
		},
		"performance": gin.H{
			"avg_execution_time": "unknown",
			"cpu_usage":          "unknown",
			"memory_usage":       "unknown",
		},
		"timestamp": model.Now(),
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "查询成功",
		"data":    metrics,
	})
}

// convertLogToResponse 将Log模型转换为响应格式
func (m *Module) convertLogToResponse(log *model.SchedulerLog) *LogResponse {
	details := ""
	if log.Details != nil {
		details = string(log.Details)
	}

	return &LogResponse{
		UUID:      log.UUID,
		Operation: log.Operation,
		JobName:   log.JobName,
		TaskID:    log.TaskID,
		Status:    log.Status,
		Message:   log.Message,
		Details:   details,
		TraceID:   log.TraceID,
		MQMsgID:   log.MQMsgID,
		NodeID:    log.NodeID,
		CreatedAt: log.CreatedAt,
	}
}

// convertConfigToResponse 将Config模型转换为响应格式
func (m *Module) convertConfigToResponse(config *model.SystemConfig) *ConfigResponse {
	return &ConfigResponse{
		UUID:         config.UUID,
		ConfigKey:    config.ConfigKey,
		ConfigValue:  config.ConfigValue,
		ConfigType:   config.ConfigType,
		Description:  config.Description,
		DefaultValue: config.DefaultValue,
		Version:      config.Version,
		CreatedAt:    config.CreatedAt,
		UpdatedAt:    config.UpdatedAt,
	}
}
