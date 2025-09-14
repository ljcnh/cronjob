package err

import "errors"

// RocketMQ相关错误定义
var (
	// 配置错误
	ErrInvalidNameServer    = errors.New("nameserver地址不能为空")
	ErrInvalidTopic         = errors.New("主题名称不能为空")
	ErrInvalidProducerGroup = errors.New("生产者组名不能为空")
	ErrInvalidConsumerGroup = errors.New("消费者组名不能为空")

	// 连接错误
	ErrProducerNotConnected = errors.New("生产者未连接")
	ErrConsumerNotConnected = errors.New("消费者未连接")
	ErrConnectionFailed     = errors.New("连接RocketMQ失败")
	ErrConnectionTimeout    = errors.New("连接RocketMQ超时")

	// 消息错误
	ErrMessageEmpty         = errors.New("消息内容不能为空")
	ErrMessageTooLarge      = errors.New("消息大小超过限制")
	ErrInvalidMessageFormat = errors.New("消息格式无效")
	ErrSerializeMessage     = errors.New("消息序列化失败")
	ErrDeserializeMessage   = errors.New("消息反序列化失败")

	// 发送错误
	ErrSendMessageFailed   = errors.New("发送消息失败")
	ErrSendMessageTimeout  = errors.New("发送消息超时")
	ErrSendMessageRejected = errors.New("发送消息被拒绝")

	// 消费错误
	ErrConsumeMessageFailed = errors.New("消费消息失败")
	ErrMessageHandlerNil    = errors.New("消息处理器不能为空")
	ErrMessageHandlerPanic  = errors.New("消息处理器发生panic")

	// 操作错误
	ErrClientNotStarted     = errors.New("客户端未启动")
	ErrClientAlreadyStarted = errors.New("客户端已启动")
	ErrClientShutdown       = errors.New("客户端已关闭")

	// 配置错误
	ErrMQTypeNotSupported = errors.New("MQ类型不支持")
)
