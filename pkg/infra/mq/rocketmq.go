package mq

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/ljcnh/cronjob/internal/pkg/message"
	infraerr "github.com/ljcnh/cronjob/pkg/infra/error"
	"github.com/ljcnh/cronjob/pkg/infra/mq/iface"

	"go.uber.org/zap"
)

// rocketMQClient RocketMQ客户端实现
type rocketMQClient struct {
	config   *Config
	logger   *zap.Logger
	producer iface.IProducer
	consumer iface.IConsumer
	mu       sync.RWMutex
	started  bool
}

// NewClient 创建新的RocketMQ客户端
func NewClient(config *Config, logger *zap.Logger) (iface.IClient, error) {
	if config == nil {
		config = DefaultConfig()
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("配置验证失败: %w", err)
	}

	if logger == nil {
		return nil, fmt.Errorf("logger不能为空")
	}

	client := &rocketMQClient{
		config: config,
		logger: logger,
	}

	// 创建生产者和消费者
	producer, err := newProducer(config, logger)
	if err != nil {
		return nil, fmt.Errorf("创建生产者失败: %w", err)
	}
	client.producer = producer

	consumer, err := newConsumer(config, logger)
	if err != nil {
		return nil, fmt.Errorf("创建消费者失败: %w", err)
	}
	client.consumer = consumer

	return client, nil
}

// GetProducer 获取生产者
func (c *rocketMQClient) GetProducer() iface.IProducer {
	return c.producer
}

// GetConsumer 获取消费者
func (c *rocketMQClient) GetConsumer() iface.IConsumer {
	return c.consumer
}

// Start 启动客户端
func (c *rocketMQClient) Start() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return infraerr.ErrClientAlreadyStarted
	}

	c.logger.Info("正在启动RocketMQ客户端")

	// 启动生产者
	if err := c.producer.Start(); err != nil {
		c.logger.Error("启动生产者失败", zap.Error(err))
		return fmt.Errorf("启动生产者失败: %w", err)
	}
	c.logger.Info("生产者启动成功")

	// 启动消费者
	if err := c.consumer.Start(); err != nil {
		c.logger.Error("启动消费者失败", zap.Error(err))
		// 如果消费者启动失败，停止生产者
		c.producer.Stop()
		return fmt.Errorf("启动消费者失败: %w", err)
	}
	c.logger.Info("消费者启动成功")

	c.started = true
	c.logger.Info("RocketMQ客户端启动成功")
	return nil
}

// Stop 停止客户端
func (c *rocketMQClient) Stop() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.started {
		return infraerr.ErrClientNotStarted
	}

	c.logger.Info("正在停止RocketMQ客户端")

	// 停止消费者
	if err := c.consumer.Stop(); err != nil {
		c.logger.Error("停止消费者失败", zap.Error(err))
	}

	// 停止生产者
	if err := c.producer.Stop(); err != nil {
		c.logger.Error("停止生产者失败", zap.Error(err))
	}

	c.started = false
	c.logger.Info("RocketMQ客户端停止成功")
	return nil
}

// IsHealthy 检查客户端健康状态
func (c *rocketMQClient) IsHealthy() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.started {
		return false
	}

	return c.producer.IsStarted() && c.consumer.IsStarted()
}

// rocketMQProducer RocketMQ生产者实现
type rocketMQProducer struct {
	config  *Config
	logger  *zap.Logger
	mu      sync.RWMutex
	started bool
	// TODO: 添加真实的RocketMQ生产者实例
	// producer rocketmq.Producer
}

// newProducer 创建新的生产者
func newProducer(config *Config, logger *zap.Logger) (iface.IProducer, error) {
	p := &rocketMQProducer{
		config: config,
		logger: logger,
	}

	// TODO: 初始化真实的RocketMQ生产者
	// 这里需要根据实际使用的RocketMQ Go客户端库来实现

	return p, nil
}

