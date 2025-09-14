package executor

import (
	"context"
	"fmt"
	"time"

	"github.com/ljcnh/cronjob/internal/pkg/model"
	"github.com/ljcnh/cronjob/internal/pkg/repo"
	"github.com/ljcnh/cronjob/pkg/infra/db"
	"github.com/spf13/viper"
)

// 轮询间隔（秒）
const pollInterval = 5

func InitExecutorAndStart(cfg string) {
	// 1. 加载配置
	confFile := "conf/config.yaml"
	if cfg != "" {
		confFile = cfg
	}
	viper.SetConfigFile(confFile)
	viper.SetConfigType("yaml")
	err := viper.ReadInConfig()
	if err != nil {
		panic(err)
	}

	// 初始化mysql
	err = db.InitMySQLClient()
	if err != nil {
		panic(err)
	}

	// 创建任务配置仓库实例
	jobRepo := repo.NewJobConfigRepo(db.GetClient())

	// 启动轮询协程
	go startPolling(jobRepo)

	// 保持程序运行
	select {}
}

// startPolling 开始轮询数据库中的任务配置
func startPolling(jobRepo *repo.JobConfigRepo) {
	fmt.Println("执行器开始轮询任务配置...")

	// 创建一个定时器，每隔pollInterval秒执行一次
	ticker := time.NewTicker(pollInterval * time.Second)
	defer ticker.Stop()

	// 上次执行时间记录
	lastExecution := make(map[string]time.Time)

	for {
		select {
		case <-ticker.C:
			// 创建上下文
			ctx := context.Background()

			// 获取所有启用的任务
			enabledJobs, err := jobRepo.GetEnabledJobs(ctx)
			if err != nil {
				fmt.Printf("查询启用的任务失败: %v\n", err)
				continue
			}

			// 检查每个任务是否需要执行
			for _, job := range enabledJobs {
				// 这里简化处理，实际应该解析cron表达式来判断是否需要执行
				// 这里我们简单地认为如果距离上次执行超过了轮询间隔，就执行任务
				lastTime, exists := lastExecution[job.UUID]
				if !exists || time.Since(lastTime) > time.Duration(pollInterval)*time.Second {
					// 执行任务
					go executeJob(ctx, job)
					// 更新上次执行时间
					lastExecution[job.UUID] = time.Now()
				}
			}
		}
	}
}

// executeJob 执行具体的任务
func executeJob(ctx context.Context, job *model.JobConfig) {
	fmt.Printf("[%s] 开始执行任务: %s (类型: %s)\n", time.Now().Format("2006-01-02 15:04:05"), job.Name, job.TaskType)

	// 记录开始时间
	startTime := time.Now()

	// 这里应该根据任务类型执行不同的操作
	// 简化处理，只是打印任务信息
	success := true
	errMsg := ""

	// 模拟任务执行
	switch job.TaskType {
	case "http":
		// 执行HTTP请求任务
		fmt.Printf("执行HTTP任务: %s, 配置: %s\n", job.Name, job.Config)
	case "shell":
		// 执行Shell命令任务
		fmt.Printf("执行Shell任务: %s, 配置: %s\n", job.Name, job.Config)
	case "sql":
		// 执行SQL查询任务
		fmt.Printf("执行SQL任务: %s, 配置: %s\n", job.Name, job.Config)
	case "flow":
		// 执行工作流任务
		fmt.Printf("执行工作流任务: %s, 配置: %s\n", job.Name, job.Config)
	case "worker":
		// 执行Worker任务
		fmt.Printf("执行Worker任务: %s, 配置: %s\n", job.Name, job.Config)
	default:
		// 未知任务类型
		fmt.Printf("未知任务类型: %s\n", job.TaskType)
		success = false
		errMsg = "未知任务类型"
	}

	// 记录执行时间
	duration := time.Since(startTime)

	// 输出执行结果
	if success {
		fmt.Printf("[%s] 任务执行成功: %s, 耗时: %v\n", time.Now().Format("2006-01-02 15:04:05"), job.Name, duration)
	} else {
		fmt.Printf("[%s] 任务执行失败: %s, 错误: %s, 耗时: %v\n", time.Now().Format("2006-01-02 15:04:05"), job.Name, errMsg, duration)
	}
}
