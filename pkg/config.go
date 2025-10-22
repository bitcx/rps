package pkg

import "time"

type Config struct {
	Redis struct {
		Addr     string `json:"addr"`
		Password string `json:"password"`
		DB       int    `json:"db"`
	} `json:"redis"`

	App struct {
		Channel        string        `json:"channel"`
		ConsumerGroup  string        `json:"consumer_group"`
		ConsumerName   string        `json:"consumer_name"`
		ProcessTimeout time.Duration `json:"process_timeout"`
		RetryCount     int           `json:"retry_count"`
		BatchSize      int           `json:"batch_size"`
	} `json:"app"`
}

func Load() *Config {
	cfg := &Config{}

	// 默认配置
	cfg.Redis.Addr = "localhost:6379"
	cfg.Redis.Password = ""
	cfg.Redis.DB = 10

	cfg.App.Channel = "message_channel"
	cfg.App.ConsumerGroup = "message_consumers"
	cfg.App.ConsumerName = "consumer_1"
	cfg.App.ProcessTimeout = 90 * time.Second
	cfg.App.RetryCount = 3
	cfg.App.BatchSize = 100

	return cfg
}