// Start 启动生产者
func (p *rocketMQProducer) Start() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.started {
		return infraerr.ErrClientAlreadyStarted
	}

	p.logger.Info("正在启动RocketMQ生产者",
		zap.String("group", p.config.GetProducerGroup()),
		zap.Strings("nameserver", p.config.GetNameServers()))

	// TODO: 启动真实的RocketMQ生产者
	// err := p.producer.Start()
	// if err != nil {
	//     return fmt.Errorf("启动RocketMQ生产者失败: %w", err)
	// }

	p.started = true
	p.logger.Info("RocketMQ生产者启动成功")
	return nil
}

// Stop 停止生产者
func (p *rocketMQProducer) Stop() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.started {
		return infraerr.ErrClientNotStarted
	}

	p.logger.Info("正在停止RocketMQ生产者")

	// TODO: 停止真实的RocketMQ生产者
	// err := p.producer.Shutdown()
	// if err != nil {
	//     p.logger.Error("停止RocketMQ生产者失败", zap.Error(err))
	//     return err
	// }

	p.started = false
	p.logger.Info("RocketMQ生产者停止成功")
	return nil
}

// Send 同步发送消息
func (p *rocketMQProducer) Send(ctx context.Context, msg *message.TaskMessage) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if !p.started {
		return infraerr.ErrProducerNotConnected
	}

	// 序列化消息
	body, err := msg.ToJSON()
	if err != nil {
		return fmt.Errorf("%w: %v", infraerr.ErrSerializeMessage, err)
	}

	if len(body) == 0 {
		return infraerr.ErrMessageEmpty
	}

	if len(body) > p.config.Producer.MaxMessageSize {
		return infraerr.ErrMessageTooLarge
	}

	p.logger.Debug("发送消息",
		zap.String("job_name", msg.JobName),
		zap.String("task_id", msg.TaskID),
		zap.String("task_type", msg.TaskType),
		zap.String("trace_id", msg.TraceID))

	// TODO: 发送真实的RocketMQ消息
	// message := &primitive.Message{
	//     Topic: p.config.GetTopic(),
	//     Body:  body,
	// }
	// message.WithKeys([]string{msg.GetMessageKey()})
	// message.WithTag(msg.GetMessageTags())
	//
	// // 设置消息属性
	// attrs := msg.GetAttributes()
	// message.WithProperty("job_name", attrs.JobName)
	// message.WithProperty("task_type", attrs.TaskType)
	// message.WithProperty("trigger_time", attrs.TriggerTime)
	// message.WithProperty("priority", attrs.Priority)
	// message.WithProperty("retry", attrs.Retry)
	//
	// result, err := p.producer.SendSync(ctx, message)
	// if err != nil {
	//     return fmt.Errorf("%w: %v", ErrSendMessageFailed, err)
	// }

	// 模拟发送成功
	time.Sleep(10 * time.Millisecond)

	p.logger.Info("消息发送成功",
		zap.String("job_name", msg.JobName),
		zap.String("task_id", msg.TaskID))

	return nil
}

// SendAsync 异步发送消息
func (p *rocketMQProducer) SendAsync(ctx context.Context, msg *message.TaskMessage, callback func(error)) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if !p.started {
		return infraerr.ErrProducerNotConnected
	}

	// 序列化消息
	body, err := msg.ToJSON()
	if err != nil {
		return fmt.Errorf("%w: %v", infraerr.ErrSerializeMessage, err)
	}

	if len(body) == 0 {
		return infraerr.ErrMessageEmpty
	}

	p.logger.Debug("异步发送消息",
		zap.String("job_name", msg.JobName),
		zap.String("task_id", msg.TaskID))

	// TODO: 异步发送真实的RocketMQ消息
	// message := &primitive.Message{
	//     Topic: p.config.GetTopic(),
	//     Body:  body,
	// }
	// message.WithKeys([]string{msg.GetMessageKey()})
	// message.WithTag(msg.GetMessageTags())
	//
	// err = p.producer.SendAsync(ctx, message, func(ctx context.Context, result *primitive.SendResult, err error) {
	//     if callback != nil {
	//         callback(err)
	//     }
	// })

	// 模拟异步发送
	go func() {
		time.Sleep(10 * time.Millisecond)
		if callback != nil {
			callback(nil)
		}
		p.logger.Info("异步消息发送成功",
			zap.String("job_name", msg.JobName),
			zap.String("task_id", msg.TaskID))
	}()

	return nil
}

