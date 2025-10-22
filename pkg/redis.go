package pkg

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/bitity/rps/portal"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
)

type PubSubManager struct {
	client      *Client
	storage     *Storage
	cfg         *Config
	cancelFunc  context.CancelFunc
	messageChan chan *Message
	collector   *portal.Collector
}

func NewPubSubManager(client *Client, cfg *Config) *PubSubManager {
	storage := NewStorage(client.GetClient())
	return &PubSubManager{
		client:      client,
		storage:     storage,
		cfg:         cfg,
		messageChan: make(chan *Message, 1000),
	}
}

// NewPubSubManagerWithMonitor 在redis/pubsub.go中添加带监控的构造函数
func NewPubSubManagerWithMonitor(client *Client, cfg *Config, collector *portal.Collector) *PubSubManager {
	storage := NewStorage(client.GetClient())
	return &PubSubManager{
		client:      client,
		storage:     storage,
		cfg:         cfg,
		messageChan: make(chan *Message, 1000),
		collector:   collector,
	}
}

// Publish 发布消息
func (p *PubSubManager) Publish(ctx context.Context, msg *Message) error {
	// 先保存到持久化存储
	if err := p.storage.SaveMessage(ctx, msg); err != nil {
		return fmt.Errorf("failed to save message: %w", err)
	}

	// 更新消息状态为pending
	if err := p.storage.UpdateMessageStatus(ctx, msg.ID, "pending"); err != nil {
		return err
	}

	// 序列化消息
	data, err := msg.Serialize()
	if err != nil {
		return fmt.Errorf("failed to serialize message: %w", err)
	}

	// 记录监控指标
	p.collector.RecordPublish(p.cfg.App.Channel)

	// 发布到Redis
	result := p.client.GetClient().Publish(ctx, p.cfg.App.Channel, data)
	if result.Err() != nil {
		// 发布失败，更新状态
		p.storage.UpdateMessageStatus(ctx, msg.ID, "failed")
		return fmt.Errorf("failed to publish message: %w", result.Err())
	}

	//log.Printf("Message published: %s", msg.ID)
	return nil
}

// Subscribe 订阅消息
func (p *PubSubManager) Subscribe(ctx context.Context) error {
	pubsub := p.client.GetClient().Subscribe(ctx, p.cfg.App.Channel)

	// 确认订阅成功
	_, err := pubsub.Receive(ctx)
	if err != nil {
		return fmt.Errorf("failed to subscribe: %w", err)
	}

	ch := pubsub.Channel()

	go func() {
		for {
			select {
			case <-ctx.Done():
				pubsub.Close()
				return
			case msg := <-ch:
				p.handleMessage(ctx, msg)
			}
		}
	}()

	return nil
}

// handleMessage 处理接收到的消息
func (p *PubSubManager) handleMessage(ctx context.Context, redisMsg *redis.Message) {
	var msg Message
	if err := json.Unmarshal([]byte(redisMsg.Payload), &msg); err != nil {
		log.Printf("Failed to unmarshal message: %v", err)
		return
	}

	// 更新消息状态为processing
	if err := p.storage.UpdateMessageStatus(ctx, msg.ID, "processing"); err != nil {
		log.Printf("Failed to update message status: %v", err)
		return
	}

	// 记录消费者活动
	p.collector.UpdateConsumer(p.cfg.App.ConsumerName, 1)
	p.collector.RecordConsume(p.cfg.App.Channel)

	// 发送到处理通道
	select {
	case p.messageChan <- &msg:
	case <-time.After(5 * time.Second):
		log.Printf("Timeout sending message to channel: %s", msg.ID)
		p.storage.UpdateMessageStatus(ctx, msg.ID, "pending") // 回退状态
	}
}

// GetMessageChannel 获取消息通道
func (p *PubSubManager) GetMessageChannel() <-chan *Message {
	return p.messageChan
}

// AckMessage 确认消息处理成功
func (p *PubSubManager) AckMessage(ctx context.Context, msgID string) error {
	return p.storage.UpdateMessageStatus(ctx, msgID, "completed")
}

// NackMessage 消息处理失败
func (p *PubSubManager) NackMessage(ctx context.Context, msgID string) error {
	// 获取消息当前状态
	msg, err := p.storage.GetMessage(ctx, msgID)
	if err != nil {
		return err
	}

	if msg.RetryCount >= p.cfg.App.RetryCount {
		// 超过重试次数，标记为最终失败
		return p.storage.UpdateMessageStatus(ctx, msgID, "failed")
	}

	// 增加重试次数并重新发布
	if err := p.storage.IncrementRetryCount(ctx, msgID); err != nil {
		return err
	}

	// 重新发布消息
	return p.Publish(ctx, msg)
}
