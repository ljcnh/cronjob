package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"cronjob/internal/pkg/repo"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Module API模块结构体
type Module struct {
	logger     *zap.Logger
	db         *gorm.DB
	server     *http.Server
	router     *gin.Engine
	jobRepo    *repo.JobConfigRepo
	logRepo    *repo.SchedulerLogRepo
	configRepo *repo.SystemConfigRepo
}

// NewModule 创建新的API模块实例
func NewModule(logger *zap.Logger, db *gorm.DB) *Module {
	if logger == nil {
		panic("logger不能为空")
	}
	if db == nil {
		panic("数据库连接不能为空")
	}

	module := &Module{
		logger:     logger,
		db:         db,
		jobRepo:    repo.NewJobConfigRepo(db),
		logRepo:    repo.NewSchedulerLogRepo(db),
		configRepo: repo.NewSystemConfigRepo(db),
	}

	// 初始化路由
	module.initRouter()

	return module
}

// initRouter 初始化路由
func (m *Module) initRouter() {
	// 设置Gin模式
	if viper.GetString("env") == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// 创建Gin引擎
	m.router = gin.New()

	// 添加中间件
	m.router.Use(m.loggerMiddleware())
	m.router.Use(m.recoveryMiddleware())
	m.router.Use(m.corsMiddleware())

	// 注册路由
	m.registerRoutes()
}

// Start 启动API模块
func (m *Module) Start(ctx context.Context) error {
	port := viper.GetString("api.port")
	if port == "" {
		port = "8080"
	}

	m.server = &http.Server{
		Addr:    ":" + port,
		Handler: m.router,
		// 设置超时时间
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	m.logger.Info("API模块启动", zap.String("port", port))

	// 启动HTTP服务器
	go func() {
		if err := m.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			m.logger.Error("API服务器启动失败", zap.Error(err))
		}
	}()

	// 等待上下文取消或超时
	<-ctx.Done()
	return nil
}

// Stop 停止API模块
func (m *Module) Stop(ctx context.Context) error {
	if m.server == nil {
		return nil
	}

	m.logger.Info("正在停止API模块")

	// 优雅关闭HTTP服务器
	if err := m.server.Shutdown(ctx); err != nil {
		m.logger.Error("API服务器关闭失败", zap.Error(err))
		return fmt.Errorf("API服务器关闭失败: %w", err)
	}

	m.logger.Info("API模块已停止")
	return nil
}

// Name 返回模块名称
func (m *Module) Name() string {
	return "API-Server"
}

// registerRoutes 注册所有路由
func (m *Module) registerRoutes() {
	// 健康检查
	m.router.GET("/health", m.healthCheck)

	// API版本组
	v1 := m.router.Group("/api/v1")
	{
		// 任务配置相关路由
		jobs := v1.Group("/jobs")
		{
			jobs.GET("", m.listJobs)                  // 获取任务列表
			jobs.POST("", m.createJob)                // 创建任务
			jobs.GET("/:name", m.getJob)              // 获取单个任务
			jobs.PUT("/:name", m.updateJob)           // 更新任务
			jobs.DELETE("/:name", m.deleteJob)        // 删除任务
			jobs.POST("/:name/trigger", m.triggerJob) // 手动触发任务
			jobs.PUT("/:name/enable", m.enableJob)    // 启用任务
			jobs.PUT("/:name/disable", m.disableJob)  // 禁用任务
		}

		// 任务执行日志相关路由
		logs := v1.Group("/logs")
		{
			logs.GET("", m.listLogs)     // 获取日志列表
			logs.GET("/:uuid", m.getLog) // 获取单个日志
			logs.DELETE("", m.cleanLogs) // 清理日志
		}

		// 系统配置相关路由
		configs := v1.Group("/configs")
		{
			configs.GET("", m.listConfigs)          // 获取配置列表
			configs.PUT("/:key", m.updateConfig)    // 更新配置
			configs.POST("/reload", m.reloadConfig) // 重新加载配置
		}

		// 系统监控相关路由
		monitor := v1.Group("/monitor")
		{
			monitor.GET("/status", m.getSystemStatus) // 获取系统状态
			monitor.GET("/metrics", m.getMetrics)     // 获取系统指标
		}
	}
}

// healthCheck 健康检查
func (m *Module) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"timestamp": time.Now().Unix(),
		"service":   "cronjob-api",
	})
}
