-- 基于新的Go结构体更新的数据库设计
-- 数据库名称: cronjob
-- 字符集: utf8mb4
-- 排序规则: utf8mb4_unicode_ci

-- 创建数据库
CREATE DATABASE IF NOT EXISTS `cronjob` 
DEFAULT CHARACTER SET utf8mb4 
COLLATE utf8mb4_unicode_ci;

USE `cronjob`;

-- =====================================================
-- 1. 任务配置表 (job_configs)
-- 用途: 存储所有定时任务的配置信息  
-- 对应结构体: JobConfig
-- =====================================================
CREATE TABLE `job_configs` (
    -- BaseModel 字段
    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
    `uuid` varchar(48) NOT NULL DEFAULT '' COMMENT 'uuid',
    `created_at` bigint NOT NULL COMMENT '创建时间戳-毫秒',
    `updated_at` bigint NOT NULL COMMENT '更新时间戳-毫秒',
    `created_by` varchar(36) NOT NULL COMMENT '创建者的 username',
    `updated_by` varchar(36) NOT NULL COMMENT '更新者的 username',
    
    -- JobConfig 特有字段
    `name` varchar(100) NOT NULL COMMENT '任务名称，唯一标识',
    `description` text COMMENT '任务描述',
    `cron_expr` varchar(100) NOT NULL COMMENT 'Cron表达式',
    `task_type` varchar(50) NOT NULL COMMENT '任务类型: http, flow, worker, shell, sql',
    `category` varchar(50) DEFAULT 'default' COMMENT '任务分类',
    `enabled` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否启用: 0-禁用, 1-启用',
    `config` json NOT NULL COMMENT '任务配置参数，JSON格式',
    `timeout` int unsigned NOT NULL DEFAULT 30 COMMENT '超时时间(秒)',
    `max_retry` int unsigned NOT NULL DEFAULT 3 COMMENT '最大重试次数',
    `retry_interval` int unsigned NOT NULL DEFAULT 60 COMMENT '重试间隔(秒)',
    `priority` tinyint unsigned NOT NULL DEFAULT 5 COMMENT '任务优先级: 1-最高, 5-普通, 10-最低',
    `version` int unsigned NOT NULL DEFAULT 1 COMMENT '配置版本号，用于热更新',
    `tags` json DEFAULT NULL COMMENT '任务标签，用于分组和筛选',
    
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_name` (`name`),
    KEY `idx_enabled` (`enabled`),
    KEY `idx_category` (`category`),
    KEY `idx_priority` (`priority`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='任务配置表';

-- =====================================================
-- 2. 调度器操作日志表 (scheduler_log)
-- 用途: 记录调度器的所有操作行为，包括任务触发、配置变更等
-- 对应结构体: SchedulerLog
-- =====================================================
CREATE TABLE `scheduler_log` (
    -- BaseModel 字段
    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
    `uuid` varchar(48) NOT NULL DEFAULT '' COMMENT 'uuid',
    `created_at` bigint NOT NULL COMMENT '创建时间戳-毫秒',
    `updated_at` bigint NOT NULL COMMENT '更新时间戳-毫秒',
    `created_by` varchar(36) NOT NULL COMMENT '创建者的 username',
    `updated_by` varchar(36) NOT NULL COMMENT '更新者的 username',
    
    -- SchedulerLog 特有字段
    `operation` varchar(50) NOT NULL COMMENT '操作类型: trigger_job, add_job, remove_job, config_change, system_start, system_stop',
    `job_name` varchar(100) DEFAULT NULL COMMENT '相关任务名称',
    `task_id` varchar(64) DEFAULT NULL COMMENT '任务执行ID（仅trigger_job类型）',
    `status` enum('success','failed','pending') NOT NULL DEFAULT 'success' COMMENT '操作状态',
    `message` text NOT NULL COMMENT '操作描述信息',
    `details` json DEFAULT NULL COMMENT '详细信息',
    `trace_id` varchar(64) DEFAULT NULL COMMENT '链路追踪ID（仅trigger_job类型）',
    `mq_msg_id` varchar(100) DEFAULT NULL COMMENT 'RocketMQ消息ID（仅trigger_job类型）',
    `node_id` varchar(100) DEFAULT NULL COMMENT '调度器节点ID',
    
    PRIMARY KEY (`id`),
    KEY `idx_operation` (`operation`),
    KEY `idx_job_name` (`job_name`),
    KEY `idx_task_id` (`task_id`),
    KEY `idx_status` (`status`),
    KEY `idx_trace_id` (`trace_id`),
    KEY `idx_job_operation_time` (`job_name`, `operation`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='调度器操作日志表（包含任务触发记录）';

-- =====================================================
-- 3. 系统配置表 (system_config)
-- 用途: 存储系统级配置参数
-- 对应结构体: SystemConfig
-- =====================================================
CREATE TABLE `system_config` (
    -- BaseModel 字段
    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
    `uuid` varchar(48) NOT NULL DEFAULT '' COMMENT 'uuid',
    `created_at` bigint NOT NULL COMMENT '创建时间戳-毫秒',
    `updated_at` bigint NOT NULL COMMENT '更新时间戳-毫秒',
    `created_by` varchar(36) NOT NULL COMMENT '创建者的 username',
    `updated_by` varchar(36) NOT NULL COMMENT '更新者的 username',
    
    -- SystemConfig 特有字段
    `config_key` varchar(100) NOT NULL COMMENT '配置键',
    `config_value` text NOT NULL COMMENT '配置值',
    `config_type` enum('string','number','boolean','json') NOT NULL DEFAULT 'string' COMMENT '配置类型',
    `description` text COMMENT '配置描述',
    `editable` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否可编辑',
    
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_config_key` (`config_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统配置表';

-- =====================================================
-- 初始化系统配置数据
-- =====================================================
INSERT INTO `system_config` (
    `uuid`, `created_at`, `updated_at`, `created_by`, `updated_by`,
    `config_key`, `config_value`, `config_type`, `description`, `editable`
) VALUES
(UUID(), UNIX_TIMESTAMP(NOW()) * 1000, UNIX_TIMESTAMP(NOW()) * 1000, 'system', 'system',
 'max_concurrent_jobs', '100', 'number', '最大并发任务数', 1),
(UUID(), UNIX_TIMESTAMP(NOW()) * 1000, UNIX_TIMESTAMP(NOW()) * 1000, 'system', 'system',
 'default_timeout', '300', 'number', '默认超时时间(秒)', 1),
(UUID(), UNIX_TIMESTAMP(NOW()) * 1000, UNIX_TIMESTAMP(NOW()) * 1000, 'system', 'system',
 'default_retry_count', '3', 'number', '默认重试次数', 1),
(UUID(), UNIX_TIMESTAMP(NOW()) * 1000, UNIX_TIMESTAMP(NOW()) * 1000, 'system', 'system',
 'log_retention_days', '30', 'number', '日志保留天数', 1),
(UUID(), UNIX_TIMESTAMP(NOW()) * 1000, UNIX_TIMESTAMP(NOW()) * 1000, 'system', 'system',
 'scheduler_node_id', 'scheduler-001', 'string', '调度器节点ID', 1),
(UUID(), UNIX_TIMESTAMP(NOW()) * 1000, UNIX_TIMESTAMP(NOW()) * 1000, 'system', 'system',
 'enable_hot_reload', 'true', 'boolean', '是否启用配置热重载', 1),
(UUID(), UNIX_TIMESTAMP(NOW()) * 1000, UNIX_TIMESTAMP(NOW()) * 1000, 'system', 'system',
 'config_check_interval', '60', 'number', '配置检查间隔(秒)', 1);

-- =====================================================
-- 示例任务配置数据
-- =====================================================
INSERT INTO `job_configs` (
    `uuid`, `created_at`, `updated_at`, `created_by`, `updated_by`,
    `name`, `description`, `cron_expr`, `task_type`, `config`, 
    `timeout`, `max_retry`, `category`, `tags`
) VALUES 
(UUID(), UNIX_TIMESTAMP(NOW()) * 1000, UNIX_TIMESTAMP(NOW()) * 1000, 'system', 'system',
 'data_sync_job', '数据同步任务', '0 */5 * * * *', 'worker',
 '{"worker_type": "data_sync", "params": {"batch_size": 1000, "target_table": "sync_data"}}',
 60, 3, 'data', '["data", "sync", "batch"]'),

(UUID(), UNIX_TIMESTAMP(NOW()) * 1000, UNIX_TIMESTAMP(NOW()) * 1000, 'system', 'system',
 'trigger_flow_job', '触发流程引擎任务', '0 0 1 * * *', 'flow',
 '{"flow_id": "daily_report_flow", "params": {"date": "${today}", "format": "pdf"}}',
 120, 2, 'flow', '["flow", "report", "daily"]'),

(UUID(), UNIX_TIMESTAMP(NOW()) * 1000, UNIX_TIMESTAMP(NOW()) * 1000, 'system', 'system',
 'health_check_job', '健康检查任务', '0 */1 * * * *', 'http',
 '{"url": "http://localhost:8080/health", "method": "GET", "expected_status": 200, "timeout": 10}',
 30, 2, 'monitoring', '["health", "monitoring", "http"]'),

(UUID(), UNIX_TIMESTAMP(NOW()) * 1000, UNIX_TIMESTAMP(NOW()) * 1000, 'system', 'system',
 'database_backup_job', '数据库备份任务', '0 0 2 * * *', 'shell',
 '{"command": "mysqldump", "args": ["-u", "root", "-p", "cronjob"], "output_file": "/backup/cronjob_${date}.sql"}',
 300, 1, 'maintenance', '["backup", "database", "maintenance"]'),

(UUID(), UNIX_TIMESTAMP(NOW()) * 1000, UNIX_TIMESTAMP(NOW()) * 1000, 'system', 'system',
 'cleanup_logs_job', '清理过期日志任务', '0 0 3 * * 0', 'sql',
 '{"database": "cronjob", "query": "DELETE FROM scheduler_log WHERE created_at < (UNIX_TIMESTAMP(NOW()) - 30*24*3600) * 1000"}',
 180, 2, 'maintenance', '["cleanup", "logs", "maintenance"]');

-- =====================================================
-- 视图定义（便于查询统计）
-- =====================================================

-- 任务触发统计视图
CREATE VIEW `v_job_trigger_stats` AS
SELECT 
    j.id,
    j.name,
    j.description,
    j.enabled,
    j.category,
    j.priority,
    COUNT(l.id) as total_triggers,
    COUNT(CASE WHEN l.status = 'success' THEN 1 END) as success_count,
    COUNT(CASE WHEN l.status = 'failed' THEN 1 END) as failed_count,
    COUNT(CASE WHEN l.status = 'pending' THEN 1 END) as pending_count,
    ROUND(COUNT(CASE WHEN l.status = 'success' THEN 1 END) * 100.0 / NULLIF(COUNT(l.id), 0), 2) as success_rate,
    MAX(l.created_at) as last_trigger_time,
    j.updated_at as config_updated_at
FROM job_configs j
LEFT JOIN scheduler_log l ON j.name = l.job_name AND l.operation = 'trigger_job'
WHERE l.created_at >= (UNIX_TIMESTAMP(NOW()) - 30*24*3600) * 1000 OR l.created_at IS NULL
GROUP BY j.id, j.name, j.description, j.enabled, j.category, j.priority, j.updated_at;

-- 系统运行状态视图
CREATE VIEW `v_system_status` AS
SELECT 
    'job_configs' as table_name,
    COUNT(*) as total_count,
    COUNT(CASE WHEN enabled = 1 THEN 1 END) as enabled_count,
    COUNT(CASE WHEN enabled = 0 THEN 1 END) as disabled_count
FROM job_configs
UNION ALL
SELECT 
    'scheduler_log' as table_name,
    COUNT(*) as total_count,
    COUNT(CASE WHEN status = 'success' THEN 1 END) as success_count,
    COUNT(CASE WHEN status = 'failed' THEN 1 END) as failed_count
FROM scheduler_log
WHERE created_at >= (UNIX_TIMESTAMP(NOW()) - 24*3600) * 1000;

-- =====================================================
-- 存储过程：清理过期日志
-- =====================================================
DELIMITER $$
CREATE PROCEDURE CleanupExpiredLogs(IN retention_days INT)
BEGIN
    DECLARE done INT DEFAULT FALSE;
    DECLARE affected_rows INT DEFAULT 0;
    DECLARE retention_timestamp BIGINT;
    
    -- 计算保留时间的毫秒时间戳
    SET retention_timestamp = (UNIX_TIMESTAMP(NOW()) - retention_days * 24 * 3600) * 1000;
    
    -- 删除过期的调度器日志
    DELETE FROM scheduler_log 
    WHERE created_at < retention_timestamp;
    
    SET affected_rows = ROW_COUNT();
    
    -- 记录清理操作
    INSERT INTO scheduler_log (
        uuid, created_at, updated_at, created_by, updated_by,
        operation, message, details, node_id
    ) VALUES (
        UUID(),
        UNIX_TIMESTAMP(NOW()) * 1000,
        UNIX_TIMESTAMP(NOW()) * 1000,
        'system',
        'system',
        'system_cleanup',
        CONCAT('清理了 ', affected_rows, ' 条过期日志记录'),
        JSON_OBJECT('affected_rows', affected_rows, 'retention_days', retention_days),
        'system'
    );
    
    SELECT affected_rows as cleaned_logs_count;
END$$
DELIMITER ;

-- =====================================================
-- 触发器：任务配置变更时自动增加版本号
-- =====================================================
DELIMITER $$
CREATE TRIGGER tr_job_config_version_update
    BEFORE UPDATE ON job_configs
    FOR EACH ROW
BEGIN
    -- 如果关键配置字段发生变化，自动增加版本号
    IF (OLD.cron_expr != NEW.cron_expr 
        OR OLD.task_type != NEW.task_type 
        OR OLD.config != NEW.config 
        OR OLD.enabled != NEW.enabled 
        OR OLD.timeout != NEW.timeout 
        OR OLD.max_retry != NEW.max_retry 
        OR OLD.retry_interval != NEW.retry_interval 
        OR OLD.priority != NEW.priority) THEN
        SET NEW.version = OLD.version + 1;
        SET NEW.updated_at = UNIX_TIMESTAMP(NOW()) * 1000;
    END IF;
END$$
DELIMITER ;

-- =====================================================
-- 函数：获取下次执行时间（示例，需要根据实际Cron解析逻辑调整）
-- =====================================================
DELIMITER $$
CREATE FUNCTION GetNextExecutionTime(cron_expr VARCHAR(100))
RETURNS TIMESTAMP
READS SQL DATA
DETERMINISTIC
BEGIN
    -- 这里只是示例，实际应该根据Cron表达式计算
    -- 简单示例：每5分钟执行的任务
    IF cron_expr = '0 */5 * * * *' THEN
        RETURN DATE_ADD(NOW(), INTERVAL 5 MINUTE);
    END IF;
    
    -- 默认返回下一个小时
    RETURN DATE_ADD(NOW(), INTERVAL 1 HOUR);
END$$
DELIMITER ;