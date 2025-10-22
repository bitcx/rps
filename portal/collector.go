package portal

import (
	"context"
	"log"
	"runtime"
	"time"
)

type Collector struct {
	metrics *Metrics
	ctx     context.Context
	cancel  context.CancelFunc
}

func NewCollector() *Collector {
	ctx, cancel := context.WithCancel(context.Background())
	return &Collector{
		metrics: NewMetrics(),
		ctx:     ctx,
		cancel:  cancel,
	}
}

func (c *Collector) Start() {
	go c.collectSystemMetrics()
	go c.cleanupInactiveConsumers()
}

func (c *Collector) Stop() {
	c.cancel()
}

func (c *Collector) GetMetrics() *Metrics {
	return c.metrics.GetMetrics()
}

func (c *Collector) collectSystemMetrics() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			var m runtime.MemStats
			runtime.ReadMemStats(&m)

			c.metrics.mu.Lock()
			c.metrics.System.MemoryUsage = m.Alloc
			c.metrics.System.GoroutineCount = runtime.NumGoroutine()
			c.metrics.mu.Unlock()
		}
	}
}

func (c *Collector) cleanupInactiveConsumers() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			c.metrics.mu.Lock()
			now := time.Now()
			for id, consumer := range c.metrics.Consumers {
				// 如果消费者超过5分钟没有活动，标记为离线
				if now.Sub(consumer.LastActive) > 5*time.Minute {
					consumer.Status = "offline"
					log.Printf("Consumer %s marked as offline due to inactivity", id)
				}

				// 如果消费者离线超过1小时，移除
				if consumer.Status == "offline" && now.Sub(consumer.LastActive) > time.Hour {
					delete(c.metrics.Consumers, id)
					log.Printf("Consumer %s removed due to prolonged inactivity", id)
				}
			}
			c.metrics.mu.Unlock()
		}
	}
}

// 提供便捷的方法来更新指标
func (c *Collector) RecordPublish(channel string) {
	c.metrics.RecordMessagePublished(channel)
}

func (c *Collector) RecordConsume(channel string) {
	c.metrics.RecordMessageConsumed(channel)
}

func (c *Collector) RecordFailure(channel string) {
	c.metrics.RecordMessageFailed(channel)
}

func (c *Collector) RegisterConsumer(id, channel, ip string) {
	c.metrics.RegisterConsumer(id, channel, ip)
}

func (c *Collector) UpdateConsumer(id string, processed int) {
	c.metrics.UpdateConsumerActivity(id, processed)
}
