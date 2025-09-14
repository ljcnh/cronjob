package rocketmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/ljcnh/cronjob/internal/pkg/message"
	err "github.com/ljcnh/cronjob/pkg/infra/error"
	"github.com/ljcnh/cronjob/pkg/infra/mq/iface"

	rocketmq "github.com/apache/rocketmq-client-go/core"
)

var _ iface.IClient = (*RocketMQClient)(nil)

type RocketMQClient struct {
	config   *Config
	producer iface.IProducer
	consumer iface.IConsumer
}

func NewClient(config *Config) (iface.IClient, error) {
	if config == nil {
		config = DefaultConfig()
	}
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("config validate failed: %+v", err)
	}
	client := &RocketMQClient{
		config: config,
	}

	producer, err := newProducer()
	if err != nil {
		return nil, fmt.Errorf("create producer failed: %+v", err)
	}
	client.producer = producer

	consumer, err := newConsumer()
	if err != nil {
		return nil, fmt.Errorf("create cousumer failed: %+v", err)
	}
	client.consumer = consumer

	return client, nil
}

func (c *RocketMQClient) GetProducer() iface.IProducer {
	return c.producer
}

func (c *RocketMQClient) GetConsumer() iface.IConsumer {
	return c.consumer
}

func (c *RocketMQClient) Start() error {
	// 启动生产者
	if err := c.producer.Start(); err != nil {
		c.producer.Stop()
		return fmt.Errorf("start producer failed: %+v", err)
	}

	// 启动消费者
	if err := c.consumer.Start(); err != nil {
		c.consumer.Stop()
		return fmt.Errorf("start consumer failed: %+v", err)
	}
	return nil
}

// Stop 停止客户端
func (c *RocketMQClient) Stop() error {
	// 停止消费者
	if err := c.consumer.Stop(); err != nil {
		log.Default().Fatal("停止消费者失败")
	}
	// 停止生产者
	if err := c.producer.Stop(); err != nil {
		log.Default().Fatal("停止生产者失败")
	}
	return nil
}

func (c *RocketMQClient) IsHealthy() bool {
	return true
}

type rocketMQProducer struct {
	config   *Config
	producer rocketmq.Producer
	// TODO: 添加真实的RocketMQ生产者实例
	// producer rocketmq.Producer
}

func newProducer() (iface.IProducer, error) {
	// TODO: 初始化真实的RocketMQ生产者
	// 这里需要根据实际使用的RocketMQ Go客户端库来实现
	return nil, nil
}

func (p *rocketMQProducer) Start() error {
	// TODO: 启动真实的RocketMQ生产者
	// err := p.producer.Start()
	// if err != nil {
	//     return fmt.Errorf("启动RocketMQ生产者失败: %w", err)
	// }
	return nil
}

func (p *rocketMQProducer) Stop() error {
	// TODO: 停止真实的RocketMQ生产者
	// err := p.producer.Shutdown()
	// if err != nil {
	//     p.logger.Error("停止RocketMQ生产者失败", zap.Error(err))
	//     return err
	// }
	return nil
}

func (p *rocketMQProducer) Send(ctx context.Context, msg *message.TaskMessage) error {
	// 序列化消息
	body, marshalErr := msg.ToJSON()
	if marshalErr != nil {
		return fmt.Errorf("%w: %v", err.ErrSerializeMessage, marshalErr)
	}

	if len(body) == 0 {
		return err.ErrMessageEmpty
	}

	if len(body) > p.config.Producer.MaxMessageSize {
		return err.ErrMessageTooLarge
	}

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
	return nil
}

func (p *rocketMQProducer) SendAsync(ctx context.Context, msg *message.TaskMessage, callback func(error)) error {
	// 序列化消息
	body, marshalErr := msg.ToJSON()
	if marshalErr != nil {
		return fmt.Errorf("%w: %v", err.ErrSerializeMessage, marshalErr)
	}

	if len(body) == 0 {
		return err.ErrMessageEmpty
	}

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
	}()

	return nil
}

func (p *rocketMQProducer) SendDelayed(ctx context.Context, msg *message.TaskMessage, delayLevel int) error {
	// 序列化消息
	body, marshalErr := msg.ToJSON()
	if marshalErr != nil {
		return fmt.Errorf("%w: %v", err.ErrSerializeMessage, marshalErr)
	}

	if len(body) == 0 {
		return err.ErrMessageEmpty
	}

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

	return nil
}

func (p *rocketMQProducer) IsStarted() bool {
	return false
}

// rocketMQConsumer RocketMQ消费者实现
type rocketMQConsumer struct {
	config  *Config
	handler iface.MessageHandler
	// TODO: 添加真实的RocketMQ消费者实例
	// consumer rocketmq.PushConsumer
}

func newConsumer() (iface.IConsumer, error) {
	return nil, nil
}

func (c *rocketMQConsumer) Start() error {
	// TODO: 启动真实的RocketMQ消费者
	// err := c.consumer.Start()
	// if err != nil {
	//     return fmt.Errorf("启动RocketMQ消费者失败: %w", err)
	// }
	return nil
}

// Stop 停止消费者
func (c *rocketMQConsumer) Stop() error {
	// TODO: 停止真实的RocketMQ消费者
	// err := c.consumer.Shutdown()
	// if err != nil {
	//     c.logger.Error("停止RocketMQ消费者失败", zap.Error(err))
	//     return err
	// }
	return nil
}

// Subscribe 订阅消息
func (c *rocketMQConsumer) Subscribe(handler iface.MessageHandler) error {
	if handler == nil {
		return err.ErrMessageHandlerNil
	}

	c.handler = handler

	// TODO: 订阅真实的RocketMQ消息
	// err := c.consumer.Subscribe(c.config.GetTopic(), consumer.MessageSelector{}, c.handleMessage)
	// if err != nil {
	//     return fmt.Errorf("订阅消息失败: %w", err)
	// }

	return nil
}

// SubscribeWithTags 订阅指定标签的消息
func (c *rocketMQConsumer) SubscribeWithTags(tags []string, handler iface.MessageHandler) error {
	if handler == nil {
		return err.ErrMessageHandlerNil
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

	return nil
}

// IsStarted 检查是否已启动
func (c *rocketMQConsumer) IsStarted() bool {
	return true
}

// handleMessage 处理收到的消息
func (c *rocketMQConsumer) handleMessage(ctx context.Context, body []byte, properties map[string]string) iface.ConsumeResult {
	defer func() {
		if r := recover(); r != nil {

		}
	}()

	// 反序列化消息
	var taskMsg message.TaskMessage
	if err := json.Unmarshal(body, &taskMsg); err != nil {
		return iface.ConsumeFailure
	}

	// 检查消息是否过期
	if taskMsg.IsExpired() {
		return iface.ConsumeSuccess
	}

	// 调用消息处理器
	if c.handler != nil {
		// start := time.Now()
		err := c.handler.Handle(ctx, &taskMsg)
		// duration := time.Since(start)

		if err != nil {
			// 检查是否超过最大重试次数
			if taskMsg.IsRetryExceeded() {
				return iface.ConsumeSuccess
			}
			return iface.ConsumeRetryLater
		}
		return iface.ConsumeSuccess
	}
	return iface.ConsumeSuccess
}
