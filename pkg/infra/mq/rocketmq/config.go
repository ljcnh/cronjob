package rocketmq

import (
	"time"

	err "github.com/ljcnh/cronjob/pkg/infra/error"
)

// Config RocketMQ配置结构体
type Config struct {
	// 基础连接配置
	NameServer   []string `mapstructure:"nameserver" yaml:"nameserver"`       // NameServer地址列表
	Namespace    string   `mapstructure:"namespace" yaml:"namespace"`         // 命名空间
	InstanceName string   `mapstructure:"instance_name" yaml:"instance_name"` // 实例名称

	// 主题配置
	Topic string `mapstructure:"topic" yaml:"topic"` // 主题名称，默认：cronjob-tasks

	// 生产者配置
	Producer ProducerConfig `mapstructure:"producer" yaml:"producer"`

	// 消费者配置
	Consumer ConsumerConfig `mapstructure:"consumer" yaml:"consumer"`

	// 通用配置
	RetryCount int `mapstructure:"retry_count" yaml:"retry_count"` // 连接重试次数
	Timeout    int `mapstructure:"timeout" yaml:"timeout"`         // 超时时间(秒)
}

// ProducerConfig 生产者配置
type ProducerConfig struct {
	GroupName                     string        `mapstructure:"group_name" yaml:"group_name"`                                                 // 生产者组名
	SendMsgTimeout                time.Duration `mapstructure:"send_msg_timeout" yaml:"send_msg_timeout"`                                     // 发送消息超时时间
	CompressMsgBody               bool          `mapstructure:"compress_msg_body" yaml:"compress_msg_body"`                                   // 是否压缩消息体
	MaxMessageSize                int           `mapstructure:"max_message_size" yaml:"max_message_size"`                                     // 最大消息大小
	RetryTimesWhenSendFailed      int           `mapstructure:"retry_times_when_send_failed" yaml:"retry_times_when_send_failed"`             // 同步发送失败重试次数
	RetryTimesWhenSendAsyncFailed int           `mapstructure:"retry_times_when_send_async_failed" yaml:"retry_times_when_send_async_failed"` // 异步发送失败重试次数
}

// ConsumerConfig 消费者配置
type ConsumerConfig struct {
	GroupName                  string        `mapstructure:"group_name" yaml:"group_name"`                                         // 消费者组名
	MessageModel               string        `mapstructure:"message_model" yaml:"message_model"`                                   // 消息模式：CLUSTERING, BROADCASTING
	ConsumeFromWhere           string        `mapstructure:"consume_from_where" yaml:"consume_from_where"`                         // 消费起点：CONSUME_FROM_LAST_OFFSET, CONSUME_FROM_FIRST_OFFSET
	ConsumeMessageBatchMaxSize int           `mapstructure:"consume_message_batch_max_size" yaml:"consume_message_batch_max_size"` // 批量消费最大消息数
	ConsumeTimeout             time.Duration `mapstructure:"consume_timeout" yaml:"consume_timeout"`                               // 消费超时时间
	MaxReconsumeTimes          int           `mapstructure:"max_reconsume_times" yaml:"max_reconsume_times"`                       // 最大重新消费次数
	SuspendTime                time.Duration `mapstructure:"suspend_time" yaml:"suspend_time"`                                     // 暂停时间
	Tags                       []string      `mapstructure:"tags" yaml:"tags"`                                                     // 订阅标签
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		NameServer:   []string{"localhost:9876"},
		Namespace:    "",
		InstanceName: "cronjob_instance",
		Topic:        "cronjob-tasks", // 根据RocketMQ集成规范使用的主题名
		RetryCount:   3,
		Timeout:      30,
		Producer: ProducerConfig{
			GroupName:                     "cronjob_producer",
			SendMsgTimeout:                3 * time.Second,
			CompressMsgBody:               false,
			MaxMessageSize:                4 * 1024 * 1024, // 4MB
			RetryTimesWhenSendFailed:      2,
			RetryTimesWhenSendAsyncFailed: 2,
		},
		Consumer: ConsumerConfig{
			GroupName:                  "cronjob_consumer",
			MessageModel:               "CLUSTERING",
			ConsumeFromWhere:           "CONSUME_FROM_LAST_OFFSET",
			ConsumeMessageBatchMaxSize: 1,
			ConsumeTimeout:             15 * time.Second,
			MaxReconsumeTimes:          16,
			SuspendTime:                1 * time.Second,
			Tags:                       []string{"*"}, // 订阅所有标签
		},
	}
}

// Validate 验证配置
func (c *Config) Validate() error {
	if len(c.NameServer) == 0 {
		return err.ErrInvalidNameServer
	}

	if c.Topic == "" {
		return err.ErrInvalidTopic
	}

	if c.Producer.GroupName == "" {
		return err.ErrInvalidProducerGroup
	}

	if c.Consumer.GroupName == "" {
		return err.ErrInvalidConsumerGroup
	}

	return nil
}

// GetProducerGroup 获取生产者组名
func (c *Config) GetProducerGroup() string {
	return c.Producer.GroupName
}

// GetConsumerGroup 获取消费者组名
func (c *Config) GetConsumerGroup() string {
	return c.Consumer.GroupName
}

// GetTopic 获取主题名称
func (c *Config) GetTopic() string {
	return c.Topic
}

// GetNameServers 获取NameServer地址
func (c *Config) GetNameServers() []string {
	return c.NameServer
}