// SendDelayed 发送延时消息
func (p *rocketMQProducer) SendDelayed(ctx context.Context, msg *message.TaskMessage, delayLevel int) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if !p.started {
		return infraerr.ErrProducerNotConnected
	}

	// 序列化消息
	body, err := msg.ToJSON()
	if err != nil {
		return fmt.Errorf("%w: %v", infraerr.ErrSerializeMessage, err)
	}

	if len(body) == 0 {
		return infraerr.ErrMessageEmpty
	}

	p.logger.Debug("发送延时消息",
		zap.String("job_name", msg.JobName),
		zap.String("task_id", msg.TaskID),
		zap.Int("delay_level", delayLevel))

	// TODO: 发送真实的延时消息
	// message := &primitive.Message{
	//     Topic: p.config.GetTopic(),
	//     Body:  body,
	// }
	// message.WithKeys([]string{msg.GetMessageKey()})
	// message.WithTag(msg.GetMessageTags())
	// message.WithDelayTimeLevel(delayLevel)
	//
	// result, err := p.producer.SendSync(ctx, message)
	// if err != nil {
	//     return fmt.Errorf("%w: %v", ErrSendMessageFailed, err)
	// }

	// 模拟发送成功
	time.Sleep(10 * time.Millisecond)

	p.logger.Info("延时消息发送成功",
		zap.String("job_name", msg.JobName),
		zap.String("task_id", msg.TaskID),
		zap.Int("delay_level", delayLevel))

	return nil
}

// IsStarted 检查是否已启动
func (p *rocketMQProducer) IsStarted() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.started
}

// rocketMQConsumer RocketMQ消费者实现
type rocketMQConsumer struct {
	config  *Config
	logger  *zap.Logger
	handler iface.MessageHandler
	mu      sync.RWMutex
	started bool
	// TODO: 添加真实的RocketMQ消费者实例
	// consumer rocketmq.PushConsumer
}

// newConsumer 创建新的消费者
func newConsumer(config *Config, logger *zap.Logger) (iface.IConsumer, error) {
	c := &rocketMQConsumer{
		config: config,
		logger: logger,
	}

	// TODO: 初始化真实的RocketMQ消费者
	// 这里需要根据实际使用的RocketMQ Go客户端库来实现

	return c, nil
}

// Start 启动消费者
func (c *rocketMQConsumer) Start() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return infraerr.ErrClientAlreadyStarted
	}

	c.logger.Info("正在启动RocketMQ消费者",
		zap.String("group", c.config.GetConsumerGroup()),
		zap.String("topic", c.config.GetTopic()),
		zap.Strings("nameserver", c.config.GetNameServers()))

	// TODO: 启动真实的RocketMQ消费者
	// err := c.consumer.Start()
	// if err != nil {
	//     return fmt.Errorf("启动RocketMQ消费者失败: %w", err)
	// }

	c.started = true
	c.logger.Info("RocketMQ消费者启动成功")
	return nil
}

// Stop 停止消费者
func (c *rocketMQConsumer) Stop() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.started {
		return infraerr.ErrClientNotStarted
	}

	c.logger.Info("正在停止RocketMQ消费者")

	// TODO: 停止真实的RocketMQ消费者
	// err := c.consumer.Shutdown()
	// if err != nil {
	//     c.logger.Error("停止RocketMQ消费者失败", zap.Error(err))
	//     return err
	// }

	c.started = false
	c.logger.Info("RocketMQ消费者停止成功")
	return nil
}

