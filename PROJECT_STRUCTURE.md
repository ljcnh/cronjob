cronjob/
├── cmd/                                    # 应用程序入口
│   ├── scheduler/                          # 调度器服务
│   │   └── main.go                         # 调度器主程序
│   ├── executor/                           # 执行器服务
│   │   └── main.go                         # 执行器主程序
│   ├── api/                                # API 服务
│   │   └── main.go                         # Web API 主程序
│   └── cli/                                # 命令行工具
│       └── main.go                         # CLI 工具主程序
│
├── internal/                               # 内部包，不对外暴露
│   ├── scheduler/                          # 调度器模块
│   │   ├── cron.go                         # Cron 调度器实现
│   │   ├── timewheel.go                    # 时间轮调度器实现
│   │   ├── adaptive.go                     # 自适应调度器
│   │   └── interface.go                    # 调度器接口定义
│   │
│   ├── executor/                           # 执行器模块
│   │   ├── factory.go                      # 执行器工厂
│   │   ├── http_executor.go                # HTTP 执行器
│   │   ├── shell_executor.go               # Shell 执行器
│   │   ├── sql_executor.go                 # SQL 执行器
│   │   └── interface.go                    # 执行器接口定义
│   │
│   ├── config/                             # 配置管理模块
│   │   ├── manager.go                      # 配置管理器
│   │   ├── database.go                     # 数据库配置管理
│   │   ├── validator.go                    # 配置验证器
│   │   └── watcher.go                      # 配置变更监听器
│   │
│   ├── message/                            # 消息处理模块
│   │   ├── producer.go                     # 消息生产者
│   │   ├── consumer.go                     # 消息消费者
│   │   ├── handler.go                      # 消息处理器
│   │   └── types.go                        # 消息类型定义
│   │
│   ├── storage/                            # 存储模块
│   │   ├── mysql/                          # MySQL 相关
│   │   │   ├── job.go                      # 任务配置表操作
│   │   │   ├── execution.go                # 执行记录表操作
│   │   │   └── migration.go                # 数据库迁移
│   │   ├── redis/                          # Redis 相关
│   │   │   ├── cache.go                    # 缓存操作
│   │   │   ├── lock.go                     # 分布式锁
│   │   │   └── pubsub.go                   # 发布订阅
│   │   └── repository.go                   # 存储接口定义
│   │
│   ├── api/                                # API 模块
│   │   ├── handlers/                       # HTTP 处理器
│   │   │   ├── job.go                      # 任务相关 API
│   │   │   ├── execution.go                # 执行记录 API
│   │   │   ├── health.go                   # 健康检查 API
│   │   │   └── metrics.go                  # 监控指标 API
│   │   ├── middleware/                     # 中间件
│   │   │   ├── auth.go                     # 认证中间件
│   │   │   ├── cors.go                     # CORS 中间件
│   │   │   ├── logging.go                  # 日志中间件
│   │   │   └── rate_limit.go               # 限流中间件
│   │   └── routes.go                       # 路由定义
│   │
│   ├── monitor/                            # 监控模块
│   │   ├── metrics.go                      # 指标收集
│   │   ├── tracer.go                       # 链路追踪
│   │   ├── alerter.go                      # 告警处理
│   │   └── dashboard.go                    # 监控面板
│   │
│   └── common/                             # 通用模块
│       ├── errors/                         # 错误定义
│       │   ├── codes.go                    # 错误码定义
│       │   └── errors.go                   # 错误类型定义
│       ├── utils/                          # 工具函数
│       │   ├── id.go                       # ID 生成器
│       │   ├── time.go                     # 时间工具
│       │   ├── cron.go                     # Cron 工具
│       │   └── retry.go                    # 重试工具
│       └── constants/                      # 常量定义
│           ├── topic.go                    # MQ Topic 常量
│           ├── status.go                   # 状态常量
│           └── config.go                   # 配置常量
│
├── pkg/                                    # 可复用的公共包
│   ├── logger/                             # 日志包
│   │   ├── logger.go                       # 日志初始化
│   │   └── fields.go                       # 日志字段定义
│   ├── database/                           # 数据库包
│   │   ├── mysql.go                        # MySQL 连接
│   │   └── redis.go                        # Redis 连接
│   ├── mq/                                 # 消息队列包
│   │   ├── rocketmq.go                     # RocketMQ 客户端
│   │   └── config.go                       # MQ 配置
│   └── server/                             # 服务器包
│       ├── http.go                         # HTTP 服务器
│       └── graceful.go                     # 优雅关闭
│
├── configs/                                # 配置文件
│   ├── config.yaml                         # 主配置文件
│   ├── config.dev.yaml                     # 开发环境配置
│   ├── config.prod.yaml                    # 生产环境配置
│   └── sql/                                # SQL 脚本
│       ├── schema.sql                      # 数据库架构
│       └── init_data.sql                   # 初始化数据
│
├── deployments/                            # 部署相关文件
│   ├── docker/                             # Docker 相关
│   │   ├── Dockerfile.scheduler            # 调度器镜像
│   │   ├── Dockerfile.executor             # 执行器镜像
│   │   ├── Dockerfile.api                  # API 镜像
│   │   └── docker-compose.yml              # Docker Compose 配置
│   ├── kubernetes/                         # K8s 部署文件
│   │   ├── namespace.yaml                  # 命名空间
│   │   ├── configmap.yaml                  # 配置映射
│   │   ├── deployment.yaml                 # 部署配置
│   │   └── service.yaml                    # 服务配置
│   └── terraform/                          # 基础设施代码
│       ├── main.tf                         # 主配置
│       └── variables.tf                    # 变量定义
│
├── scripts/                                # 脚本文件
│   ├── build.sh                            # 构建脚本
│   ├── deploy.sh                           # 部署脚本
│   ├── test.sh                             # 测试脚本
│   └── migrate.sh                          # 数据库迁移脚本
│
├── docs/                                   # 文档
│   ├── architecture.md                     # 系统架构文档
│   ├── api.md                              # API 文档
│   ├── deployment.md                       # 部署文档
│   ├── development.md                      # 开发文档
│   └── images/                             # 文档图片
│       └── architecture.png                # 架构图
│
├── tests/                                  # 测试文件
│   ├── unit/                               # 单元测试
│   │   ├── scheduler_test.go               # 调度器测试
│   │   ├── executor_test.go                # 执行器测试
│   │   └── config_test.go                  # 配置测试
│   ├── integration/                        # 集成测试
│   │   ├── api_test.go                     # API 集成测试
│   │   └── e2e_test.go                     # 端到端测试
│   └── fixtures/                           # 测试数据
│       ├── jobs.json                       # 测试任务配置
│       └── mock_data.sql                   # 模拟数据
│
├── tools/                                  # 工具和实用程序
│   ├── gen/                                # 代码生成工具
│   │   ├── main.go                         # 生成器主程序
│   │   └── templates/                      # 代码模板
│   └── migration/                          # 数据迁移工具
│       └── main.go                         # 迁移工具主程序
│
├── .gitignore                              # Git 忽略文件
├── .golangci.yml                           # Go 代码检查配置
├── go.mod                                  # Go 模块文件
├── go.sum                                  # Go 依赖校验文件
├── Makefile                                # Make 构建文件
└── README.md                               # 项目说明文档