package portal

import (
	"encoding/json"
	"sync"
	"time"
)

type Metrics struct {
	mu sync.RWMutex

	// 通道统计
	Channels map[string]*ChannelStats `json:"channels"`

	// 消费者统计
	Consumers map[string]*ConsumerStats `json:"consumers"`

	// 系统统计
	System *SystemStats `json:"system"`
}

type ChannelStats struct {
	Name              string    `json:"name"`
	MessagesPublished int64     `json:"messages_published"`
	MessagesConsumed  int64     `json:"messages_consumed"`
	MessagesPending   int64     `json:"messages_pending"`
	MessagesFailed    int64     `json:"messages_failed"`
	PublishRate       float64   `json:"publish_rate"`
	ConsumeRate       float64   `json:"consume_rate"`
	LastPublished     time.Time `json:"last_published"`
	LastConsumed      time.Time `json:"last_consumed"`
	SubscriberCount   int       `json:"subscriber_count"`
}

type ConsumerStats struct {
	ID                string    `json:"id"`
	Channel           string    `json:"channel"`
	Status            string    `json:"status"` // online, offline
	LastActive        time.Time `json:"last_active"`
	MessagesProcessed int64     `json:"messages_processed"`
	ProcessingRate    float64   `json:"processing_rate"`
	IPAddress         string    `json:"ip_address"`
	StartTime         time.Time `json:"start_time"`
}

type SystemStats struct {
	Uptime          time.Duration `json:"uptime"`
	MemoryUsage     uint64        `json:"memory_usage"`
	GoroutineCount  int           `json:"goroutine_count"`
	TotalMessages   int64         `json:"total_messages"`
	ActiveChannels  int           `json:"active_channels"`
	ActiveConsumers int           `json:"active_consumers"`
	StartTime       time.Time     `json:"start_time"`
}

func NewMetrics() *Metrics {
	return &Metrics{
		Channels:  make(map[string]*ChannelStats),
		Consumers: make(map[string]*ConsumerStats),
		System: &SystemStats{
			StartTime: time.Now(),
		},
	}
}

func (m *Metrics) RecordMessagePublished(channel string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.Channels[channel]; !exists {
		m.Channels[channel] = &ChannelStats{
			Name: channel,
		}
	}

	m.Channels[channel].MessagesPublished++
	m.Channels[channel].LastPublished = time.Now()
	m.System.TotalMessages++
}

func (m *Metrics) RecordMessageConsumed(channel string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if stats, exists := m.Channels[channel]; exists {
		stats.MessagesConsumed++
		stats.LastConsumed = time.Now()
	}
}

func (m *Metrics) RecordMessageFailed(channel string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if stats, exists := m.Channels[channel]; exists {
		stats.MessagesFailed++
	}
}

func (m *Metrics) UpdateSubscriberCount(channel string, count int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if stats, exists := m.Channels[channel]; exists {
		stats.SubscriberCount = count
	}
}

func (m *Metrics) RegisterConsumer(consumerID, channel, ip string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.Consumers[consumerID] = &ConsumerStats{
		ID:         consumerID,
		Channel:    channel,
		Status:     "online",
		LastActive: time.Now(),
		IPAddress:  ip,
		StartTime:  time.Now(),
	}
}

func (m *Metrics) UpdateConsumerActivity(consumerID string, processed int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if consumer, exists := m.Consumers[consumerID]; exists {
		consumer.LastActive = time.Now()
		consumer.MessagesProcessed += int64(processed)
		consumer.Status = "online"
	}
}

func (m *Metrics) MarkConsumerOffline(consumerID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if consumer, exists := m.Consumers[consumerID]; exists {
		consumer.Status = "offline"
	}
}

func (m *Metrics) GetMetrics() *Metrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// 计算系统统计
	m.System.Uptime = time.Since(m.System.StartTime)
	m.System.ActiveChannels = len(m.Channels)

	activeConsumers := 0
	for _, consumer := range m.Consumers {
		if consumer.Status == "online" {
			activeConsumers++
		}
	}
	m.System.ActiveConsumers = activeConsumers

	return m
}

func (m *Metrics) ToJSON() ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return json.Marshal(m)
}
