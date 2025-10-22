package pkg

import (
	"encoding/json"
	"time"
)

type Message struct {
	ID         string      `json:"id"`
	Topic      string      `json:"topic"`
	Payload    interface{} `json:"payload"`
	Timestamp  time.Time   `json:"timestamp"`
	RetryCount int         `json:"retry_count"`
	Status     string      `json:"status"` // pending, processing, completed, failed
}

func (m *Message) Serialize() ([]byte, error) {
	return json.Marshal(m)
}

func Deserialize(data []byte) (*Message, error) {
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}
