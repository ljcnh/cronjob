package iface

import (
	"context"

	"github.com/ljcnh/cronjob/internal/pkg/message"
)

// IClient MQ接口
type IClient interface {
	GetProducer() IProducer // 获取生产者
	GetConsumer() IConsumer /// 获取消费者
	Start() error           // 启动消费者和生产者
	Stop() error            // 关闭消费者和生产者
	IsHealthy() bool        // 检查是否健康
}

type MessageHandler interface {
	Handle(ctx context.Context, msg *message.TaskMessage) error
}

// type MessageHandlerFunc func(ctx context.Context, msg *message.TaskMessage) error

// func (f MessageHandlerFunc) Handle(ctx context.Context, msg *message.TaskMessage) error {
// 	return f(ctx, msg)
// }

type IProducer interface {
	Start() error
	Stop() error
	Send(ctx context.Context, msg *message.TaskMessage) error
	SendAsync(ctx context.Context, msg *message.TaskMessage, callback func(error)) error
	SendDelayed(ctx context.Context, msg *message.TaskMessage, delayLevel int) error
	IsStarted() bool
}

type IConsumer interface {
	Start() error
	Stop() error
	// Subscribe(handler MessageHandler) error
	// SubscribeWithTags(tags []string, handler MessageHandler) error
	IsStarted() bool
}

// // SendResult 发送结果
// type SendResult struct {
// 	MessageID     string // 消息ID
// 	MessageQueue  string // 消息队列
// 	QueueOffset   int64  // 队列偏移量
// 	TransactionID string // 事务ID（如果是事务消息）
// 	Success       bool   // 发送是否成功
// 	Error         error  // 错误信息
// }

type ConsumeResult int

const (
	// ConsumeSuccess 消费成功
	ConsumeSuccess ConsumeResult = iota
	// ConsumeRetryLater 稍后重试
	ConsumeRetryLater
	// ConsumeFailure 消费失败
	ConsumeFailure
)

// // MessageProperties 消息属性
// type MessageProperties map[string]string

// // DelayLevel 延时级别定义
// const (
// 	DelayLevel1s  = 1  // 1秒
// 	DelayLevel5s  = 2  // 5秒
// 	DelayLevel10s = 3  // 10秒
// 	DelayLevel30s = 4  // 30秒
// 	DelayLevel1m  = 5  // 1分钟
// 	DelayLevel2m  = 6  // 2分钟
// 	DelayLevel3m  = 7  // 3分钟
// 	DelayLevel4m  = 8  // 4分钟
// 	DelayLevel5m  = 9  // 5分钟
// 	DelayLevel6m  = 10 // 6分钟
// 	DelayLevel7m  = 11 // 7分钟
// 	DelayLevel8m  = 12 // 8分钟
// 	DelayLevel9m  = 13 // 9分钟
// 	DelayLevel10m = 14 // 10分钟
// 	DelayLevel20m = 15 // 20分钟
// 	DelayLevel30m = 16 // 30分钟
// 	DelayLevel1h  = 17 // 1小时
// 	DelayLevel2h  = 18 // 2小时
// )
