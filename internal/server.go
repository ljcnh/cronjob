package internal

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ModuleConfig 模块配置
type ModuleConfig struct {
	APIEnabled       bool `mapstructure:"api_enabled"`
	SchedulerEnabled bool `mapstructure:"scheduler_enabled"`
	ExecutorEnabled  bool `mapstructure:"executor_enabled"`
	ConfigEnabled    bool `mapstructure:"config_enabled"`
}

// APIModule API服务模块接口
type APIModule interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Name() string
}

// SchedulerModule 调度器模块接口
type SchedulerModule interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Name() string
}

// ExecutorModule 执行器模块接口
type ExecutorModule interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Name() string
}

// ConfigModule 配置管理模块接口
type ConfigModule interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Name() string
	Reload(ctx context.Context) error
}

// Server 主服务器结构体
type Server struct {
	config       *ModuleConfig
	logger       *zap.Logger
	db           *gorm.DB
	api          APIModule
	scheduler    SchedulerModule
	executor     ExecutorModule
	configMgr    ConfigModule
	cancel       context.CancelFunc
	wg           sync.WaitGroup
	shutdownChan chan os.Signal
}

// ServerOption 服务器选项函数
type ServerOption func(*Server)

// WithAPIModule 设置API模块
func WithAPIModule(api APIModule) ServerOption {
	return func(s *Server) {
		s.api = api
	}
}

// WithSchedulerModule 设置调度器模块
func WithSchedulerModule(scheduler SchedulerModule) ServerOption {
	return func(s *Server) {
		s.scheduler = scheduler
	}
}

// WithExecutorModule 设置执行器模块
func WithExecutorModule(executor ExecutorModule) ServerOption {
	return func(s *Server) {
		s.executor = executor
	}
}

// WithConfigModule 设置配置管理模块
func WithConfigModule(configMgr ConfigModule) ServerOption {
	return func(s *Server) {
		s.configMgr = configMgr
	}
}

// NewServer 创建新的服务器实例
func NewServer(logger *zap.Logger, db *gorm.DB, opts ...ServerOption) *Server {
	if logger == nil {
		panic("logger不能为空")
	}
	if db == nil {
		panic("数据库连接不能为空")
	}

	// 加载模块配置
	config := &ModuleConfig{
		APIEnabled:       viper.GetBool("modules.api_enabled"),
		SchedulerEnabled: viper.GetBool("modules.scheduler_enabled"),
		ExecutorEnabled:  viper.GetBool("modules.executor_enabled"),
		ConfigEnabled:    viper.GetBool("modules.config_enabled"),
	}

	// 设置默认值
	if !viper.IsSet("modules.api_enabled") {
		config.APIEnabled = true
	}
	if !viper.IsSet("modules.scheduler_enabled") {
		config.SchedulerEnabled = true
	}
	if !viper.IsSet("modules.executor_enabled") {
		config.ExecutorEnabled = true
	}
	if !viper.IsSet("modules.config_enabled") {
		config.ConfigEnabled = true
	}

	server := &Server{
		config:       config,
		logger:       logger,
		db:           db,
		shutdownChan: make(chan os.Signal, 1),
	}

	// 应用选项
	for _, opt := range opts {
		if opt != nil {
			opt(server)
		}
	}

	return server
}

// Start 启动服务器
func (s *Server) Start(ctx context.Context) error {
	s.logger.Info("开始启动定时任务服务器")

	// 创建可取消的上下文
	ctx, cancel := context.WithCancel(ctx)
	s.cancel = cancel

	// 监听系统信号
	signal.Notify(s.shutdownChan, syscall.SIGINT, syscall.SIGTERM)

	// 启动各个模块
	if err := s.startModules(ctx); err != nil {
		s.logger.Error("启动模块失败", zap.Error(err))
		return fmt.Errorf("启动模块失败: %w", err)
	}

	s.logger.Info("定时任务服务器启动成功")

	// 等待关闭信号
	go s.waitForShutdown()

	// 阻塞等待所有模块结束
	s.wg.Wait()

	s.logger.Info("定时任务服务器已停止")
	return nil
}

// startModules 启动各个模块
func (s *Server) startModules(ctx context.Context) error {
	// 按照依赖顺序启动模块

	// 1. 配置管理模块（最先启动）
	if s.config.ConfigEnabled && s.configMgr != nil {
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			if err := s.configMgr.Start(ctx); err != nil {
				s.logger.Error("配置管理模块启动失败", zap.Error(err))
				s.cancel()
				return
			}
			s.logger.Info("配置管理模块启动成功")
		}()
		// 等待配置模块初始化完成
		time.Sleep(100 * time.Millisecond)
	}

	// 2. 执行器模块
	if s.config.ExecutorEnabled && s.executor != nil {
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			if err := s.executor.Start(ctx); err != nil {
				s.logger.Error("执行器模块启动失败", zap.Error(err))
				s.cancel()
				return
			}
			s.logger.Info("执行器模块启动成功")
		}()
	}

	// 3. 调度器模块
	if s.config.SchedulerEnabled && s.scheduler != nil {
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			if err := s.scheduler.Start(ctx); err != nil {
				s.logger.Error("调度器模块启动失败", zap.Error(err))
				s.cancel()
				return
			}
			s.logger.Info("调度器模块启动成功")
		}()
	}

	// 4. API模块（最后启动）
	if s.config.APIEnabled && s.api != nil {
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			if err := s.api.Start(ctx); err != nil {
				s.logger.Error("API模块启动失败", zap.Error(err))
				s.cancel()
				return
			}
			s.logger.Info("API模块启动成功")
		}()
	}

	return nil
}

