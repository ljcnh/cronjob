# CronJob - 可配置的定时任务系统

基于 Golang + RocketMQ 实现的高性能、可扩展的定时任务调度系统。

## 项目特性

- 🕐 **精确调度**：基于 Cron 表达式的精确定时调度
- 🚀 **高性能**：支持时间轮算法，可处理大量并发任务
- 🔄 **动态配置**：支持数据库存储的动态任务配置
- 📨 **异步解耦**：基于 RocketMQ 的消息队列架构
- 🛡️ **高可靠**：支持任务重试、死信处理、故障恢复
- 📊 **可观测**：完整的监控指标和链路追踪
- 🔧 **易扩展**：插件化的执行器架构

## 技术栈

- **语言**：Go 1.21+
- **消息队列**：RocketMQ
- **数据库**：MySQL + Redis
- **配置管理**：Viper
- **日志**：Zap
- **Web框架**：Gin
- **ORM**：GORM

## 项目结构

```
cronjob/
├── cmd/                    # 应用程序入口
├── internal/               # 内部包，不对外暴露
├── pkg/                    # 可复用的公共包
├── configs/                # 配置文件
├── deployments/            # 部署相关文件
├── scripts/                # 脚本文件
├── docs/                   # 文档
├── tests/                  # 测试文件
└── tools/                  # 工具和实用程序
```

## 快速开始

TODO: 待完善

## 文档

- [系统架构](docs/architecture.md)
- [API 文档](docs/api.md)
- [部署指南](docs/deployment.md)
- [开发指南](docs/development.md)