// Subscribe 订阅消息
func (c *rocketMQConsumer) Subscribe(handler iface.MessageHandler) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if handler == nil {
		return infraerr.ErrMessageHandlerNil
	}

	c.handler = handler

	// TODO: 订阅真实的RocketMQ消息
	// err := c.consumer.Subscribe(c.config.GetTopic(), consumer.MessageSelector{}, c.handleMessage)
	// if err != nil {
	//     return fmt.Errorf("订阅消息失败: %w", err)
	// }

	c.logger.Info("消息订阅成功",
		zap.String("topic", c.config.GetTopic()))

	return nil
}

// SubscribeWithTags 订阅指定标签的消息
func (c *rocketMQConsumer) SubscribeWithTags(tags []string, handler iface.MessageHandler) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if handler == nil {
		return infraerr.ErrMessageHandlerNil
	}

	c.handler = handler

	// TODO: 订阅指定标签的真实RocketMQ消息
	// tagStr := strings.Join(tags, " || ")
	// selector := consumer.MessageSelector{
	//     Type:       consumer.TAG,
	//     Expression: tagStr,
	// }
	// err := c.consumer.Subscribe(c.config.GetTopic(), selector, c.handleMessage)
	// if err != nil {
	//     return fmt.Errorf("订阅消息失败: %w", err)
	// }

	c.logger.Info("标签消息订阅成功",
		zap.String("topic", c.config.GetTopic()),
		zap.Strings("tags", tags))

	return nil
}

// IsStarted 检查是否已启动
func (c *rocketMQConsumer) IsStarted() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.started
}

// handleMessage 处理收到的消息
func (c *rocketMQConsumer) handleMessage(ctx context.Context, body []byte, properties map[string]string) error {
	defer func() {
		if r := recover(); r != nil {
			c.logger.Error("消息处理发生panic", zap.Any("panic", r))
		}
	}()

	// 反序列化消息
	var taskMsg message.TaskMessage
	if err := json.Unmarshal(body, &taskMsg); err != nil {
		c.logger.Error("消息反序列化失败", zap.Error(err), zap.String("body", string(body)))
		return infraerr.ErrConsumeMessageFailed
	}

	c.logger.Debug("收到消息",
		zap.String("job_name", taskMsg.JobName),
		zap.String("task_id", taskMsg.TaskID),
		zap.String("task_type", taskMsg.TaskType),
		zap.String("trace_id", taskMsg.TraceID))

	// 检查消息是否过期
	if taskMsg.IsExpired() {
		c.logger.Warn("消息已过期，跳过处理",
			zap.String("job_name", taskMsg.JobName),
			zap.String("task_id", taskMsg.TaskID))
		return nil
	}

	// 调用消息处理器
	if c.handler != nil {
		start := time.Now()
		err := c.handler.Handle(ctx, &taskMsg)
		duration := time.Since(start)

		if err != nil {
			c.logger.Error("消息处理失败",
				zap.String("job_name", taskMsg.JobName),
				zap.String("task_id", taskMsg.TaskID),
				zap.Error(err),
				zap.Duration("duration", duration))

			// 检查是否超过最大重试次数
			if taskMsg.IsRetryExceeded() {
				c.logger.Error("消息重试次数超限，放弃处理",
					zap.String("job_name", taskMsg.JobName),
					zap.String("task_id", taskMsg.TaskID),
					zap.Uint("retry_count", taskMsg.RetryCount),
					zap.Uint("max_retry", taskMsg.MaxRetry))
				return nil
			}
			return err
		}

		c.logger.Info("消息处理成功",
			zap.String("job_name", taskMsg.JobName),
			zap.String("task_id", taskMsg.TaskID),
			zap.Duration("duration", duration))

		return nil
	}
	c.logger.Warn("消息处理器未设置")
	return nil
}