// waitForShutdown 等待关闭信号
func (s *Server) waitForShutdown() {
	sig := <-s.shutdownChan
	s.logger.Info("接收到关闭信号", zap.String("signal", sig.String()))

	// 开始优雅关闭
	if err := s.Stop(); err != nil {
		s.logger.Error("关闭服务器失败", zap.Error(err))
	}
}

// Stop 停止服务器
func (s *Server) Stop() error {
	s.logger.Info("开始停止定时任务服务器")

	// 取消上下文，通知所有模块停止
	if s.cancel != nil {
		s.cancel()
	}

	// 创建带超时的停止上下文
	stopCtx, stopCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer stopCancel()

	// 按照相反的顺序停止模块

	// 1. 先停止API模块（停止接收新请求）
	if s.config.APIEnabled && s.api != nil {
		if err := s.api.Stop(stopCtx); err != nil {
			s.logger.Error("停止API模块失败", zap.Error(err))
		} else {
			s.logger.Info("API模块已停止")
		}
	}

	// 2. 停止调度器模块（停止生成新任务）
	if s.config.SchedulerEnabled && s.scheduler != nil {
		if err := s.scheduler.Stop(stopCtx); err != nil {
			s.logger.Error("停止调度器模块失败", zap.Error(err))
		} else {
			s.logger.Info("调度器模块已停止")
		}
	}

	// 3. 停止执行器模块（完成正在执行的任务）
	if s.config.ExecutorEnabled && s.executor != nil {
		if err := s.executor.Stop(stopCtx); err != nil {
			s.logger.Error("停止执行器模块失败", zap.Error(err))
		} else {
			s.logger.Info("执行器模块已停止")
		}
	}

	// 4. 最后停止配置管理模块
	if s.config.ConfigEnabled && s.configMgr != nil {
		if err := s.configMgr.Stop(stopCtx); err != nil {
			s.logger.Error("停止配置管理模块失败", zap.Error(err))
		} else {
			s.logger.Info("配置管理模块已停止")
		}
	}

	s.logger.Info("定时任务服务器停止完成")
	return nil
}

// Reload 重新加载配置
func (s *Server) Reload() error {
	s.logger.Info("开始重新加载配置")

	// 重新加载viper配置
	if err := viper.ReadInConfig(); err != nil {
		s.logger.Error("重新加载配置文件失败", zap.Error(err))
		return fmt.Errorf("重新加载配置文件失败: %w", err)
	}

	// 更新模块配置
	oldConfig := *s.config
	s.config.APIEnabled = viper.GetBool("modules.api_enabled")
	s.config.SchedulerEnabled = viper.GetBool("modules.scheduler_enabled")
	s.config.ExecutorEnabled = viper.GetBool("modules.executor_enabled")
	s.config.ConfigEnabled = viper.GetBool("modules.config_enabled")

	s.logger.Info("配置已更新",
		zap.Bool("api_enabled", s.config.APIEnabled),
		zap.Bool("scheduler_enabled", s.config.SchedulerEnabled),
		zap.Bool("executor_enabled", s.config.ExecutorEnabled),
		zap.Bool("config_enabled", s.config.ConfigEnabled),
	)

	// 通知配置管理模块重新加载
	if s.config.ConfigEnabled && s.configMgr != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.configMgr.Reload(ctx); err != nil {
			s.logger.Error("配置管理模块重新加载失败", zap.Error(err))
			// 回滚配置
			*s.config = oldConfig
			return fmt.Errorf("配置管理模块重新加载失败: %w", err)
		}
	}

	s.logger.Info("配置重新加载完成")
	return nil
}

// GetModuleStatus 获取模块状态
func (s *Server) GetModuleStatus() map[string]interface{} {
	status := map[string]interface{}{
		"modules": map[string]interface{}{
			"api": map[string]interface{}{
				"enabled":   s.config.APIEnabled,
				"available": s.api != nil,
				"name":      "",
			},
			"scheduler": map[string]interface{}{
				"enabled":   s.config.SchedulerEnabled,
				"available": s.scheduler != nil,
				"name":      "",
			},
			"executor": map[string]interface{}{
				"enabled":   s.config.ExecutorEnabled,
				"available": s.executor != nil,
				"name":      "",
			},
			"config": map[string]interface{}{
				"enabled":   s.config.ConfigEnabled,
				"available": s.configMgr != nil,
				"name":      "",
			},
		},
	}

	// 获取模块名称
	if s.api != nil {
		status["modules"].(map[string]interface{})["api"].(map[string]interface{})["name"] = s.api.Name()
	}
	if s.scheduler != nil {
		status["modules"].(map[string]interface{})["scheduler"].(map[string]interface{})["name"] = s.scheduler.Name()
	}
	if s.executor != nil {
		status["modules"].(map[string]interface{})["executor"].(map[string]interface{})["name"] = s.executor.Name()
	}
	if s.configMgr != nil {
		status["modules"].(map[string]interface{})["config"].(map[string]interface{})["name"] = s.configMgr.Name()
	}

	return status
}
