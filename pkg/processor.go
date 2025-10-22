package pkg

import (
	"context"
	"github.com/bitity/rps/portal"
	"log"
)

type MessageProcessor struct {
	pubSubManager *PubSubManager
	cfg           *Config
	handlers      map[string]MessageHandler
	collector     *portal.Collector
}

type MessageHandler func(ctx context.Context, msg *Message) error

func NewMessageProcessor(pubSubManager *PubSubManager, cfg *Config, collector *portal.Collector) *MessageProcessor {
	// 注册消费者
	collector.RegisterConsumer(cfg.App.ConsumerName, cfg.App.Channel, "localhost")
	return &MessageProcessor{
		pubSubManager: pubSubManager,
		cfg:           cfg,
		handlers:      make(map[string]MessageHandler),
		collector:     collector,
	}
}

// RegisterHandler 注册消息处理器
func (p *MessageProcessor) RegisterHandler(topic string, handler MessageHandler) {
	p.handlers[topic] = handler
}

// Start 启动消息处理
func (p *MessageProcessor) Start(ctx context.Context) {
	messageChan := p.pubSubManager.GetMessageChannel()

	for i := 0; i < 10; i++ { // 启动多个worker
		go p.worker(ctx, messageChan)
	}
}

func (p *MessageProcessor) worker(ctx context.Context, messageChan <-chan *Message) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-messageChan:
			p.processMessage(ctx, msg)
		}
	}
}

func (p *MessageProcessor) processMessage(ctx context.Context, msg *Message) {
	ctx, cancel := context.WithTimeout(ctx, p.cfg.App.ProcessTimeout)
	defer cancel()

	handler, exists := p.handlers[msg.Topic]
	if !exists {
		log.Printf("No handler found for topic: %s", msg.Topic)
		p.pubSubManager.NackMessage(ctx, msg.ID)
		return
	}

	if err := handler(ctx, msg); err != nil {
		log.Printf("Failed to process message %s: %v", msg.ID, err)
		p.pubSubManager.NackMessage(ctx, msg.ID)
		return
	}

	// 处理成功，确认消息
	if err := p.pubSubManager.AckMessage(ctx, msg.ID); err != nil {
		log.Printf("Failed to ack message %s: %v", msg.ID, err)
	} else {
		log.Printf("Message processed successfully: %s", msg.ID)
	}
}
