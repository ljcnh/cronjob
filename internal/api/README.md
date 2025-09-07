# Cronjob API 使用文档

基于 Gin 框架实现的定时任务管理 API 服务。

## API 模块特性

- **RESTful API**: 完整的任务配置 CRUD 操作
- **中间件支持**: 日志记录、异常恢复、CORS 跨域
- **分页查询**: 支持任务列表分页和条件筛选
- **优雅关闭**: 支持优雅关闭和超时保护
- **参数验证**: 完整的请求参数验证
- **错误处理**: 统一的错误响应格式

## 路由结构

### 健康检查
- `GET /health` - 服务健康检查

### 任务管理 (/api/v1/jobs)
- `GET /api/v1/jobs` - 获取任务列表
- `POST /api/v1/jobs` - 创建任务
- `GET /api/v1/jobs/:name` - 获取单个任务
- `PUT /api/v1/jobs/:name` - 更新任务
- `DELETE /api/v1/jobs/:name` - 删除任务
- `POST /api/v1/jobs/:name/trigger` - 手动触发任务
- `PUT /api/v1/jobs/:name/enable` - 启用任务
- `PUT /api/v1/jobs/:name/disable` - 禁用任务

### 日志查询 (/api/v1/logs)
- `GET /api/v1/logs` - 获取日志列表
- `GET /api/v1/logs/:uuid` - 获取单个日志
- `DELETE /api/v1/logs` - 清理日志

### 系统配置 (/api/v1/configs)
- `GET /api/v1/configs` - 获取配置列表
- `PUT /api/v1/configs/:key` - 更新配置
- `POST /api/v1/configs/reload` - 重新加载配置

### 系统监控 (/api/v1/monitor)
- `GET /api/v1/monitor/status` - 获取系统状态
- `GET /api/v1/monitor/metrics` - 获取系统指标

## 使用示例

### 1. 创建任务

```bash
curl -X POST http://localhost:8080/api/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "test-job",
    "description": "测试任务",
    "cron_expr": "0 */5 * * * *",
    "task_type": "http",
    "category": "test",
    "enabled": true,
    "config": {
      "url": "http://example.com/api",
      "method": "GET",
      "timeout": 30
    },
    "timeout": 60,
    "max_retry": 3,
    "retry_interval": 60,
    "priority": 5
  }'
```

### 2. 获取任务列表

```bash
curl "http://localhost:8080/api/v1/jobs?page=1&page_size=10&category=test&enabled=true"
```

### 3. 手动触发任务

```bash
curl -X POST http://localhost:8080/api/v1/jobs/test-job/trigger
```

### 4. 启用/禁用任务

```bash
# 启用任务
curl -X PUT http://localhost:8080/api/v1/jobs/test-job/enable

# 禁用任务
curl -X PUT http://localhost:8080/api/v1/jobs/test-job/disable
```

### 5. 获取系统状态

```bash
curl http://localhost:8080/api/v1/monitor/status
```

## 响应格式

### 成功响应
```json
{
  "code": 200,
  "message": "查询成功",
  "data": {
    // 具体数据
  }
}
```

### 错误响应
```json
{
  "code": 400,
  "message": "请求参数错误",
  "error": "具体错误信息"
}
```

## 任务配置参数说明

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 是 | 任务名称，唯一标识 |
| description | string | 否 | 任务描述 |
| cron_expr | string | 是 | Cron表达式 |
| task_type | string | 是 | 任务类型: http, flow, worker, shell, sql |
| category | string | 否 | 任务分类，默认 "default" |
| enabled | boolean | 否 | 是否启用，默认 true |
| config | object | 是 | 任务配置参数，JSON格式 |
| timeout | number | 否 | 超时时间(秒)，默认 30 |
| max_retry | number | 否 | 最大重试次数，默认 3 |
| retry_interval | number | 否 | 重试间隔(秒)，默认 60 |
| priority | number | 否 | 任务优先级 1-10，默认 5 |
| tags | object | 否 | 任务标签，JSON格式 |

## 集成到 Server

API 模块已集成到主服务器架构中，使用方式：

```go
// 创建API模块
apiModule := api.NewModule(logger, db)

// 创建服务器
server := internal.NewServer(logger, db,
    internal.WithAPIModule(apiModule),
    // ... 其他模块
)

// 启动服务器
if err := server.Start(context.Background()); err != nil {
    log.Fatal("服务器启动失败:", err)
}
```

## 配置说明

在配置文件中可以设置：

```yaml
api:
  port: "8080"                    # API服务端口
  
env: "development"                # 环境模式

modules:
  api_enabled: true               # 启用API模块
```

API 模块会根据配置自动调整运行模式和端口设置。