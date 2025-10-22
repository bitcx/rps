package pkg

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

type Storage struct {
	client *redis.Client
}

func NewStorage(client *redis.Client) *Storage {
	return &Storage{client: client}
}

// SaveMessage 保存消息到持久化存储
func (s *Storage) SaveMessage(ctx context.Context, msg *Message) error {
	data, err := msg.Serialize()
	if err != nil {
		return fmt.Errorf("failed to serialize message: %w", err)
	}

	key := fmt.Sprintf("message:%s", msg.ID)
	return s.client.Set(ctx, key, data, 24*time.Hour).Err()
}

// GetMessage 从持久化存储获取消息
func (s *Storage) GetMessage(ctx context.Context, id string) (*Message, error) {
	key := fmt.Sprintf("message:%s", id)
	data, err := s.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, fmt.Errorf("failed to get message: %w", err)
	}

	return Deserialize(data)
}

// UpdateMessageStatus 更新消息状态
func (s *Storage) UpdateMessageStatus(ctx context.Context, id string, status string) error {
	msg, err := s.GetMessage(ctx, id)
	if err != nil {
		return err
	}

	msg.Status = status
	return s.SaveMessage(ctx, msg)
}

// IncrementRetryCount 增加重试次数
func (s *Storage) IncrementRetryCount(ctx context.Context, id string) error {
	msg, err := s.GetMessage(ctx, id)
	if err != nil {
		return err
	}

	msg.RetryCount++
	return s.SaveMessage(ctx, msg)
}
